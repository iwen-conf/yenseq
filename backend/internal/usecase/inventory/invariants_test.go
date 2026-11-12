package inventory_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/inventory"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	so "cloudpsi-backend/internal/usecase/salesoutbound"
	sr "cloudpsi-backend/internal/usecase/salesreturn"
	"cloudpsi-backend/internal/usecase/shared"
	sa "cloudpsi-backend/internal/usecase/stockadjust"
	sc "cloudpsi-backend/internal/usecase/stockcount"
	fixture "cloudpsi-backend/internal/usecase/supplychaintest"
	"gorm.io/gorm"
	sqlite3 "modernc.org/sqlite/lib"
)

type inventoryFixture struct {
	db        *gorm.DB
	adjust    sa.Contract
	count     sc.Contract
	purchase  pi.Contract
	sale      so.Contract
	returns   sr.Contract
	inventory inventory.Contract
	a, b      context.Context
}

func newInventoryFixture(t *testing.T) *inventoryFixture {
	t.Helper()
	db := fixture.OpenDB(t, t.Name())
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	fixture.Seed(t, db)
	var version string
	if err := db.Raw("SELECT sqlite_version()").Scan(&version).Error; err != nil {
		t.Fatal(err)
	}
	t.Logf("database=SQLite %s; isolated in-memory fixture", version)
	q, tx, moves := sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), repo.NewStockMovementRepository(db)
	scoped := func(store, org, warehouse string) context.Context {
		return shared.WithActorScope(shared.WithActorRole(context.Background(), "owner"), &authdomain.ActorScope{
			UserID: fixture.UserOwnerID, BaseRole: "owner", Mode: authdomain.ScopeModeOrg,
			StoreIDs: []string{store}, OrgNodeIDs: []string{org}, WarehouseIDs: []string{warehouse},
		})
	}
	return &inventoryFixture{
		db: db, adjust: sa.New(q, tx, repo.NewStockAdjustRepository(db), moves),
		count:     sc.New(q, tx, repo.NewStockCountRepository(db), moves),
		purchase:  pi.New(q, tx, repo.NewPurchaseInboundRepository(db), moves),
		sale:      so.New(q, tx, repo.NewSalesOutboundRepository(db), moves),
		returns:   sr.New(q, tx, repo.NewSalesOutboundRepository(db), repo.NewSalesReturnRepository(db), moves),
		inventory: inventory.New(q, repo.NewWarehouseRepository(db), moves),
		a:         scoped(fixture.StoreAID, fixture.OrgStoreAID, fixture.WarehouseAID),
		b:         scoped(fixture.StoreBID, fixture.OrgStoreBID, fixture.WarehouseBID),
	}
}

func mustInventory[T any](t *testing.T, value T, err error) T {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func inventoryTime(day int) *time.Time {
	value := time.Date(2026, 10, day, 23, 59, 59, 0, time.UTC)
	return &value
}

func (f *inventoryFixture) opening(t *testing.T, ctx context.Context, qty int64) *entities.StockAdjust {
	t.Helper()
	doc, err := f.adjust.CreateDraft(ctx, sa.CreateDraftParams{
		CreatedBy: fixture.UserOwnerID, Reason: "isolated opening balance", OccurredAt: inventoryTime(1),
		Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: qty}, {ProductCode: "SKU-BETA", QtyDelta: 4}},
	})
	doc = mustInventory(t, doc, err)
	_, err = f.adjust.Submit(ctx, doc.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	doc, err = f.adjust.Approve(ctx, doc.ID, fixture.UserOwnerID, "owner")
	return mustInventory(t, doc, err)
}

// The oracle reads source lines, independently of the movement aggregation used by Summary.
const inventorySourceSQL = `
 SELECT 'StockAdjust' AS doc_type, d.id AS doc_id, d.no AS doc_no,
        CASE WHEN l.qty_delta < 0 THEN 'ADJUST_DOWN' ELSE 'ADJUST_UP' END AS movement_type,
        d.warehouse_id, l.product_id, l.qty_delta, d.occurred_at
 FROM stock_adjusts d JOIN stock_adjust_lines l ON l.stock_adjust_id = d.id WHERE d.status = 'COMPLETED'
 UNION ALL
 SELECT 'PurchaseInbound', d.id, d.no, 'INBOUND_PURCHASE', d.warehouse_id, l.product_id, l.qty, d.occurred_at
 FROM purchase_inbounds d JOIN purchase_inbound_lines l ON l.purchase_inbound_id = d.id WHERE d.status = 'COMPLETED'
 UNION ALL
 SELECT 'SalesOutbound', d.id, d.no, 'OUTBOUND_SALE', d.warehouse_id, l.product_id, -l.qty, d.occurred_at
 FROM sales_outbounds d JOIN sales_outbound_lines l ON l.sales_outbound_id = d.id WHERE d.status = 'COMPLETED'
 UNION ALL
 SELECT 'SalesReturn', d.id, d.no, 'INBOUND_SALES_RETURN', d.warehouse_id, l.product_id, l.qty, d.occurred_at
 FROM sales_returns d JOIN sales_return_lines l ON l.sales_return_id = d.id WHERE d.status = 'COMPLETED'
 UNION ALL
 SELECT 'StockCount', d.id, d.no, 'COUNT_CORRECTION', d.warehouse_id, l.product_id, l.difference_qty, d.occurred_at
 FROM stock_counts d JOIN stock_count_lines l ON l.stock_count_id = d.id
 WHERE d.status = 'COMPLETED' AND l.difference_qty <> 0
`

type inventoryEntry struct {
	DocType, DocID, DocNo, MovementType, WarehouseID, ProductID string
	QtyDelta                                                    int64
	OccurredAt                                                  time.Time
}

func inventoryEntryKeys(entries []inventoryEntry) []string {
	keys := make([]string, 0, len(entries))
	for _, e := range entries {
		keys = append(keys, fmt.Sprintf("%s/%s/%s/%s/%s/%s qty=%d at=%s", e.DocType, e.DocID, e.DocNo, e.MovementType, e.WarehouseID, e.ProductID, e.QtyDelta, e.OccurredAt.UTC().Format(time.RFC3339Nano)))
	}
	sort.Strings(keys)
	return keys
}

func inventoryMismatch(want, got []inventoryEntry) error {
	a, b := inventoryEntryKeys(want), inventoryEntryKeys(got)
	if !reflect.DeepEqual(a, b) {
		return fmt.Errorf("inventory source mismatch\nwant: %v\ngot:  %v", a, b)
	}
	return nil
}

func (f *inventoryFixture) reconcile(t *testing.T, alphaA, betaA, alphaB, betaB int64) {
	t.Helper()
	var sources, actual []inventoryEntry
	if err := f.db.Raw(inventorySourceSQL).Scan(&sources).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.db.Raw(`SELECT doc_type, doc_id, doc_no, movement_type, warehouse_id, product_id, qty_delta, occurred_at FROM stock_movements`).Scan(&actual).Error; err != nil {
		t.Fatal(err)
	}
	if err := inventoryMismatch(sources, actual); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		ctx         context.Context
		warehouse   string
		alpha, beta int64
	}{
		{f.a, fixture.WarehouseAID, alphaA, betaA}, {f.b, fixture.WarehouseBID, alphaB, betaB},
	} {
		summary, err := f.inventory.Summary(row.ctx, shared.ActorScopeFromContext(row.ctx), "")
		summary = mustInventory(t, summary, err)
		got := map[string]int64{}
		for _, item := range summary.Items {
			if item.WarehouseID != row.warehouse {
				t.Fatalf("warehouse leak: %+v", item)
			}
			got[item.ProductID] = item.OnHandQty
		}
		want := map[string]int64{fixture.ProductAlphaID: row.alpha, fixture.ProductBetaID: row.beta}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s balance mismatch: want %v got %v", row.warehouse, want, got)
		}
	}
	var moves []entities.StockMovement
	if err := f.db.Find(&moves).Error; err != nil {
		t.Fatal(err)
	}
	for _, m := range moves {
		store, org := fixture.StoreAID, fixture.OrgStoreAID
		if m.WarehouseID == fixture.WarehouseBID {
			store, org = fixture.StoreBID, fixture.OrgStoreBID
		}
		if m.StoreID == nil || *m.StoreID != store || m.OrgNodeID == nil || *m.OrgNodeID != org {
			t.Fatalf("source scope mismatch: %+v", m)
		}
	}
}

func TestInventorySourceRecomputation(t *testing.T) {
	f := newInventoryFixture(t)
	f.opening(t, f.a, 10)
	f.opening(t, f.b, 7)
	f.reconcile(t, 10, 4, 7, 4)

	purchase, err := f.purchase.CreateDraft(f.a, pi.CreateDraftParams{CreatedBy: fixture.UserOwnerID, SupplierName: "fixture supplier", OccurredAt: inventoryTime(2), Lines: []pi.LineParam{
		{ProductCode: "SKU-ALPHA", Qty: 3, UnitPriceCents: 1000}, {ProductCode: "SKU-ALPHA", Qty: 2, UnitPriceCents: 1000}, {ProductCode: "SKU-BETA", Qty: 2, UnitPriceCents: 2000},
	}})
	purchase = mustInventory(t, purchase, err)
	f.reconcile(t, 10, 4, 7, 4)
	_, err = f.purchase.Submit(f.a, purchase.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	f.reconcile(t, 10, 4, 7, 4)
	_, err = f.purchase.Approve(f.a, purchase.ID, fixture.UserOwnerID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	f.reconcile(t, 15, 6, 7, 4)
	if _, err = f.purchase.Approve(f.a, purchase.ID, fixture.UserOwnerID, "owner"); err == nil {
		t.Fatalf("repeat purchase approval: %v", err)
	}
	if _, err = f.purchase.Cancel(f.a, purchase.ID, fixture.UserOwnerID, "owner"); err == nil {
		t.Fatalf("cancel completed purchase: %v", err)
	}

	sale, err := f.sale.CreateDraft(f.a, so.CreateDraftParams{CreatedBy: fixture.UserOwnerID, CustomerName: "fixture customer", OccurredAt: inventoryTime(3), Lines: []so.LineParam{
		{ProductName: "Alpha", Qty: 6, UnitPriceCents: 1500}, {ProductName: "Beta", Qty: 1, UnitPriceCents: 3000},
	}})
	sale = mustInventory(t, sale, err)
	_, err = f.sale.Submit(f.a, sale.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	sale, err = f.sale.Approve(f.a, sale.ID, fixture.UserOwnerID, "owner")
	sale = mustInventory(t, sale, err)
	f.reconcile(t, 9, 5, 7, 4)
	var sourceLine string
	for _, line := range sale.Lines {
		if line.ProductID == fixture.ProductAlphaID {
			sourceLine = line.ID
		}
	}
	if sourceLine == "" {
		t.Fatal("missing Alpha source line")
	}
	returned, err := f.returns.CreateDraft(f.a, sr.CreateDraftParams{CreatedBy: fixture.UserOwnerID, SourceDocID: sale.ID, OccurredAt: inventoryTime(4), Lines: []sr.LineParam{{SourceLineID: sourceLine, Qty: 2}}})
	returned = mustInventory(t, returned, err)
	_, err = f.returns.Submit(f.a, returned.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.returns.Approve(f.a, returned.ID, fixture.UserOwnerID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	f.reconcile(t, 11, 5, 7, 4)

	count, err := f.count.CreateDraft(f.a, sc.CreateDraftParams{CreatedBy: fixture.UserOwnerID, OccurredAt: inventoryTime(5), Lines: []sc.LineParam{{ProductCode: "SKU-ALPHA", CountQty: 10}, {ProductCode: "SKU-BETA", CountQty: 5}}})
	count = mustInventory(t, count, err)
	_, err = f.count.Submit(f.a, count.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	count, err = f.count.Approve(f.a, count.ID, fixture.UserOwnerID, "owner")
	count = mustInventory(t, count, err)
	for _, line := range count.Lines {
		wantSnapshot, wantDelta := int64(11), int64(-1)
		if line.ProductID == fixture.ProductBetaID {
			wantSnapshot, wantDelta = 5, 0
		}
		if line.SnapshotQty != wantSnapshot || line.DifferenceQty != wantDelta {
			t.Fatalf("count source mismatch: %+v", line)
		}
	}
	f.reconcile(t, 10, 5, 7, 4)
	for name, repeat := range map[string]func() error{
		"sale":   func() error { _, err := f.sale.Approve(f.a, sale.ID, fixture.UserOwnerID, "owner"); return err },
		"return": func() error { _, err := f.returns.Approve(f.a, returned.ID, fixture.UserOwnerID, "owner"); return err },
		"count":  func() error { _, err := f.count.Approve(f.a, count.ID, fixture.UserOwnerID, "owner"); return err },
	} {
		if err := repeat(); err == nil {
			t.Fatalf("repeat %s: %v", name, err)
		}
	}
	f.reconcile(t, 10, 5, 7, 4)

	canceled, err := f.adjust.CreateDraft(f.a, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "cancel test", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: 99}}})
	canceled = mustInventory(t, canceled, err)
	_, err = f.adjust.Cancel(f.a, canceled.ID, fixture.UserOwnerID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.adjust.Approve(f.a, canceled.ID, fixture.UserOwnerID, "owner"); err == nil {
		t.Fatalf("approve canceled: %v", err)
	}
	if err := f.db.Model(&entities.Product{}).Where("id = ?", fixture.ProductAlphaID).Update("status", "inactive").Error; err != nil {
		t.Fatal(err)
	}
	f.reconcile(t, 10, 5, 7, 4)

	for _, row := range []struct {
		day  int
		want int64
	}{{1, 10}, {2, 15}, {3, 9}, {4, 11}, {5, 10}} {
		var sources []inventoryEntry
		if err := f.db.Raw(inventorySourceSQL).Scan(&sources).Error; err != nil {
			t.Fatal(err)
		}
		total := int64(0)
		for _, e := range sources {
			if e.WarehouseID == fixture.WarehouseAID && e.ProductID == fixture.ProductAlphaID && !e.OccurredAt.After(*inventoryTime(row.day)) {
				total += e.QtyDelta
			}
		}
		if total != row.want {
			t.Fatalf("cutoff day %d: want %d got %d", row.day, row.want, total)
		}
	}
	empty, err := f.inventory.Summary(f.a, &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg}, "")
	empty = mustInventory(t, empty, err)
	if len(empty.Items) != 0 || empty.WarehouseID != "" {
		t.Fatalf("empty scope exposed inventory: %+v", empty)
	}
}

func TestInventoryApprovalRollbackAndRecovery(t *testing.T) {
	f := newInventoryFixture(t)
	doc, err := f.adjust.CreateDraft(f.a, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "rollback fixture", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: 10}, {ProductCode: "SKU-BETA", QtyDelta: 4}}})
	doc = mustInventory(t, doc, err)
	doc, err = f.adjust.Submit(f.a, doc.ID, fixture.UserOwnerID)
	doc = mustInventory(t, doc, err)
	if len(doc.Lines) != 2 {
		t.Fatalf("fault fixture line count: %d", len(doc.Lines))
	}
	// The EXISTS guard proves an earlier insert was visible before the last line aborts.
	lastProduct := doc.Lines[1].ProductID
	trigger := fmt.Sprintf(`CREATE TEMP TRIGGER inventory_test_fault BEFORE INSERT ON stock_movements
	 WHEN NEW.product_id = '%s' AND EXISTS (SELECT 1 FROM stock_movements WHERE doc_id = NEW.doc_id)
	 BEGIN SELECT RAISE(ABORT, 'inventory fixture fault'); END`, lastProduct)
	if err := f.db.Exec(trigger).Error; err != nil {
		t.Fatal(err)
	}
	_, err = f.adjust.Approve(f.a, doc.ID, fixture.UserOwnerID, "owner")
	var triggerErr interface {
		error
		Code() int
	}
	if !errors.As(err, &triggerErr) || triggerErr.Code() != sqlite3.SQLITE_CONSTRAINT_TRIGGER {
		t.Fatalf("expected SQLite trigger failure after an earlier insert: %v", err)
	}
	var rows int64
	for _, table := range []string{"stock_movements", "settlement_ledgers"} {
		if err := f.db.Table(table).Count(&rows).Error; err != nil {
			t.Fatal(err)
		}
		if rows != 0 {
			t.Fatalf("partial effect in %s: %d", table, rows)
		}
	}
	var persisted entities.StockAdjust
	if err := f.db.First(&persisted, "id = ?", doc.ID).Error; err != nil {
		t.Fatal(err)
	}
	if persisted.Status != "PENDING_REVIEW" {
		t.Fatalf("failed approval advanced state: %s", persisted.Status)
	}
	if err := f.db.Model(&entities.AuditLog{}).Where("doc_id = ? AND action = ?", doc.ID, "stock_adjust.approved").Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("failed approval left audit: %d", rows)
	}
	if err := f.db.Exec(`DROP TRIGGER inventory_test_fault`).Error; err != nil {
		t.Fatal(err)
	}
	_, err = f.adjust.Approve(f.a, doc.ID, fixture.UserOwnerID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	var actual []inventoryEntry
	if err := f.db.Raw(`SELECT doc_type, doc_id, doc_no, movement_type, warehouse_id, product_id, qty_delta, occurred_at FROM stock_movements`).Scan(&actual).Error; err != nil {
		t.Fatal(err)
	}
	var sources []inventoryEntry
	if err := f.db.Raw(inventorySourceSQL).Scan(&sources).Error; err != nil {
		t.Fatal(err)
	}
	if err := inventoryMismatch(sources, actual); err != nil {
		t.Fatal(err)
	}
	if len(actual) != 2 {
		t.Fatalf("recovery movement count: %d", len(actual))
	}
}

func TestInventoryOracleDetectsCorruption(t *testing.T) {
	valid := []inventoryEntry{{DocType: "StockAdjust", DocID: "source", WarehouseID: fixture.WarehouseAID, ProductID: fixture.ProductAlphaID, QtyDelta: 10, OccurredAt: *inventoryTime(1)}}
	cases := map[string][]inventoryEntry{
		"duplicate": {valid[0], valid[0]}, "missing": {},
		"quantity": {valid[0]}, "warehouse": {valid[0]}, "source": {valid[0]},
	}
	cases["quantity"][0].QtyDelta++
	cases["warehouse"][0].WarehouseID = fixture.WarehouseBID
	cases["source"][0].DocID = "wrong-source"
	for name, bad := range cases {
		t.Run(name, func(t *testing.T) {
			if err := inventoryMismatch(valid, bad); err == nil {
				t.Fatal("oracle accepted corrupt movements")
			}
		})
	}
}

func TestInventoryQuantityBoundaries(t *testing.T) {
	f := newInventoryFixture(t)
	empty, err := f.inventory.Summary(f.b, shared.ActorScopeFromContext(f.b), "")
	empty = mustInventory(t, empty, err)
	if len(empty.Items) != 0 {
		t.Fatalf("empty warehouse: %+v", empty)
	}
	if _, err := f.adjust.CreateDraft(f.a, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "zero", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: 0}}}); err == nil {
		t.Fatalf("zero adjustment: %v", err)
	}
	if _, err := f.count.CreateDraft(f.a, sc.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Lines: []sc.LineParam{{ProductCode: "SKU-ALPHA", CountQty: -1}}}); err == nil {
		t.Fatalf("negative count: %v", err)
	}
	for _, table := range []string{"stock_adjusts", "stock_adjust_lines", "stock_counts", "stock_count_lines", "stock_movements"} {
		var rows int64
		if err := f.db.Table(table).Count(&rows).Error; err != nil {
			t.Fatal(err)
		}
		if rows != 0 {
			t.Fatalf("rejected input left rows in %s: %d", table, rows)
		}
	}
	f.opening(t, f.a, 10)
	f.opening(t, f.b, 7)
	doc, err := f.adjust.CreateDraft(f.a, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "insufficient", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: -11}}})
	doc = mustInventory(t, doc, err)
	_, err = f.adjust.Submit(f.a, doc.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := f.adjust.CreateDraft(f.a, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "scope rejection", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: 1}}})
	foreign = mustInventory(t, foreign, err)
	_, err = f.adjust.Submit(f.a, foreign.ID, fixture.UserOwnerID)
	if err != nil {
		t.Fatal(err)
	}
	before, err := f.adjust.Get(f.a, foreign.ID)
	before = mustInventory(t, before, err)
	var auditBefore int64
	if err := f.db.Model(&entities.AuditLog{}).Count(&auditBefore).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := f.adjust.Approve(f.b, foreign.ID, fixture.UserOwnerID, "owner"); err == nil {
		t.Fatal("foreign warehouse approval accepted")
	}
	after, err := f.adjust.Get(f.a, foreign.ID)
	after = mustInventory(t, after, err)
	var auditAfter int64
	if err := f.db.Model(&entities.AuditLog{}).Count(&auditAfter).Error; err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) || auditBefore != auditAfter {
		t.Fatalf("foreign approval changed source or audit: before=%+v after=%+v audit=%d/%d", before, after, auditBefore, auditAfter)
	}
	f.reconcile(t, 10, 4, 7, 4)
	if _, err := f.adjust.Approve(f.a, doc.ID, fixture.UserOwnerID, "owner"); err == nil {
		t.Fatalf("insufficient stock: %v", err)
	}
	f.reconcile(t, 10, 4, 7, 4)
}

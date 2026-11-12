package salesoutbound

import (
	"context"
	"sync"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

type salesReadBarrier struct {
	repositories.SalesOutbound
	arrived chan<- struct{}
	release <-chan struct{}
}

func (r salesReadBarrier) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SalesOutbound, error) {
	doc, err := r.SalesOutbound.GetByID(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	select {
	case r.arrived <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case <-r.release:
		return doc, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func salesPostingFixture(t *testing.T, stock int64, lines []LineParam) (*gorm.DB, Contract, *entities.SalesOutbound) {
	t.Helper()
	db := openSalesTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Serial transactions must still reject snapshots read before a previous commit.
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := context.Background()
	purchases := newSalesOutboundPurchaseInboundService(db)
	inbound, err := purchases.CreateDraft(ctx, pi.CreateDraftParams{
		CreatedBy: "owner", SupplierName: "isolated supplier",
		Lines: []pi.LineParam{{ProductName: "isolated product", Qty: stock, UnitPriceCents: 1000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Submit(ctx, inbound.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Approve(ctx, inbound.ID, "owner", "owner"); err != nil {
		t.Fatal(err)
	}
	service := newSalesOutboundTestService(db)
	doc, err := service.CreateDraft(ctx, CreateDraftParams{CreatedBy: "owner", CustomerName: "isolated customer", Lines: lines})
	if err != nil {
		t.Fatal(err)
	}
	return db, service, doc
}

func assertSalesPosting(t *testing.T, db *gorm.DB, doc *entities.SalesOutbound, status string, stock, movements, due int64) {
	t.Helper()
	var stored entities.SalesOutbound
	if err := db.First(&stored, "id = ?", doc.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Status != status {
		t.Errorf("sales state: want %s got %s", status, stored.Status)
	}
	var quantity, count int64
	if err := db.Raw(`SELECT COALESCE(SUM(qty_delta),0) FROM stock_movements WHERE warehouse_id=? AND product_id=?`, doc.WarehouseID, doc.Lines[0].ProductID).Scan(&quantity).Error; err != nil {
		t.Fatal(err)
	}
	if quantity != stock {
		t.Errorf("stock duplicated or lost: want %d got %d", stock, quantity)
	}
	if err := db.Model(&entities.StockMovement{}).Where("doc_type=? AND doc_id=?", docType, doc.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != movements {
		t.Errorf("sales movement count: want %d got %d", movements, count)
	}
	var ledgers []entities.SettlementLedger
	if err := db.Where("source_doc_type=? AND source_doc_id=?", docType, doc.ID).Find(&ledgers).Error; err != nil {
		t.Fatal(err)
	}
	if movements == 0 {
		if len(ledgers) != 0 {
			t.Error("unposted sale left a receivable")
		}
	} else if len(ledgers) != 1 || ledgers[0].AmountDueCents != due || ledgers[0].AmountOutstandingCents != due || ledgers[0].Direction != shared.SettlementDirectionReceivable {
		t.Error("sales receivable does not match the posted source")
	}
	if err := db.Model(&entities.AuditLog{}).Where("action=? AND doc_type=? AND doc_id=?", "sales_outbound.approved", docType, doc.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	wantAudit := int64(0)
	if movements > 0 {
		wantAudit = 1
	}
	if count != wantAudit {
		t.Errorf("approval audit count: want %d got %d", wantAudit, count)
	}
}

func TestSalesConcurrentApprovePostsOnce(t *testing.T) {
	db, _, doc := salesPostingFixture(t, 40, []LineParam{{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1500}})
	service := newSalesOutboundTestService(db)
	if _, err := service.Submit(context.Background(), doc.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	const requests = 20
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	arrived, release := make(chan struct{}, requests), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	stale := New(sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), salesReadBarrier{repo.NewSalesOutboundRepository(db), arrived, release}, repo.NewStockMovementRepository(db))
	results := make(chan error, requests)
	for range requests {
		go func() { _, err := stale.Approve(ctx, doc.ID, "owner", "owner"); results <- err }()
	}
	for range requests {
		select {
		case <-arrived:
		case <-ctx.Done():
			t.Fatal("approval read barrier timed out")
		}
	}
	unblock()
	successes := 0
	for range requests {
		select {
		case err := <-results:
			if err == nil {
				successes++
			}
		case <-ctx.Done():
			t.Fatal("approval completion timed out")
		}
	}
	if successes != 1 {
		t.Errorf("one approval may succeed, got %d", successes)
	}
	assertSalesPosting(t, db, doc, shared.DocStatusCompleted, 39, 1, 1500)
}

func TestSalesStaleActionsCannotUndoApproval(t *testing.T) {
	for _, action := range []string{"submit", "cancel"} {
		t.Run(action, func(t *testing.T) {
			db, service, doc := salesPostingFixture(t, 2, []LineParam{{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1500}})
			if action == "cancel" {
				if _, err := service.Submit(context.Background(), doc.ID, "owner"); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			arrived, release := make(chan struct{}, 1), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer unblock()
			stale := New(sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), salesReadBarrier{repo.NewSalesOutboundRepository(db), arrived, release}, repo.NewStockMovementRepository(db))
			result := make(chan error, 1)
			go func() {
				var err error
				if action == "submit" {
					_, err = stale.Submit(ctx, doc.ID, "owner")
				} else {
					_, err = stale.Cancel(ctx, doc.ID, "owner", "owner")
				}
				result <- err
			}()
			select {
			case <-arrived:
			case <-ctx.Done():
				t.Fatal("stale action read timed out")
			}
			if action == "submit" {
				if _, err := service.Submit(ctx, doc.ID, "owner"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := service.Approve(ctx, doc.ID, "owner", "owner"); err != nil {
				t.Fatal(err)
			}
			unblock()
			select {
			case err := <-result:
				if err == nil {
					t.Error("stale action overwrote a completed sale")
				}
			case <-ctx.Done():
				t.Fatal("stale action completion timed out")
			}
			assertSalesPosting(t, db, doc, shared.DocStatusCompleted, 1, 1, 1500)
		})
	}
}

func TestSalesDuplicateProductLinesCannotOversell(t *testing.T) {
	db, service, doc := salesPostingFixture(t, 1, []LineParam{
		{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1500},
		{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1700},
	})
	ctx := context.Background()
	if _, err := service.Submit(ctx, doc.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, doc.ID, "owner", "owner"); err == nil {
		t.Error("combined product demand exceeded available stock")
	}
	assertSalesPosting(t, db, doc, shared.DocStatusPendingReview, 1, 0, 0)
}

func TestSalesDuplicateProductLinesWithinStockKeepSeparatePrices(t *testing.T) {
	db, service, doc := salesPostingFixture(t, 2, []LineParam{
		{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1500},
		{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1700},
	})
	ctx := context.Background()
	if _, err := service.Submit(ctx, doc.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, doc.ID, "owner", "owner"); err != nil {
		t.Fatal(err)
	}
	assertSalesPosting(t, db, doc, shared.DocStatusCompleted, 0, 2, 3200)
	var cost int64
	if err := db.Raw(`SELECT SUM(line_cost_cents) FROM sales_outbound_lines WHERE sales_outbound_id=?`, doc.ID).Scan(&cost).Error; err != nil {
		t.Fatal(err)
	}
	if cost != 2000 {
		t.Errorf("two sold units should retain their 2000-cent cost, got %d", cost)
	}
}

func TestSalesAuditFailureRollsBackPostingAndCanRetry(t *testing.T) {
	db, service, doc := salesPostingFixture(t, 2, []LineParam{{ProductName: "isolated product", Qty: 1, UnitPriceCents: 1500}})
	ctx := context.Background()
	if _, err := service.Submit(ctx, doc.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TRIGGER fail_sales_audit BEFORE INSERT ON audit_logs
		WHEN NEW.action='sales_outbound.approved' BEGIN SELECT RAISE(ABORT,'injected sales audit failure'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, doc.ID, "owner", "owner"); err == nil {
		t.Fatal("approval ignored the audit write failure")
	}
	assertSalesPosting(t, db, doc, shared.DocStatusPendingReview, 2, 0, 0)
	var cost int64
	if err := db.Raw(`SELECT SUM(line_cost_cents) FROM sales_outbound_lines WHERE sales_outbound_id=?`, doc.ID).Scan(&cost).Error; err != nil {
		t.Fatal(err)
	}
	if cost != 0 {
		t.Error("failed approval retained line cost writes")
	}
	if err := db.Exec(`DROP TRIGGER fail_sales_audit`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, doc.ID, "owner", "owner"); err != nil {
		t.Fatal(err)
	}
	assertSalesPosting(t, db, doc, shared.DocStatusCompleted, 1, 1, 1500)
}

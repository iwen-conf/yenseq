package purchaseinbound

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
	"cloudpsi-backend/internal/usecase/shared"
	sa "cloudpsi-backend/internal/usecase/stockadjust"
	fixture "cloudpsi-backend/internal/usecase/supplychaintest"
	"gorm.io/gorm"
)

type purchaseReadBarrier struct {
	repositories.PurchaseInbound
	arrived chan struct{}
	release <-chan struct{}
}

func (r purchaseReadBarrier) GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	doc, err := r.PurchaseInbound.GetByID(ctx, id)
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

func purchasePostingFixture(t *testing.T) (*gorm.DB, context.Context, Contract, *entities.PurchaseInbound) {
	t.Helper()
	db := fixture.OpenDB(t, t.Name())
	fixture.Seed(t, db)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Serial transactions still must reject snapshots read before a previous commit.
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := shared.WithActorScope(shared.WithActorRole(context.Background(), "owner"), &authdomain.ActorScope{UserID: fixture.UserOwnerID, BaseRole: "owner", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{fixture.StoreAID}, WarehouseIDs: []string{fixture.WarehouseAID}})
	q, tx, moves := sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), repo.NewStockMovementRepository(db)
	adjust := sa.New(q, tx, repo.NewStockAdjustRepository(db), moves)
	opening, err := adjust.CreateDraft(ctx, sa.CreateDraftParams{CreatedBy: fixture.UserOwnerID, Reason: "isolated opening", Lines: []sa.LineParam{{ProductCode: "SKU-ALPHA", QtyDelta: 10}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adjust.Submit(ctx, opening.ID, fixture.UserOwnerID); err != nil {
		t.Fatal(err)
	}
	if _, err := adjust.Approve(ctx, opening.ID, fixture.UserOwnerID, "owner"); err != nil {
		t.Fatal(err)
	}
	service := New(q, tx, repo.NewPurchaseInboundRepository(db), moves)
	doc, err := service.CreateDraft(ctx, CreateDraftParams{CreatedBy: fixture.UserOwnerID, SupplierName: "fixture supplier", Lines: []LineParam{{ProductCode: "SKU-ALPHA", Qty: 5, UnitPriceCents: 1000}}})
	if err != nil {
		t.Fatal(err)
	}
	return db, ctx, service, doc
}

func assertPurchasePosting(t *testing.T, db *gorm.DB, docID, status string, qty, movementCount, payable int64) {
	t.Helper()
	var doc entities.PurchaseInbound
	if err := db.First(&doc, "id = ?", docID).Error; err != nil {
		t.Fatal(err)
	}
	if doc.Status != status {
		t.Errorf("purchase status: want %s got %s", status, doc.Status)
	}
	var sum int64
	if err := db.Raw(`SELECT COALESCE(SUM(qty_delta),0) FROM stock_movements WHERE warehouse_id=? AND product_id=?`, fixture.WarehouseAID, fixture.ProductAlphaID).Scan(&sum).Error; err != nil {
		t.Fatal(err)
	}
	if sum != qty {
		t.Errorf("purchase stock duplicated or lost: want %d got %d", qty, sum)
	}
	var count int64
	if err := db.Model(&entities.StockMovement{}).Where("doc_type=? AND doc_id=?", "PurchaseInbound", docID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != movementCount {
		t.Errorf("purchase source movement count: want %d got %d", movementCount, count)
	}
	var ledgers []entities.SettlementLedger
	if err := db.Where("source_doc_type=? AND source_doc_id=?", "PurchaseInbound", docID).Find(&ledgers).Error; err != nil {
		t.Fatal(err)
	}
	if payable == 0 {
		if len(ledgers) != 0 {
			t.Errorf("unposted purchase left payables: %+v", ledgers)
		}
		return
	}
	if len(ledgers) != 1 {
		t.Fatalf("purchase payable count: %d", len(ledgers))
	}
	l := ledgers[0]
	if l.AmountDueCents != payable || l.AmountOutstandingCents != payable || l.Direction != "PAYABLE" || l.SourceDocNo != doc.No {
		t.Errorf("purchase payable mismatch: %+v", l)
	}
}

func TestPurchaseConcurrentApprovePostsOnce(t *testing.T) {
	db, ctx, service, doc := purchasePostingFixture(t)
	if _, err := service.Submit(ctx, doc.ID, fixture.UserOwnerID); err != nil {
		t.Fatal(err)
	}
	const requests = 20
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	arrived, release := make(chan struct{}, requests), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	stale := New(sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), purchaseReadBarrier{repo.NewPurchaseInboundRepository(db), arrived, release}, repo.NewStockMovementRepository(db))
	results := make(chan error, requests)
	for i := 0; i < requests; i++ {
		go func() { _, err := stale.Approve(ctx, doc.ID, fixture.UserOwnerID, "owner"); results <- err }()
	}
	for i := 0; i < requests; i++ {
		select {
		case <-arrived:
		case <-ctx.Done():
			t.Fatal("approval read barrier timed out")
		}
	}
	unblock()
	success := 0
	for i := 0; i < requests; i++ {
		select {
		case err := <-results:
			if err == nil {
				success++
			}
		case <-ctx.Done():
			t.Fatal("approval completion timed out")
		}
	}
	assertPurchasePosting(t, db, doc.ID, "COMPLETED", 15, 1, 5000)
	if success != 1 {
		t.Errorf("only one approval may succeed: got %d", success)
	}
}

func TestPurchaseStaleCancelCannotUndoApproval(t *testing.T) {
	db, ctx, service, doc := purchasePostingFixture(t)
	if _, err := service.Submit(ctx, doc.ID, fixture.UserOwnerID); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	arrived, release := make(chan struct{}, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	stale := New(sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), purchaseReadBarrier{repo.NewPurchaseInboundRepository(db), arrived, release}, repo.NewStockMovementRepository(db))
	result := make(chan error, 1)
	go func() { _, err := stale.Cancel(ctx, doc.ID, fixture.UserOwnerID, "owner"); result <- err }()
	select {
	case <-arrived:
	case <-ctx.Done():
		t.Fatal("cancel read barrier timed out")
	}
	if _, err := service.Approve(ctx, doc.ID, fixture.UserOwnerID, "owner"); err != nil {
		t.Fatal(err)
	}
	unblock()
	select {
	case err := <-result:
		if err == nil {
			t.Error("stale cancellation overwrote completed purchase")
		}
	case <-ctx.Done():
		t.Fatal("cancel completion timed out")
	}
	assertPurchasePosting(t, db, doc.ID, "COMPLETED", 15, 1, 5000)
}

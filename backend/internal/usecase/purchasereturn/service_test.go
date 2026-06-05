package purchasereturn

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func openPurchaseReturnTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func newPurchaseReturnPurchaseInboundService(db *gorm.DB) pi.Contract {
	return pi.NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newPurchaseReturnTestService(db *gorm.DB) Contract {
	return NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewPurchaseReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestApproveCreatesSupplierReceivable(t *testing.T) {
	t.Parallel()

	db := openPurchaseReturnTestDB(t)
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:              "supplier-return",
		Status:          "active",
		Name:            "退货供应商",
		PaymentTermDays: 5,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                "product-return",
		Status:            "active",
		Name:              "牛奶",
		DefaultTaxRateBps: 500,
		TaxMode:           "EXCLUSIVE",
		CreatedAt:         now,
		UpdatedAt:         now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	purchaseSvc := newPurchaseReturnPurchaseInboundService(db)
	returnSvc := newPurchaseReturnTestService(db)

	inbound, err := purchaseSvc.CreateDraft(context.Background(), pi.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "退货供应商",
		Lines: []pi.LineParam{
			{ProductName: "牛奶", Qty: 10, UnitPriceCents: 1000},
		},
	})
	if err != nil {
		t.Fatalf("create inbound: %v", err)
	}
	if _, err := purchaseSvc.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseSvc.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	doc, err := returnSvc.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:   "owner-1",
		SourceDocID: inbound.ID,
		Remark:      "供应商退货",
	})
	if err != nil {
		t.Fatalf("create return: %v", err)
	}
	if _, err := returnSvc.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit return: %v", err)
	}
	if _, err := returnSvc.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve return: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	if ledger.Direction != shared.SettlementDirectionReceivable {
		t.Fatalf("expected receivable ledger, got %q", ledger.Direction)
	}
	if ledger.CounterpartyType != shared.SettlementCounterpartySupplier {
		t.Fatalf("expected supplier counterparty, got %q", ledger.CounterpartyType)
	}
	if ledger.AmountDueCents != 10500 {
		t.Fatalf("unexpected return ledger amount: %d", ledger.AmountDueCents)
	}

	var movement entities.StockMovement
	if err := db.First(&movement, "doc_id = ? AND movement_type = ?", doc.ID, shared.MovementOutboundPurchaseReturn).Error; err != nil {
		t.Fatalf("load movement: %v", err)
	}
	if movement.QtyDelta != -10 {
		t.Fatalf("unexpected movement qty: %d", movement.QtyDelta)
	}

	_, err = returnSvc.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:   "owner-1",
		SourceDocID: inbound.ID,
	})
	if err == nil || err.Error() != "NOTHING_TO_RETURN" {
		t.Fatalf("expected NOTHING_TO_RETURN, got %v", err)
	}
}

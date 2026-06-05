package salesreturn

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	so "cloudpsi-backend/internal/usecase/salesoutbound"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func openSalesReturnTestDB(t *testing.T) *gorm.DB {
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

func newSalesReturnPurchaseInboundService(db *gorm.DB) pi.Contract {
	return pi.NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newSalesReturnSalesOutboundService(db *gorm.DB) so.Contract {
	return so.NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newSalesReturnTestService(db *gorm.DB) Contract {
	return NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewSalesReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestApproveCreatesCustomerPayable(t *testing.T) {
	t.Parallel()

	db := openSalesReturnTestDB(t)
	now := time.Now().UTC()
	if err := db.Create(&entities.Customer{
		ID:              "customer-return",
		Status:          "active",
		Name:            "退货客户",
		PaymentTermDays: 15,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                "product-sales-return",
		Status:            "active",
		Name:              "面包",
		DefaultTaxRateBps: 800,
		TaxMode:           "EXCLUSIVE",
		CreatedAt:         now,
		UpdatedAt:         now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	purchaseSvc := newSalesReturnPurchaseInboundService(db)
	salesSvc := newSalesReturnSalesOutboundService(db)
	returnSvc := newSalesReturnTestService(db)

	inbound, err := purchaseSvc.CreateDraft(context.Background(), pi.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "进货商",
		Lines: []pi.LineParam{
			{ProductName: "面包", Qty: 10, UnitPriceCents: 400},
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

	outbound, err := salesSvc.CreateDraft(context.Background(), so.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "退货客户",
		Lines: []so.LineParam{
			{ProductName: "面包", Qty: 3, UnitPriceCents: 1000},
		},
	})
	if err != nil {
		t.Fatalf("create outbound: %v", err)
	}
	if _, err := salesSvc.Submit(context.Background(), outbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit outbound: %v", err)
	}
	if _, err := salesSvc.Approve(context.Background(), outbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve outbound: %v", err)
	}

	doc, err := returnSvc.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:   "owner-1",
		SourceDocID: outbound.ID,
		Remark:      "客户退货",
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
	if ledger.Direction != shared.SettlementDirectionPayable {
		t.Fatalf("expected payable ledger, got %q", ledger.Direction)
	}
	if ledger.CounterpartyType != shared.SettlementCounterpartyCustomer {
		t.Fatalf("expected customer counterparty, got %q", ledger.CounterpartyType)
	}
	if ledger.AmountDueCents != 3240 {
		t.Fatalf("unexpected return ledger amount: %d", ledger.AmountDueCents)
	}

	var movement entities.StockMovement
	if err := db.First(&movement, "doc_id = ? AND movement_type = ?", doc.ID, shared.MovementInboundSalesReturn).Error; err != nil {
		t.Fatalf("load movement: %v", err)
	}
	if movement.QtyDelta != 3 {
		t.Fatalf("unexpected movement qty: %d", movement.QtyDelta)
	}
	if movement.UnitCostCents != 400 {
		t.Fatalf("unexpected movement unit cost: %d", movement.UnitCostCents)
	}
	if !ledger.DueAt.Equal(doc.OccurredAt) {
		t.Fatalf("sales return due_at should equal occurred_at, got due=%s occurred=%s", ledger.DueAt, doc.OccurredAt)
	}
}

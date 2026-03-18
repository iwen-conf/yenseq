package salesoutbound

import (
	"context"
	"fmt"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func openSalesTestDB(t *testing.T) *gorm.DB {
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

func TestApproveCreatesReceivableLedger(t *testing.T) {
	t.Parallel()

	db := openSalesTestDB(t)
	purchaseService := pi.NewService(db)
	salesService := NewService(db)

	inbound, err := purchaseService.CreateDraft(context.Background(), pi.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "进货商",
		Lines: []pi.LineParam{
			{ProductName: "纸巾", Qty: 10, UnitPriceCents: 500},
		},
	})
	if err != nil {
		t.Fatalf("create inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	outbound, err := salesService.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "零售客户",
		Lines: []LineParam{
			{ProductName: "纸巾", Qty: 4, UnitPriceCents: 800},
		},
	})
	if err != nil {
		t.Fatalf("create outbound draft: %v", err)
	}
	if _, err := salesService.Submit(context.Background(), outbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit outbound: %v", err)
	}
	if _, err := salesService.Approve(context.Background(), outbound.ID, "owner-1"); err != nil {
		t.Fatalf("approve outbound: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", outbound.ID).Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	if ledger.Direction != shared.SettlementDirectionReceivable {
		t.Fatalf("expected receivable ledger, got %q", ledger.Direction)
	}
	if ledger.AmountDueCents != 3200 || ledger.AmountOutstandingCents != 3200 {
		t.Fatalf("unexpected ledger amount: due=%d outstanding=%d", ledger.AmountDueCents, ledger.AmountOutstandingCents)
	}
}

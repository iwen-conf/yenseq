package purchaseinbound

import (
	"context"
	"fmt"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func openPurchaseTestDB(t *testing.T) *gorm.DB {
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

func TestApproveCreatesPayableLedger(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := NewService(db)

	doc, err := service.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "杭州供应商",
		Lines: []LineParam{
			{ProductName: "可乐", Qty: 5, UnitPriceCents: 320},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("approve: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	if ledger.Direction != shared.SettlementDirectionPayable {
		t.Fatalf("expected payable ledger, got %q", ledger.Direction)
	}
	if ledger.AmountDueCents != 1600 || ledger.AmountOutstandingCents != 1600 {
		t.Fatalf("unexpected ledger amount: due=%d outstanding=%d", ledger.AmountDueCents, ledger.AmountOutstandingCents)
	}
}

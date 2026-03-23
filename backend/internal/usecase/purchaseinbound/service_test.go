package purchaseinbound

import (
	"context"
	"fmt"
	"testing"
	"time"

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
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:              "supplier-1",
		Status:          "active",
		Name:            "杭州供应商",
		PaymentTermDays: 14,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                "product-1",
		Status:            "active",
		Name:              "可乐",
		DefaultTaxRateBps: 1300,
		TaxMode:           "EXCLUSIVE",
		CreatedAt:         now,
		UpdatedAt:         now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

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
	if ledger.AmountDueCents != 1808 || ledger.AmountOutstandingCents != 1808 {
		t.Fatalf("unexpected ledger amount: due=%d outstanding=%d", ledger.AmountDueCents, ledger.AmountOutstandingCents)
	}
	if doc.AmountExclTaxCents != 1600 || doc.AmountTaxCents != 208 || doc.AmountTotalCents != 1808 {
		t.Fatalf("unexpected purchase totals: excl=%d tax=%d total=%d", doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents)
	}
	if doc.DueAt.Sub(doc.OccurredAt) < 14*24*time.Hour-time.Minute || doc.DueAt.Sub(doc.OccurredAt) > 14*24*time.Hour+time.Minute {
		t.Fatalf("unexpected due at: occurred=%s due=%s", doc.OccurredAt, doc.DueAt)
	}
}

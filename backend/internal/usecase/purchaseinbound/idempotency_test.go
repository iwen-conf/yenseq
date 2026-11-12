package purchaseinbound

import (
	"context"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
)

func TestCreateDraftReplaysByIdempotencyKey(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	p := CreateDraftParams{
		CreatedBy:      "owner-1",
		IdempotencyKey: "purchase-create-1",
		SupplierName:   "幂等供应商",
		Lines:          []LineParam{{ProductName: "幂等商品", Qty: 5, UnitPriceCents: 1000}},
	}
	first, err := service.CreateDraft(context.Background(), p)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, err := service.CreateDraft(context.Background(), p)
	if err != nil {
		t.Fatalf("replay create: %v", err)
	}
	if second.ID != first.ID || second.No != first.No {
		t.Fatalf("replay returned a different document: first=%s/%s second=%s/%s", first.ID, first.No, second.ID, second.No)
	}
	var count int64
	if err := db.Model(&entities.PurchaseInbound{}).Where("created_by = ? AND idempotency_key = ?", p.CreatedBy, p.IdempotencyKey).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one idempotent draft, got %d", count)
	}
	var movements int64
	if err := db.Model(&entities.StockMovement{}).Where("doc_type = ?", "PurchaseInbound").Count(&movements).Error; err != nil {
		t.Fatal(err)
	}
	if movements != 0 {
		t.Fatalf("draft creation posted stock movements: %d", movements)
	}
	var ledgers int64
	if err := db.Model(&entities.SettlementLedger{}).Where("source_doc_type = ?", "PurchaseInbound").Count(&ledgers).Error; err != nil {
		t.Fatal(err)
	}
	if ledgers != 0 {
		t.Fatalf("draft creation posted payables: %d", ledgers)
	}
}

func TestCreateDraftRejectsIdempotencyKeyReuse(t *testing.T) {
	t.Parallel()

	service := newPurchaseInboundTestService(openPurchaseTestDB(t))
	base := CreateDraftParams{
		CreatedBy:      "owner-1",
		IdempotencyKey: "purchase-create-conflict",
		SupplierName:   "幂等供应商",
		Lines:          []LineParam{{ProductName: "幂等商品", Qty: 5, UnitPriceCents: 1000}},
	}
	if _, err := service.CreateDraft(context.Background(), base); err != nil {
		t.Fatalf("first create: %v", err)
	}
	base.Lines[0].Qty = 6
	if _, err := service.CreateDraft(context.Background(), base); err == nil || err.Error() != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("expected IDEMPOTENCY_KEY_REUSED, got %v", err)
	}
}

package purchaseinbound

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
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

func newPurchaseInboundTestService(db *gorm.DB) Contract {
	return NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestApproveCreatesPayableLedger(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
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
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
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

func TestApproveRejectsByDynamicReviewPermission(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:              "supplier-2",
		Status:          "active",
		Name:            "被限制供应商",
		PaymentTermDays: 14,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                "product-2",
		Status:            "active",
		Name:              "被限制可乐",
		DefaultTaxRateBps: 1300,
		TaxMode:           "EXCLUSIVE",
		CreatedAt:         now,
		UpdatedAt:         now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Admin.ReviewPurchaseInbound = false
	settings.UpdatedAt = now
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if err := db.Create(&entities.SystemSetting{
		Key:       shared.AdminConsoleSettingKey,
		ValueJSON: string(raw),
		UpdatedBy: "owner-1",
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	doc, err := service.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "被限制供应商",
		Lines: []LineParam{
			{ProductName: "被限制可乐", Qty: 5, UnitPriceCents: 320},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "admin-1", "admin"); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

func TestCreateDraftFallsBackToDefaultPurchasePriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:              "supplier-3",
		Status:          "active",
		Name:            "默认价供应商",
		PaymentTermDays: 7,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                        "product-3",
		Status:                    "active",
		Name:                      "默认价采购商品",
		DefaultPurchasePriceCents: 320,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Buyer.EditPurchasePrice = false
	settings.UpdatedAt = now
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if err := db.Create(&entities.SystemSetting{
		Key:       shared.AdminConsoleSettingKey,
		ValueJSON: string(raw),
		UpdatedBy: "owner-1",
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	doc, err := service.CreateDraft(shared.WithActorRole(context.Background(), "buyer"), CreateDraftParams{
		CreatedBy:    "buyer-1",
		SupplierName: "默认价供应商",
		Lines: []LineParam{
			{ProductName: "默认价采购商品", Qty: 2, UnitPriceCents: 0},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].UnitPriceCents != 320 {
		t.Fatalf("expected default purchase price 320, got %+v", doc.Lines)
	}
}

func TestCreateDraftRejectsNonDefaultPurchasePriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:              "supplier-4",
		Status:          "active",
		Name:            "限制价供应商",
		PaymentTermDays: 7,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                        "product-4",
		Status:                    "active",
		Name:                      "限制价采购商品",
		DefaultPurchasePriceCents: 320,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Buyer.EditPurchasePrice = false
	settings.UpdatedAt = now
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if err := db.Create(&entities.SystemSetting{
		Key:       shared.AdminConsoleSettingKey,
		ValueJSON: string(raw),
		UpdatedBy: "owner-1",
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	_, err = service.CreateDraft(shared.WithActorRole(context.Background(), "buyer"), CreateDraftParams{
		CreatedBy:    "buyer-1",
		SupplierName: "限制价供应商",
		Lines: []LineParam{
			{ProductName: "限制价采购商品", Qty: 2, UnitPriceCents: 500},
		},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

func TestCreateDraftResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Supplier{
		ID:        "supplier-code",
		Status:    "active",
		Name:      "扫码供应商",
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	for _, product := range []entities.Product{
		{ID: "product-sku", Status: "active", Name: "SKU 商品", SKUCode: "SKU-CODE-1", DefaultPurchasePriceCents: 100, TaxMode: "EXCLUSIVE", CreatedAt: now, UpdatedAt: now},
		{ID: "product-barcode", Status: "active", Name: "条码商品", Barcode: "BAR-CODE-1", DefaultPurchasePriceCents: 200, TaxMode: "EXCLUSIVE", CreatedAt: now, UpdatedAt: now},
	} {
		item := product
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("seed product %s: %v", product.ID, err)
		}
	}

	attachmentURL := "/api/v1/settlements/attachments/voucher-pi.pdf?name=pi.pdf"
	doc, err := service.CreateDraft(context.Background(), CreateDraftParams{
		CreatedBy:           "owner-1",
		SupplierName:        "扫码供应商",
		EvidenceAttachments: []string{"  " + attachmentURL + "  ", "", attachmentURL},
		Lines: []LineParam{
			{ProductCode: "SKU-CODE-1", Qty: 1, UnitPriceCents: 100},
			{ProductCode: "BAR-CODE-1", Qty: 2, UnitPriceCents: 200},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if len(doc.Lines) != 2 || doc.Lines[0].ProductID != "product-sku" || doc.Lines[1].ProductID != "product-barcode" {
		t.Fatalf("unexpected resolved lines: %+v", doc.Lines)
	}
	if len(doc.EvidenceAttachments) != 1 || doc.EvidenceAttachments[0] != attachmentURL {
		t.Fatalf("unexpected evidence attachments: %+v", doc.EvidenceAttachments)
	}
}

func TestSupplyChainLeadCanCreateSubmitAndApprove(t *testing.T) {
	t.Parallel()

	db := openPurchaseTestDB(t)
	service := newPurchaseInboundTestService(db)
	ctx := shared.WithActorRole(context.Background(), "supply_chain_lead")
	doc, err := service.CreateDraft(ctx, CreateDraftParams{
		CreatedBy:    "supply-1",
		SupplierName: "供应链供应商",
		Lines:        []LineParam{{ProductName: "供应链采购商品", Qty: 2, UnitPriceCents: 300}},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := service.Submit(ctx, doc.ID, "supply-1"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "supply-1", "supply_chain_lead"); err != nil {
		t.Fatalf("approve: %v", err)
	}
}

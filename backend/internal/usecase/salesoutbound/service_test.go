package salesoutbound

import (
	"context"
	"encoding/json"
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

func newSalesOutboundPurchaseInboundService(db *gorm.DB) pi.Contract {
	return pi.NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newSalesOutboundTestService(db *gorm.DB) Contract {
	return NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestApproveCreatesReceivableLedger(t *testing.T) {
	t.Parallel()

	db := openSalesTestDB(t)
	now := time.Now().UTC()
	if err := db.Create(&entities.Customer{
		ID:              "customer-1",
		Status:          "active",
		Name:            "零售客户",
		PaymentTermDays: 7,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                "product-paper",
		Status:            "active",
		Name:              "纸巾",
		DefaultTaxRateBps: 600,
		TaxMode:           "EXCLUSIVE",
		CreatedAt:         now,
		UpdatedAt:         now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	purchaseService := newSalesOutboundPurchaseInboundService(db)
	salesService := newSalesOutboundTestService(db)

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
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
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
	if _, err := salesService.Approve(context.Background(), outbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve outbound: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", outbound.ID).Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	if ledger.Direction != shared.SettlementDirectionReceivable {
		t.Fatalf("expected receivable ledger, got %q", ledger.Direction)
	}
	if ledger.AmountDueCents != 3392 || ledger.AmountOutstandingCents != 3392 {
		t.Fatalf("unexpected ledger amount: due=%d outstanding=%d", ledger.AmountDueCents, ledger.AmountOutstandingCents)
	}
	if outbound.AmountExclTaxCents != 3200 || outbound.AmountTaxCents != 192 || outbound.AmountTotalCents != 3392 {
		t.Fatalf("unexpected sales totals: excl=%d tax=%d total=%d", outbound.AmountExclTaxCents, outbound.AmountTaxCents, outbound.AmountTotalCents)
	}
	if outbound.DueAt.Sub(outbound.OccurredAt) < 7*24*time.Hour-time.Minute || outbound.DueAt.Sub(outbound.OccurredAt) > 7*24*time.Hour+time.Minute {
		t.Fatalf("unexpected due at: occurred=%s due=%s", outbound.OccurredAt, outbound.DueAt)
	}
	detailed, err := salesService.Get(context.Background(), outbound.ID)
	if err != nil {
		t.Fatalf("reload outbound: %v", err)
	}
	if detailed == nil || len(detailed.Lines) != 1 {
		t.Fatalf("unexpected outbound detail: %+v", detailed)
	}
	line := detailed.Lines[0]
	if line.UnitCostCents != 500 || line.LineCostCents != 2000 || line.LineGrossProfitCents != 1200 {
		t.Fatalf("unexpected sales cost fields: unit=%d cost=%d profit=%d", line.UnitCostCents, line.LineCostCents, line.LineGrossProfitCents)
	}
}

func TestCreateDraftFallsBackToDefaultSalesPriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openSalesTestDB(t)
	service := newSalesOutboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Customer{
		ID:              "customer-2",
		Status:          "active",
		Name:            "默认价客户",
		PaymentTermDays: 7,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                    "product-2",
		Status:                "active",
		Name:                  "默认价销售商品",
		DefaultSalePriceCents: 680,
		DefaultTaxRateBps:     600,
		TaxMode:               "EXCLUSIVE",
		CreatedAt:             now,
		UpdatedAt:             now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Seller.EditSalesPrice = false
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

	doc, err := service.CreateDraft(shared.WithActorRole(context.Background(), "seller"), CreateDraftParams{
		CreatedBy:    "seller-1",
		CustomerName: "默认价客户",
		Lines: []LineParam{
			{ProductName: "默认价销售商品", Qty: 2, UnitPriceCents: 0},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].UnitPriceCents != 680 {
		t.Fatalf("expected default sales price 680, got %+v", doc.Lines)
	}
}

func TestCreateDraftRejectsNonDefaultSalesPriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openSalesTestDB(t)
	service := newSalesOutboundTestService(db)
	now := time.Now().UTC()
	if err := db.Create(&entities.Customer{
		ID:              "customer-3",
		Status:          "active",
		Name:            "限制价客户",
		PaymentTermDays: 7,
		CreatedAt:       now,
		UpdatedAt:       now,
	}).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if err := db.Create(&entities.Product{
		ID:                    "product-3",
		Status:                "active",
		Name:                  "限制价销售商品",
		DefaultSalePriceCents: 680,
		DefaultTaxRateBps:     600,
		TaxMode:               "EXCLUSIVE",
		CreatedAt:             now,
		UpdatedAt:             now,
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Seller.EditSalesPrice = false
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

	_, err = service.CreateDraft(shared.WithActorRole(context.Background(), "seller"), CreateDraftParams{
		CreatedBy:    "seller-1",
		CustomerName: "限制价客户",
		Lines: []LineParam{
			{ProductName: "限制价销售商品", Qty: 2, UnitPriceCents: 1000},
		},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

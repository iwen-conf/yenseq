package wire

import (
	"testing"
	"time"

	"cloudpsi-backend/internal/bootstrap"
	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"github.com/google/uuid"
)

func TestBackfillLegacyProductCategories(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:wire-backfill?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	now := time.Now().UTC()
	product := &entities.Product{
		ID:                        uuid.NewString(),
		Status:                    "active",
		Name:                      "老商品",
		CategoryName:              "饮料",
		DefaultPurchasePriceCents: 100,
		DefaultSalePriceCents:     120,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	if err := bootstrap.BackfillLegacyProductCategories(t.Context(), sqlite.NewGormQuerier(db)); err != nil {
		t.Fatalf("backfill categories: %v", err)
	}
	if err := bootstrap.BackfillLegacyProductCategories(t.Context(), sqlite.NewGormQuerier(db)); err != nil {
		t.Fatalf("backfill categories second run: %v", err)
	}

	var categories []entities.ProductCategory
	if err := db.Find(&categories).Error; err != nil {
		t.Fatalf("load categories: %v", err)
	}
	if len(categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(categories))
	}
	if categories[0].Name != "饮料" {
		t.Fatalf("unexpected category: %+v", categories[0])
	}

	var reloaded entities.Product
	if err := db.First(&reloaded, "id = ?", product.ID).Error; err != nil {
		t.Fatalf("reload product: %v", err)
	}
	if reloaded.CategoryID == nil || *reloaded.CategoryID != categories[0].ID {
		t.Fatalf("unexpected category id after backfill: %+v", reloaded)
	}
}

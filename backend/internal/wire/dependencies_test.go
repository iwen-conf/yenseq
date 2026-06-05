package wire

import (
	"context"
	"errors"
	"testing"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

func TestApplyPostgresMigrationsSkipsNilPool(t *testing.T) {
	if err := applyPostgresMigrations(context.Background(), nil); err != nil {
		t.Fatalf("expected nil postgres pool to skip migrations, got %v", err)
	}
}

func TestNewDBWithDepsWrapsSchemaErrors(t *testing.T) {
	expected := errors.New("schema failed")
	cfg := &configs.Config{Database: configs.DatabaseConfig{SQLiteDSN: "file::memory:?cache=shared"}}

	_, err := newDBWithDeps(cfg, sqliteDBDeps{
		open: sqlite.OpenDB,
		initSchema: func(*gorm.DB) error {
			return expected
		},
		backfillLegacyProductCategories: func(context.Context, *gorm.DB) error {
			return nil
		},
	})
	if !errors.Is(err, expected) {
		t.Fatalf("expected wrapped schema error, got %v", err)
	}
	if err.Error() != "init sqlite schema failed: schema failed" {
		t.Fatalf("unexpected schema error: %v", err)
	}
}

func TestNewDBWithDepsWrapsBackfillErrors(t *testing.T) {
	expected := errors.New("backfill failed")
	cfg := &configs.Config{Database: configs.DatabaseConfig{SQLiteDSN: "file::memory:?cache=shared"}}

	_, err := newDBWithDeps(cfg, sqliteDBDeps{
		open:       sqlite.OpenDB,
		initSchema: sqlite.InitSchema,
		backfillLegacyProductCategories: func(context.Context, *gorm.DB) error {
			return expected
		},
	})
	if !errors.Is(err, expected) {
		t.Fatalf("expected wrapped backfill error, got %v", err)
	}
	if err.Error() != "backfill legacy product categories failed: backfill failed" {
		t.Fatalf("unexpected backfill error: %v", err)
	}
}

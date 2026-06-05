package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestUserRepositoryCreateAndLookup(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	repo := NewUserRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	subject := "oidc-subject-" + uuid.NewString()
	user := &entities.User{
		ID:           uuid.NewString(),
		Status:       "active",
		Email:        "repo-user@example.com",
		Nickname:     "repo-user",
		Role:         "owner",
		AuthProvider: "oidc",
		OIDCSubject:  &subject,
		PasswordHash: "hash",
		CreatedAt:    now,
	}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	gotByEmail, err := repo.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if gotByEmail == nil || gotByEmail.ID != user.ID || gotByEmail.Nickname != "repo-user" {
		t.Fatalf("unexpected get by email result: %+v", gotByEmail)
	}

	gotBySubject, err := repo.GetByOIDCSubject(ctx, subject)
	if err != nil {
		t.Fatalf("get by oidc subject: %v", err)
	}
	if gotBySubject == nil || gotBySubject.ID != user.ID {
		t.Fatalf("unexpected get by subject result: %+v", gotBySubject)
	}

	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
}

func TestProductRepositoryAssignsSKUFromCategorySequence(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	categoryRepo := NewProductCategoryRepository(pool)
	productRepo := NewProductRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	rootID := uuid.NewString()
	leafID := uuid.NewString()
	root := &entities.ProductCategory{
		ID:           rootID,
		Code:         "BEV",
		Name:         "Beverages",
		Path:         "/bev",
		Depth:        0,
		CodingPrefix: "BEV",
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := categoryRepo.Create(ctx, root); err != nil {
		t.Fatalf("create root category: %v", err)
	}

	leaf := &entities.ProductCategory{
		ID:           leafID,
		ParentID:     &rootID,
		Code:         "COLA",
		Name:         "Cola",
		Path:         "/bev/cola",
		Depth:        1,
		CodingPrefix: "COLA",
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := categoryRepo.Create(ctx, leaf); err != nil {
		t.Fatalf("create leaf category: %v", err)
	}

	peek, err := categoryRepo.PeekNextSKU(ctx, leafID)
	if err != nil {
		t.Fatalf("peek next sku: %v", err)
	}
	if peek != "BEV-COLA-0001" {
		t.Fatalf("expected peek sku BEV-COLA-0001, got %q", peek)
	}

	product := &entities.Product{
		ID:                        uuid.NewString(),
		Status:                    "active",
		Name:                      "Sparkling Cola",
		CategoryID:                &leafID,
		CategoryName:              leaf.Name,
		DefaultPurchasePriceCents: 320,
		DefaultSalePriceCents:     580,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}
	if err := productRepo.Create(ctx, product); err != nil {
		t.Fatalf("create product: %v", err)
	}
	if product.SKUCode != "BEV-COLA-0001" {
		t.Fatalf("expected assigned sku BEV-COLA-0001, got %q", product.SKUCode)
	}

	stored, err := productRepo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("get product: %v", err)
	}
	if stored == nil || stored.SKUCode != "BEV-COLA-0001" {
		t.Fatalf("unexpected stored product: %+v", stored)
	}

	updatedLeaf, err := categoryRepo.GetByID(ctx, leafID)
	if err != nil {
		t.Fatalf("reload category: %v", err)
	}
	if updatedLeaf == nil || updatedLeaf.SKUSequence != 1 {
		t.Fatalf("expected sku sequence 1, got %+v", updatedLeaf)
	}
}

func openRepositoryTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()

	dsn := repositoryTestDBDSN(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	schema := "cloudpsi_repo_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	if _, err := conn.Exec(ctx, fmt.Sprintf("CREATE SCHEMA %s", schema)); err != nil {
		_ = conn.Close(ctx)
		t.Fatalf("create schema: %v", err)
	}
	_ = conn.Close(ctx)

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = make(map[string]string)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	migrationsDir := findRepositoryMigrationsDir(t)
	if err := postgres.ApplyMigrations(ctx, pool, migrationsDir, postgres.MigrationUp); err != nil {
		pool.Close()
		t.Fatalf("apply migrations: %v", err)
	}

	cleanup := func() {
		pool.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			_, _ = conn.Exec(ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schema))
			_ = conn.Close(ctx)
		}
	}
	return pool, cleanup
}

func repositoryTestDBDSN(t *testing.T) string {
	t.Helper()

	if dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN")); dsn != "" {
		return dsn
	}

	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	portStr := strings.TrimSpace(os.Getenv("DB_PORT"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))

	if host == "" || user == "" || name == "" {
		t.Skip("skip db integration test: set POSTGRES_DSN or DB_HOST/DB_USER/DB_NAME")
		return ""
	}
	if portStr == "" {
		portStr = "5432"
	}
	if _, err := strconv.Atoi(portStr); err != nil {
		t.Skip("skip db integration test: invalid DB_PORT")
		return ""
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, portStr, user, password, name)
}

func findRepositoryMigrationsDir(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	for {
		candidate := filepath.Join(dir, "internal", "infrastructure", "gateways", "persistence", "postgres", "migrations", "up")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return filepath.Join(dir, "internal", "infrastructure", "gateways", "persistence", "postgres", "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("failed to find migrations dir from %s", dir)
		}
		dir = parent
	}
}

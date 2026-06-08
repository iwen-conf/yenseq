package bootstrap

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	supportscopes "cloudpsi-backend/internal/infrastructure/support/scopes"
	"gorm.io/gorm"
)

func TestBackfillLegacyDataMigratesV04SQLiteData(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	createLegacyV04Schema(t, db)
	occurredAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	seedLegacyV04Data(t, db, occurredAt)

	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init current schema over legacy schema: %v", err)
	}
	ctx := context.Background()
	seedRepos := SupplyChainSeedRepos{
		WorkflowDefs:    repo.NewWorkflowDefinitionRepository(db),
		Warehouses:      repo.NewWarehouseRepository(db),
		Products:        repo.NewProductRepository(db),
		OrgNodes:        repo.NewOrgNodeRepository(db),
		Stores:          repo.NewStoreRepository(db),
		Users:           repo.NewUserRepository(db),
		UserMemberships: repo.NewUserStoreMembershipRepository(db),
	}
	if err := SeedSupplyChainData(ctx, seedRepos); err != nil {
		t.Fatalf("seed current runtime data: %v", err)
	}
	if err := BackfillLegacyData(ctx, sqlite.NewGormQuerier(db)); err != nil {
		t.Fatalf("backfill legacy data: %v", err)
	}
	if err := BackfillLegacyData(ctx, sqlite.NewGormQuerier(db)); err != nil {
		t.Fatalf("backfill legacy data second run: %v", err)
	}

	var purchaseLine struct {
		Subtotal int64
		Total    int64
		TaxMode  string
	}
	if err := db.Raw(`
		SELECT line_subtotal_cents AS subtotal, line_total_cents AS total, tax_mode
		FROM purchase_inbound_lines
		WHERE id = ?
	`, "pil_legacy").Scan(&purchaseLine).Error; err != nil {
		t.Fatalf("load migrated purchase line: %v", err)
	}
	if purchaseLine.Subtotal != 600 || purchaseLine.Total != 600 || purchaseLine.TaxMode != "EXCLUSIVE" {
		t.Fatalf("unexpected purchase line migration: %+v", purchaseLine)
	}

	var purchaseDoc struct {
		AmountTotal int64
		StoreID     sql.NullString
		OrgNodeID   sql.NullString
		DueAt       time.Time
	}
	if err := db.Raw(`
		SELECT amount_total_cents AS amount_total, store_id, org_node_id, due_at
		FROM purchase_inbounds
		WHERE id = ?
	`, "pi_legacy").Scan(&purchaseDoc).Error; err != nil {
		t.Fatalf("load migrated purchase doc: %v", err)
	}
	if purchaseDoc.AmountTotal != 600 {
		t.Fatalf("expected purchase amount 600, got %+v", purchaseDoc)
	}
	if purchaseDoc.StoreID.String != legacyDefaultStoreID || purchaseDoc.OrgNodeID.String != legacyDefaultOrgID {
		t.Fatalf("expected legacy scope assignment, got %+v", purchaseDoc)
	}
	if !purchaseDoc.DueAt.Equal(occurredAt) {
		t.Fatalf("expected due_at to match occurred_at, got %s want %s", purchaseDoc.DueAt, occurredAt)
	}

	var stockScope struct {
		StoreID   sql.NullString
		OrgNodeID sql.NullString
	}
	if err := db.Raw(`
		SELECT store_id, org_node_id
		FROM stock_movements
		WHERE id = ?
	`, "sm_legacy").Scan(&stockScope).Error; err != nil {
		t.Fatalf("load migrated stock movement: %v", err)
	}
	if stockScope.StoreID.String != legacyDefaultStoreID || stockScope.OrgNodeID.String != legacyDefaultOrgID {
		t.Fatalf("expected stock movement legacy scope, got %+v", stockScope)
	}

	var ledgerDueAt time.Time
	if err := db.Raw(`SELECT due_at FROM settlement_ledgers WHERE id = ?`, "ledger_legacy").Scan(&ledgerDueAt).Error; err != nil {
		t.Fatalf("load migrated ledger: %v", err)
	}
	if !ledgerDueAt.Equal(occurredAt) {
		t.Fatalf("expected ledger due_at to match occurred_at, got %s want %s", ledgerDueAt, occurredAt)
	}

	scopeResolver := supportscopes.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	actor, err := scopeResolver.Resolve(ctx, "u_buyer", "")
	if err != nil {
		t.Fatalf("resolve buyer scope: %v", err)
	}
	if actor.Mode != authdomain.ScopeModeOrg || !contains(actor.WarehouseIDs, legacyDefaultWarehouseID) {
		t.Fatalf("expected buyer to include legacy warehouse scope, got %+v", actor)
	}
	docs, err := repo.NewPurchaseInboundRepository(db).List(ctx, actor, "", 10)
	if err != nil {
		t.Fatalf("list migrated purchase docs: %v", err)
	}
	if len(docs) != 1 || docs[0].ID != "pi_legacy" {
		t.Fatalf("expected buyer to see legacy doc, got %+v", docs)
	}
}

func createLegacyV04Schema(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, stmt := range []string{
		`CREATE TABLE users (id text primary key, status text, email text, nickname text, role text, password_hash text, created_at datetime)`,
		`CREATE TABLE warehouses (id text primary key, status text, name text, created_at datetime)`,
		`CREATE TABLE products (id text primary key, status text, name text, created_at datetime)`,
		`CREATE TABLE suppliers (id text primary key, status text, name text, created_at datetime)`,
		`CREATE TABLE customers (id text primary key, status text, name text, created_at datetime)`,
		`CREATE TABLE purchase_inbounds (id text primary key, no text, status text, supplier_id text, supplier_name text, warehouse_id text, warehouse_name text, occurred_at datetime, remark text, created_by text, created_at datetime, submitted_by text, submitted_at datetime, approved_by text, approved_at datetime, canceled_by text, canceled_at datetime, completed_at datetime)`,
		`CREATE TABLE purchase_inbound_lines (id text primary key, purchase_inbound_id text, product_id text, product_name text, qty integer, unit_price_cents integer, created_at datetime)`,
		`CREATE TABLE sales_outbounds (id text primary key, no text, status text, customer_id text, customer_name text, warehouse_id text, warehouse_name text, occurred_at datetime, remark text, created_by text, created_at datetime, submitted_by text, submitted_at datetime, approved_by text, approved_at datetime, canceled_by text, canceled_at datetime, completed_at datetime)`,
		`CREATE TABLE sales_outbound_lines (id text primary key, sales_outbound_id text, product_id text, product_name text, qty integer, unit_price_cents integer, created_at datetime)`,
		`CREATE TABLE stock_movements (id text primary key, movement_type text, warehouse_id text, product_id text, qty_delta integer, unit_cost_cents integer, doc_type text, doc_id text, doc_no text, occurred_at datetime, created_by text, created_at datetime)`,
		`CREATE TABLE settlement_ledgers (id text primary key, direction text, counterparty_type text, counterparty_id text, counterparty_name text, source_doc_type text, source_doc_id text, source_doc_no text, currency text, amount_due_cents integer, amount_settled_cents integer, amount_outstanding_cents integer, status text, occurred_at datetime, last_settled_at datetime, created_by text, created_at datetime, updated_at datetime)`,
	} {
		execLegacySQL(t, db, stmt)
	}
}

func seedLegacyV04Data(t *testing.T, db *gorm.DB, occurredAt time.Time) {
	t.Helper()
	execLegacySQL(t, db, `INSERT INTO users (id, status, email, nickname, role, password_hash, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, "u_buyer", "active", "buyer@legacy.local", "Legacy Buyer", "buyer", "hash", occurredAt)
	execLegacySQL(t, db, `INSERT INTO warehouses (id, status, name, created_at) VALUES (?, ?, ?, ?)`, legacyDefaultWarehouseID, "active", "默认仓库", occurredAt)
	execLegacySQL(t, db, `INSERT INTO suppliers (id, status, name, created_at) VALUES (?, ?, ?, ?)`, "supplier_legacy", "active", "旧供应商", occurredAt)
	execLegacySQL(t, db, `INSERT INTO customers (id, status, name, created_at) VALUES (?, ?, ?, ?)`, "customer_legacy", "active", "旧客户", occurredAt)
	execLegacySQL(t, db, `INSERT INTO products (id, status, name, created_at) VALUES (?, ?, ?, ?)`, "product_legacy", "active", "旧商品", occurredAt)
	execLegacySQL(t, db, `
		INSERT INTO purchase_inbounds (
			id, no, status, supplier_id, supplier_name, warehouse_id, warehouse_name, occurred_at,
			remark, created_by, created_at, submitted_by, submitted_at, approved_by, approved_at,
			canceled_by, canceled_at, completed_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, "pi_legacy", "PI-LEGACY", "COMPLETED", "supplier_legacy", "旧供应商", legacyDefaultWarehouseID, "默认仓库", occurredAt, "", "u_buyer", occurredAt, "u_buyer", occurredAt, "u_buyer", occurredAt, "", time.Time{}, occurredAt)
	execLegacySQL(t, db, `
		INSERT INTO purchase_inbound_lines (
			id, purchase_inbound_id, product_id, product_name, qty, unit_price_cents, created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, "pil_legacy", "pi_legacy", "product_legacy", "旧商品", 3, 200, occurredAt)
	execLegacySQL(t, db, `
		INSERT INTO stock_movements (
			id, movement_type, warehouse_id, product_id, qty_delta, unit_cost_cents,
			doc_type, doc_id, doc_no, occurred_at, created_by, created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, "sm_legacy", "INBOUND_PURCHASE", legacyDefaultWarehouseID, "product_legacy", 3, 200, "PurchaseInbound", "pi_legacy", "PI-LEGACY", occurredAt, "u_buyer", occurredAt)
	execLegacySQL(t, db, `
		INSERT INTO settlement_ledgers (
			id, direction, counterparty_type, counterparty_id, counterparty_name, source_doc_type,
			source_doc_id, source_doc_no, currency, amount_due_cents, amount_settled_cents,
			amount_outstanding_cents, status, occurred_at, last_settled_at, created_by, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, "ledger_legacy", "PAYABLE", "SUPPLIER", "supplier_legacy", "旧供应商", "PurchaseInbound", "pi_legacy", "PI-LEGACY", "CNY", 600, 0, 600, "OPEN", occurredAt, time.Time{}, "u_buyer", occurredAt, occurredAt)
}

func execLegacySQL(t *testing.T, db *gorm.DB, stmt string, args ...any) {
	t.Helper()
	if err := db.Exec(stmt, args...).Error; err != nil {
		t.Fatalf("exec legacy sql: %v\n%s", err, stmt)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

package inventory

import (
	"context"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
)

func TestMovementExportRowsFiltersScopesAndOrders(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	q := sqlite.NewGormQuerier(db)
	ctx := context.Background()
	base := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)

	insertInventoryProduct(t, ctx, q, "prod-1", "可乐")
	insertInventoryProduct(t, ctx, q, "prod-2", "雪碧")
	insertStockMovement(t, ctx, q, "move-1", "wh-1", "prod-1", 5, "DOC-1", base)
	insertStockMovement(t, ctx, q, "move-2", "wh-2", "prod-1", 7, "DOC-2", base.Add(time.Minute))
	insertStockMovement(t, ctx, q, "move-3", "wh-1", "prod-2", 11, "DOC-3", base.Add(2*time.Minute))
	insertStockMovement(t, ctx, q, "move-4", "wh-1", "prod-1", -2, "DOC-4", base.Add(3*time.Minute))

	service := NewService(q, nil, nil)
	items, err := service.MovementExportRows(ctx, &authdomain.ActorScope{
		Mode:         authdomain.ScopeModeOrg,
		WarehouseIDs: []string{"wh-1"},
	}, 10, "prod-1")
	if err != nil {
		t.Fatalf("movement export rows: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected two scoped product rows, got %d", len(items))
	}
	if items[0].DocNo != "DOC-4" || items[1].DocNo != "DOC-1" {
		t.Fatalf("expected newest scoped rows first, got %#v", items)
	}
	if items[0].ProductName != "可乐" || items[0].WarehouseID != "wh-1" {
		t.Fatalf("unexpected row projection: %#v", items[0])
	}

	empty, err := service.MovementExportRows(ctx, &authdomain.ActorScope{
		Mode: authdomain.ScopeModeOrg,
	}, 10, "")
	if err != nil {
		t.Fatalf("empty scope movement export rows: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected empty rows for empty scoped warehouses, got %#v", empty)
	}
}

func insertInventoryProduct(t *testing.T, ctx context.Context, q interface {
	Exec(context.Context, string, ...any) error
}, id, name string) {
	t.Helper()
	now := time.Now().UTC()
	if err := q.Exec(ctx, `
		INSERT INTO products (id, status, name, sku_code, unit_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, id, "active", name, id+"-sku", "件", now, now); err != nil {
		t.Fatalf("insert product %s: %v", id, err)
	}
}

func insertStockMovement(t *testing.T, ctx context.Context, q interface {
	Exec(context.Context, string, ...any) error
}, id, warehouseID, productID string, qty int64, docNo string, occurredAt time.Time) {
	t.Helper()
	if err := q.Exec(ctx, `
		INSERT INTO stock_movements (id, movement_type, warehouse_id, product_id, qty_delta, unit_cost_cents, doc_type, doc_id, doc_no, occurred_at, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, id, "inbound", warehouseID, productID, qty, 100, "TestDoc", id+"-doc", docNo, occurredAt, "actor-1", occurredAt); err != nil {
		t.Fatalf("insert stock movement %s: %v", id, err)
	}
}

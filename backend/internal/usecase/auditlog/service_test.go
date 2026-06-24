package auditlog

import (
	"context"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
)

func TestServiceListFiltersAndOrdersAuditLogs(t *testing.T) {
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
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	insertUser(t, ctx, q, "actor-1", "操作员甲", "actor-1@example.com")
	insertAuditLog(t, ctx, q, "log-1", "created", "Order", "doc-1", "DOC-1", "actor-1", base)
	insertAuditLog(t, ctx, q, "log-2", "updated", "Order", "doc-1", "DOC-1", "actor-2", base.Add(time.Minute))
	insertAuditLog(t, ctx, q, "log-3", "created", "User", "user-1", "user@example.com", "actor-1", base.Add(2*time.Minute))

	service := New(q)
	items, err := service.List(ctx, ListParams{DocType: "Order", DocID: "doc-1", Limit: 1})
	if err != nil {
		t.Fatalf("list audit logs: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one item, got %d", len(items))
	}
	if items[0].ID != "log-2" {
		t.Fatalf("expected newest matching log first, got %#v", items[0])
	}

	items, err = service.List(ctx, ListParams{ActorID: "actor-1", Limit: 10})
	if err != nil {
		t.Fatalf("list audit logs by actor: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected two actor logs, got %d", len(items))
	}
	if items[0].ID != "log-3" || items[1].ID != "log-1" {
		t.Fatalf("expected created_at desc order, got %#v", items)
	}
	if items[0].ActorName != "操作员甲" {
		t.Fatalf("expected actor name from users table, got %#v", items[0])
	}
}

func TestServiceListRespectsActorWarehouseScope(t *testing.T) {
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
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	insertSalesOutbound(t, ctx, q, "so-audit-a", "SO-AUDIT-A", "wh_a", base)
	insertSalesOutbound(t, ctx, q, "so-audit-b", "SO-AUDIT-B", "wh_b", base)
	insertAuditLog(t, ctx, q, "log-audit-a", "sales_outbound.approved", "SalesOutbound", "so-audit-a", "SO-AUDIT-A", "actor-a", base)
	insertAuditLog(t, ctx, q, "log-audit-b", "sales_outbound.approved", "SalesOutbound", "so-audit-b", "SO-AUDIT-B", "actor-b", base.Add(time.Minute))
	insertAuditLog(t, ctx, q, "log-user", "user.created", "User", "user-b", "user@example.com", "actor-b", base.Add(2*time.Minute))

	service := New(q)
	items, err := service.List(ctx, ListParams{
		Limit: 10,
		Actor: &authdomain.ActorScope{
			UserID:       "warehouse-manager-a",
			BaseRole:     "warehouse_clerk",
			Mode:         authdomain.ScopeModeOrg,
			WarehouseIDs: []string{"wh_a"},
		},
	})
	if err != nil {
		t.Fatalf("list scoped audit logs: %v", err)
	}
	if len(items) != 1 || items[0].ID != "log-audit-a" {
		t.Fatalf("expected only warehouse A audit log, got %#v", items)
	}
}

func insertUser(t *testing.T, ctx context.Context, q interface {
	Exec(context.Context, string, ...any) error
}, id, nickname, email string) {
	t.Helper()
	if err := q.Exec(ctx, `
		INSERT INTO users (id, status, email, nickname, role, auth_provider, password_hash, created_at)
		VALUES ($1, 'active', $2, $3, 'admin', 'local', '', $4)
	`, id, email, nickname, time.Now().UTC()); err != nil {
		t.Fatalf("insert user %s: %v", id, err)
	}
}

func insertAuditLog(t *testing.T, ctx context.Context, q interface {
	Exec(context.Context, string, ...any) error
}, id, action, docType, docID, docNo, actorID string, createdAt time.Time) {
	t.Helper()
	if err := q.Exec(ctx, `
		INSERT INTO audit_logs (id, action, doc_type, doc_id, doc_no, actor_id, detail_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, id, action, docType, docID, docNo, actorID, `{}`, createdAt); err != nil {
		t.Fatalf("insert audit log %s: %v", id, err)
	}
}

func insertSalesOutbound(t *testing.T, ctx context.Context, q interface {
	Exec(context.Context, string, ...any) error
}, id, no, warehouseID string, occurredAt time.Time) {
	t.Helper()
	if err := q.Exec(ctx, `
		INSERT INTO sales_outbounds (
			id, no, status, customer_name, warehouse_id, warehouse_name,
			amount_total_cents, occurred_at, created_by, created_at
		)
		VALUES ($1, $2, 'COMPLETED', $3, $4, $5, 1000, $6, 'tester', $7)
	`, id, no, "客户 "+no, warehouseID, warehouseID, occurredAt, occurredAt); err != nil {
		t.Fatalf("insert sales outbound %s: %v", id, err)
	}
}

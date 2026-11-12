package purchaseinbound

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	pgrepo "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresWarehouseBarrier struct {
	repositories.Querier
	arrived chan struct{}
	release <-chan struct{}
}

type postgresWarehouseRow struct {
	repositories.Row
	ctx     context.Context
	arrived chan struct{}
	release <-chan struct{}
}

func (q postgresWarehouseBarrier) QueryRow(ctx context.Context, query string, args ...any) repositories.Row {
	row := q.Querier.QueryRow(ctx, query, args...)
	if strings.Contains(query, "FROM warehouses") {
		return postgresWarehouseRow{row, ctx, q.arrived, q.release}
	}
	return row
}

func (r postgresWarehouseRow) Scan(dest ...any) error {
	err := r.Row.Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		select {
		case r.arrived <- struct{}{}:
		case <-r.ctx.Done():
			return r.ctx.Err()
		}
		select {
		case <-r.release:
		case <-r.ctx.Done():
			return r.ctx.Err()
		}
	}
	return err
}

func TestPostgresWarehouseConcurrentInitialization(t *testing.T) {
	for _, byID := range []bool{false, true} {
		t.Run(fmt.Sprint(byID), func(t *testing.T) {
			pool, ctx, _ := openPurchasePostgres(t)
			arrived, release := make(chan struct{}, 2), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer unblock()
			q := postgresWarehouseBarrier{pgrepo.NewPoolQuerier(pool), arrived, release}
			type result struct {
				warehouse *entities.Warehouse
				err       error
			}
			results := make(chan result, 2)
			for i := 0; i < 2; i++ {
				go func() {
					var warehouse *entities.Warehouse
					var err error
					if byID {
						warehouse, err = shared.EnsureWarehouseByID(ctx, q, "wh_concurrent", "concurrent warehouse")
					} else {
						warehouse, err = shared.EnsureDefaultWarehouse(ctx, q)
					}
					results <- result{warehouse, err}
				}()
			}
			for i := 0; i < 2; i++ {
				select {
				case <-arrived:
				case <-ctx.Done():
					t.Fatal("warehouse initialization barrier timed out")
				}
			}
			unblock()
			var original *entities.Warehouse
			for i := 0; i < 2; i++ {
				select {
				case result := <-results:
					if result.err != nil || result.warehouse == nil {
						t.Errorf("concurrent ensure warehouse: %v", result.err)
						continue
					}
					if original != nil && (result.warehouse.ID != original.ID || !result.warehouse.CreatedAt.Equal(original.CreatedAt)) {
						t.Error("ensure did not return the same persisted warehouse")
					}
					original = result.warehouse
				case <-ctx.Done():
					t.Fatal("warehouse initialization completion timed out")
				}
			}
			var count int
			if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM warehouses").Scan(&count); err != nil || count != 1 {
				t.Fatalf("warehouse row count=%d err=%v", count, err)
			}
		})
	}
}

func openPurchasePostgres(t *testing.T) (*pgxpool.Pool, context.Context, Contract) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_DSN is not set; real PostgreSQL claim NOT_RUN")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(cfg.ConnConfig.Database, "_test") {
		t.Fatal("purchase integration requires an isolated database ending in _test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "purchase_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "15000"
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.MaxConns = 32
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+identifier+" CASCADE"); err != nil {
			t.Error(err)
		}
		if err := admin.Close(cleanupCtx); err != nil {
			t.Error(err)
		}
	})
	migrations := filepath.Join("..", "..", "infrastructure", "gateways", "persistence", "postgres", "migrations")
	if err := postgres.ApplyMigrations(ctx, pool, migrations, postgres.MigrationUp); err != nil {
		t.Fatal(err)
	}
	return pool, ctx, New(pgrepo.NewPoolQuerier(pool), pgrepo.NewTxManager(pool), pgrepo.NewPurchaseInboundRepository(pool), pgrepo.NewStockMovementRepository(pool))
}

func postgresPurchaseFixture(t *testing.T) (*pgxpool.Pool, context.Context, Contract, *entities.PurchaseInbound) {
	t.Helper()
	pool, ctx, service := openPurchasePostgres(t)
	payload := CreateDraftParams{CreatedBy: "owner_a", SupplierName: "PG fixture supplier", Lines: []LineParam{{ProductName: "PG fixture SKU", Qty: 10, UnitPriceCents: 1000}}}
	opening, err := service.CreateDraft(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(ctx, opening.ID, "owner_a"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, opening.ID, "owner_a", "owner"); err != nil {
		t.Fatal(err)
	}
	payload.Lines[0].Qty = 5
	payload.IdempotencyKey = "pg-target-create"
	doc, err := service.CreateDraft(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}
	return pool, ctx, service, doc
}

func assertPostgresPurchase(t *testing.T, pool *pgxpool.Pool, ctx context.Context, doc *entities.PurchaseInbound, status string, stock, moves, payables, amount, actions, audits int64) {
	t.Helper()
	var actualStatus string
	var actualStock, actualMoves, actualPayables, actualAmount, actualActions, actualAudits int64
	err := pool.QueryRow(ctx, `SELECT status,
	 (SELECT COALESCE(SUM(qty_delta),0) FROM stock_movements WHERE warehouse_id=$2 AND product_id=$3),
	 (SELECT COUNT(*) FROM stock_movements WHERE doc_id=$1),
	 (SELECT COUNT(*) FROM settlement_ledgers WHERE source_doc_id=$1),
	 (SELECT COALESCE(SUM(amount_due_cents),0) FROM settlement_ledgers WHERE source_doc_id=$1 AND direction='PAYABLE' AND currency='CNY'),
	 (SELECT COUNT(*) FROM purchase_inbound_action_idempotencies WHERE document_id=$1),
	 (SELECT COUNT(*) FROM audit_logs WHERE doc_id=$1)
	 FROM purchase_inbounds WHERE id=$1`, doc.ID, doc.WarehouseID, doc.Lines[0].ProductID).Scan(&actualStatus, &actualStock, &actualMoves, &actualPayables, &actualAmount, &actualActions, &actualAudits)
	if err != nil {
		t.Fatal(err)
	}
	if actualStatus != status || actualStock != stock || actualMoves != moves || actualPayables != payables || actualAmount != amount || actualActions != actions || actualAudits != audits {
		t.Errorf("PG state: status=%s stock=%d moves=%d payables=%d amount=%d actions=%d audits=%d; want %s %d %d %d %d %d %d", actualStatus, actualStock, actualMoves, actualPayables, actualAmount, actualActions, actualAudits, status, stock, moves, payables, amount, actions, audits)
	}
}

func TestPostgresPurchaseConcurrentCreateAndApprove(t *testing.T) {
	pool, ctx, service := openPurchasePostgres(t)
	payload := CreateDraftParams{CreatedBy: "owner_a", SupplierName: "PG concurrent supplier", Lines: []LineParam{{ProductName: "PG concurrent SKU", Qty: 5, UnitPriceCents: 1000}}, IdempotencyKey: "concurrent-create"}
	const count = 20
	start := make(chan struct{})
	results := make(chan *entities.PurchaseInbound, count)
	errorsOut := make(chan error, count)
	for i := 0; i < count; i++ {
		go func() {
			<-start
			doc, err := service.CreateDraft(ctx, payload)
			results <- doc
			errorsOut <- err
		}()
	}
	close(start)
	var original *entities.PurchaseInbound
	for i := 0; i < count; i++ {
		doc, err := <-results, <-errorsOut
		if err != nil || doc == nil {
			t.Fatalf("concurrent create: %v", err)
		}
		if original != nil && doc.ID != original.ID {
			t.Fatal("same key created a second purchase")
		}
		original = doc
	}
	payload.Lines[0].Qty++
	if _, err := service.CreateDraft(ctx, payload); err == nil {
		t.Fatal("same key with another payload was accepted")
	}
	if _, err := service.Submit(shared.WithIdempotencyKey(ctx, "pg-submit"), original.ID, "owner_a"); err != nil {
		t.Fatal(err)
	}
	arrived, release := make(chan struct{}, count), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	barrier := purchaseReadBarrier{pgrepo.NewPurchaseInboundRepository(pool), arrived, release}
	stale := New(pgrepo.NewPoolQuerier(pool), pgrepo.NewTxManager(pool), barrier, pgrepo.NewStockMovementRepository(pool))
	for i := 0; i < count; i++ {
		go func() {
			_, err := stale.Approve(shared.WithIdempotencyKey(ctx, "pg-approve"), original.ID, "owner_a", "owner")
			errorsOut <- err
		}()
	}
	for i := 0; i < count; i++ {
		select {
		case <-arrived:
		case <-ctx.Done():
			t.Fatal("PG approval barrier timed out")
		}
	}
	unblock()
	for i := 0; i < count; i++ {
		select {
		case err := <-errorsOut:
			if err != nil {
				t.Errorf("same-key approval replay: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("PG approval completion timed out")
		}
	}
	assertPostgresPurchase(t, pool, ctx, original, shared.DocStatusCompleted, 5, 1, 1, 5000, 2, 3)
}

func TestPostgresPurchaseSQLFaultsRollbackAndRetry(t *testing.T) {
	for _, table := range []string{"stock_movements", "settlement_ledgers", "audit_logs"} {
		t.Run(table, func(t *testing.T) {
			pool, ctx, service, doc := postgresPurchaseFixture(t)
			if _, err := service.Submit(shared.WithIdempotencyKey(ctx, "pg-fault-submit"), doc.ID, "owner_a"); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(ctx, `CREATE FUNCTION purchase_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'purchase fault' USING ERRCODE='P0001'; END $$;
			 CREATE TRIGGER purchase_fault BEFORE INSERT ON `+pgx.Identifier{table}.Sanitize()+` FOR EACH ROW EXECUTE FUNCTION purchase_fault()`); err != nil {
				t.Fatal(err)
			}
			approveCtx := shared.WithIdempotencyKey(ctx, "pg-fault-approve")
			_, err := service.Approve(approveCtx, doc.ID, "owner_a", "owner")
			var injected *pgconn.PgError
			if !errors.As(err, &injected) || injected.Code != "P0001" {
				t.Fatalf("expected injected PG error: %v", err)
			}
			assertPostgresPurchase(t, pool, ctx, doc, shared.DocStatusPendingReview, 10, 0, 0, 0, 1, 2)
			if _, err := pool.Exec(ctx, "DROP TRIGGER purchase_fault ON "+pgx.Identifier{table}.Sanitize()); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				got, err := service.Approve(approveCtx, doc.ID, "owner_a", "owner")
				if err != nil || got.ID != doc.ID {
					t.Fatalf("recovery/replay: %v", err)
				}
			}
			assertPostgresPurchase(t, pool, ctx, doc, shared.DocStatusCompleted, 15, 1, 1, 5000, 2, 3)
		})
	}
}

func TestPostgresPurchaseIdempotencyMigrationRoundTrip(t *testing.T) {
	pool, ctx, _, doc := postgresPurchaseFixture(t)
	migrations := filepath.Join("..", "..", "infrastructure", "gateways", "persistence", "postgres", "migrations")
	for _, file := range []string{
		filepath.Join("down", "000010_drop_purchase_inbound_idempotency.down.sql"),
		filepath.Join("up", "000010_add_purchase_inbound_idempotency.up.sql"),
	} {
		sql, err := os.ReadFile(filepath.Join(migrations, file))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
		var amount, lines int64
		if err := pool.QueryRow(ctx, `SELECT amount_total_cents, (SELECT COUNT(*) FROM purchase_inbound_lines WHERE purchase_inbound_id=$1) FROM purchase_inbounds WHERE id=$1`, doc.ID).Scan(&amount, &lines); err != nil {
			t.Fatal(err)
		}
		if amount != 5000 || lines != 1 {
			t.Fatalf("migration lost legacy purchase data: amount=%d lines=%d", amount, lines)
		}
	}
	var legacyCompatible bool
	if err := pool.QueryRow(ctx, `SELECT idempotency_key IS NULL AND idempotency_fingerprint='' FROM purchase_inbounds WHERE id=$1`, doc.ID).Scan(&legacyCompatible); err != nil {
		t.Fatal(err)
	}
	if !legacyCompatible {
		t.Fatal("legacy purchase did not receive nullable key / empty fingerprint defaults")
	}
	var indexes int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM pg_indexes WHERE schemaname=current_schema() AND indexname IN ('uniq_purchase_inbound_idempotency','uniq_purchase_inbound_action_idempotency','idx_purchase_inbound_action_idempotencies_document')`).Scan(&indexes); err != nil {
		t.Fatal(err)
	}
	if indexes != 3 {
		t.Fatalf("migration indexes: got %d want 3", indexes)
	}
}

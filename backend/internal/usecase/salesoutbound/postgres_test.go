package salesoutbound

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	pgrepo "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openSalesPostgres(t *testing.T) (*pgxpool.Pool, context.Context, string) {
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
		t.Fatal("sales integration requires an isolated database ending in _test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "sales_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	identifier := pgx.Identifier{schema}.Sanitize()
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA IF EXISTS "+identifier+" CASCADE"); err != nil {
			t.Error(err)
		}
		if err := admin.Close(cleanupCtx); err != nil {
			t.Error(err)
		}
	})
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["application_name"] = schema
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "15000"
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.MaxConns = 24
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	migrations := filepath.Join("..", "..", "infrastructure", "gateways", "persistence", "postgres", "migrations")
	if err := postgres.ApplyMigrations(ctx, pool, migrations, postgres.MigrationUp); err != nil {
		t.Fatal(err)
	}
	return pool, ctx, schema
}

type salesPostingBarrier struct {
	repositories.StockMovement
	arrived chan<- struct{}
	release <-chan struct{}
}

func (r salesPostingBarrier) CreateManyWithQuerier(ctx context.Context, q repositories.Querier, items []entities.StockMovement) error {
	select {
	case r.arrived <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-r.release:
		return r.StockMovement.CreateManyWithQuerier(ctx, q, items)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestSalesPostgresCompetingDocumentsCannotOversell(t *testing.T) {
	pool, ctx, application := openSalesPostgres(t)
	q, tx, moves := pgrepo.NewPoolQuerier(pool), pgrepo.NewTxManager(pool), pgrepo.NewStockMovementRepository(pool)
	purchases := pi.New(q, tx, pgrepo.NewPurchaseInboundRepository(pool), moves)
	inbound, err := purchases.CreateDraft(ctx, pi.CreateDraftParams{
		CreatedBy: "owner", SupplierName: "isolated PG supplier",
		Lines: []pi.LineParam{{ProductName: "isolated PG product", Qty: 1, UnitPriceCents: 1000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Submit(ctx, inbound.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Approve(ctx, inbound.ID, "owner", "owner"); err != nil {
		t.Fatal(err)
	}
	docs := pgrepo.NewSalesOutboundRepository(pool)
	service := New(q, tx, docs, moves)
	var sales []*entities.SalesOutbound
	for range 2 {
		doc, err := service.CreateDraft(ctx, CreateDraftParams{CreatedBy: "owner", CustomerName: "isolated PG customer", Lines: []LineParam{{ProductName: "isolated PG product", Qty: 1, UnitPriceCents: 1500}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := service.Submit(ctx, doc.ID, "owner"); err != nil {
			t.Fatal(err)
		}
		sales = append(sales, doc)
	}
	arrived, release := make(chan struct{}, 1), make(chan struct{})
	defer close(release)
	held := New(q, tx, docs, salesPostingBarrier{moves, arrived, release})
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { _, err := held.Approve(ctx, sales[0].ID, "owner", "owner"); first <- err }()
	select {
	case <-arrived:
	case err := <-first:
		t.Fatalf("first sale failed before posting barrier: %v", err)
	case <-ctx.Done():
		t.Fatal("first sale did not reach posting barrier")
	}
	go func() { _, err := service.Approve(ctx, sales[1].ID, "owner", "owner"); second <- err }()
	// Wait for an actual second outcome or a database lock, never a timing assumption.
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	secondDone, successes, blocked := false, 0, false
	for !secondDone && !blocked {
		select {
		case err := <-second:
			secondDone = true
			if err == nil {
				successes++
			}
		case <-ticker.C:
			if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE application_name=$1 AND wait_event_type='Lock')`, application).Scan(&blocked); err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("competing sale produced neither a result nor an observable lock")
		}
	}
	release <- struct{}{}
	select {
	case err := <-first:
		if err == nil {
			successes++
		} else {
			t.Errorf("first sale failed after release: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("first sale did not complete")
	}
	if !secondDone {
		select {
		case err := <-second:
			if err == nil {
				successes++
			}
		case <-ctx.Done():
			t.Fatal("second sale did not complete after release")
		}
	}
	var stock, movements, receivables, audits int64
	if err := pool.QueryRow(ctx, `SELECT
		(SELECT COALESCE(SUM(qty_delta),0) FROM stock_movements WHERE warehouse_id=$1 AND product_id=$2),
		(SELECT COUNT(*) FROM stock_movements WHERE doc_type='SalesOutbound'),
		(SELECT COUNT(*) FROM settlement_ledgers WHERE source_doc_type='SalesOutbound'),
		(SELECT COUNT(*) FROM audit_logs WHERE action='sales_outbound.approved')`, sales[0].WarehouseID, sales[0].Lines[0].ProductID).Scan(&stock, &movements, &receivables, &audits); err != nil {
		t.Fatal(err)
	}
	if successes != 1 || stock != 0 || movements != 1 || receivables != 1 || audits != 1 {
		t.Errorf("competing sales violated stock/posting invariant: success=%d stock=%d movements=%d receivables=%d audits=%d", successes, stock, movements, receivables, audits)
	}
}

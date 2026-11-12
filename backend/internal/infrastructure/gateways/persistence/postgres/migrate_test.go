package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fakeMigrationRow struct {
	values []any
	err    error
}

func (r *fakeMigrationRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errors.New("scan mismatch")
	}
	for i := range dest {
		switch target := dest[i].(type) {
		case *bool:
			*target = r.values[i].(bool)
		default:
			return errors.New("unsupported scan target")
		}
	}
	return nil
}

type fakeMigrationTx struct {
	db         *fakeMigrationDB
	execs      []fakeMigrationExec
	execErrs   []error
	commitErr  error
	rolledBack bool
}

type fakeMigrationExec struct {
	query string
	args  []any
}

func (tx *fakeMigrationTx) Begin(context.Context) (pgx.Tx, error) { return tx, nil }
func (tx *fakeMigrationTx) Commit(context.Context) error          { return tx.commitErr }
func (tx *fakeMigrationTx) Rollback(context.Context) error        { tx.rolledBack = true; return nil }
func (tx *fakeMigrationTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (tx *fakeMigrationTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults { return nil }
func (tx *fakeMigrationTx) LargeObjects() pgx.LargeObjects                         { return pgx.LargeObjects{} }
func (tx *fakeMigrationTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, nil
}
func (tx *fakeMigrationTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	tx.execs = append(tx.execs, fakeMigrationExec{query: query, args: args})
	if len(tx.execErrs) > 0 {
		err := tx.execErrs[0]
		tx.execErrs = tx.execErrs[1:]
		if err != nil {
			return pgconn.NewCommandTag(""), err
		}
	}
	if tx.db != nil {
		tx.db.applySchemaMigrationExec(query, args...)
	}
	return pgconn.NewCommandTag("OK"), nil
}
func (tx *fakeMigrationTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}
func (tx *fakeMigrationTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return &fakeMigrationRow{err: errors.New("unexpected query row")}
}
func (tx *fakeMigrationTx) Conn() *pgx.Conn { return nil }

type fakeMigrationDB struct {
	applied map[string]bool
	txs     []*fakeMigrationTx
	usedTxs []*fakeMigrationTx
}

func (db *fakeMigrationDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("OK"), nil
}

func (db *fakeMigrationDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if len(args) == 0 {
		return &fakeMigrationRow{values: []any{len(db.applied) > 0}}
	}
	exists := false
	if key, ok := args[0].(string); ok {
		exists = db.applied[key]
	}
	if len(args) > 1 && !exists {
		if version, ok := args[1].(string); ok {
			for key := range db.applied {
				if migrationVersion(key) == version {
					exists = true
					break
				}
			}
		}
	}
	if !strings.Contains(query, "schema_migrations") {
		return &fakeMigrationRow{err: errors.New("unexpected query")}
	}
	return &fakeMigrationRow{values: []any{exists}}
}

func (db *fakeMigrationDB) Begin(context.Context) (pgx.Tx, error) {
	var tx *fakeMigrationTx
	if len(db.txs) > 0 {
		tx = db.txs[0]
		db.txs = db.txs[1:]
	} else {
		tx = &fakeMigrationTx{}
	}
	tx.db = db
	db.usedTxs = append(db.usedTxs, tx)
	return tx, nil
}

func (db *fakeMigrationDB) applySchemaMigrationExec(query string, args ...any) {
	normalized := strings.ToUpper(strings.TrimSpace(query))
	switch {
	case strings.HasPrefix(normalized, "INSERT INTO SCHEMA_MIGRATIONS") && len(args) > 0:
		key, _ := args[0].(string)
		if key != "" {
			db.applied[key] = true
		}
	case strings.HasPrefix(normalized, "DELETE FROM SCHEMA_MIGRATIONS") && len(args) > 0:
		key, _ := args[0].(string)
		delete(db.applied, key)
		if len(args) <= 1 {
			return
		}
		version, _ := args[1].(string)
		for appliedKey := range db.applied {
			if migrationVersion(appliedKey) == version {
				delete(db.applied, appliedKey)
			}
		}
	}
}

func TestMigrationKeyAndVersion(t *testing.T) {
	tests := map[string]string{
		"000001_create_core_tables.up.sql": "000001_create_core_tables",
		"000001_drop_all.down.sql":         "000001_drop_all",
		"000001_create_core_tables.sql":    "000001_create_core_tables",
		"000001_create_core_tables":        "000001_create_core_tables",
	}
	for input, want := range tests {
		if got := migrationKey(input); got != want {
			t.Fatalf("migrationKey(%q) = %q, want %q", input, got, want)
		}
	}

	versionTests := map[string]string{
		"000001_create_core_tables.up.sql": "000001",
		"000001_drop_all.down.sql":         "000001",
		"manual_cleanup.down.sql":          "",
		"abc001_cleanup.down.sql":          "",
	}
	for input, want := range versionTests {
		if got := migrationVersion(input); got != want {
			t.Fatalf("migrationVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDuplicateObjectErrorDetection(t *testing.T) {
	for _, code := range []string{"42P07", "42710", "42P16"} {
		if !hasDuplicateObjectError(&pgconn.PgError{Code: code}) {
			t.Fatalf("expected postgres code %s to be treated as duplicate object", code)
		}
	}
	if hasDuplicateObjectError(&pgconn.PgError{Code: "23505"}) {
		t.Fatal("unique violation should not be treated as duplicate schema object")
	}
	if hasDuplicateObjectError(errors.New("duplicate table")) {
		t.Fatal("plain errors should not be treated as duplicate schema objects")
	}
}

func TestSplitMigrationStatements(t *testing.T) {
	got := splitMigrationStatements(`
		CREATE TABLE sample_items (id INT);

		CREATE INDEX idx_sample_items_id ON sample_items (id);
	`)
	want := []string{
		"CREATE TABLE sample_items (id INT)",
		"CREATE INDEX idx_sample_items_id ON sample_items (id)",
	}
	if len(got) != len(want) {
		t.Fatalf("splitMigrationStatements length=%d, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("statement %d=%q, want %q", i, got[i], want[i])
		}
	}
}

func TestApplyMigrationsWithDBReconcilesDuplicateSchemaObjects(t *testing.T) {
	dir := t.TempDir()
	mustWriteMigrationFile(t, dir, "up", "000001_create_sample.up.sql", `
		CREATE TABLE sample_items (id INT);
		CREATE INDEX idx_sample_items_id ON sample_items (id);
	`)

	firstTx := &fakeMigrationTx{execErrs: []error{&pgconn.PgError{Code: "42P07"}}}
	secondTx := &fakeMigrationTx{execErrs: []error{&pgconn.PgError{Code: "42P07"}, nil, nil}}
	db := &fakeMigrationDB{
		applied: map[string]bool{},
		txs:     []*fakeMigrationTx{firstTx, secondTx},
	}

	if err := applyMigrationsWithDB(context.Background(), db, dir, MigrationUp); err != nil {
		t.Fatalf("apply migration with duplicate objects: %v", err)
	}
	if !firstTx.rolledBack {
		t.Fatal("expected duplicate batch transaction to roll back before statement reconciliation")
	}
	if !db.applied["000001_create_sample"] {
		t.Fatalf("expected reconciled migration to be marked applied, got %+v", db.applied)
	}
	if len(secondTx.execs) != 3 {
		t.Fatalf("expected two statements plus migration mark, got %d execs", len(secondTx.execs))
	}
}

func TestApplyMigrationsWithDBRollsBackDownFilesByMigrationNumber(t *testing.T) {
	dir := t.TempDir()
	mustWriteMigrationFile(t, dir, "down", "000001_drop_all.down.sql", "   \n")
	mustWriteMigrationFile(t, dir, "down", "000002_drop_business_documents.down.sql", "   \n")

	db := &fakeMigrationDB{applied: map[string]bool{
		"000001_create_core_tables":        true,
		"000002_create_business_documents": true,
	}}
	if err := applyMigrationsWithDB(context.Background(), db, dir, MigrationDown); err != nil {
		t.Fatalf("apply down migrations: %v", err)
	}
	if len(db.usedTxs) != 2 {
		t.Fatalf("expected two rollback files to run, got %d", len(db.usedTxs))
	}
	if len(db.applied) != 0 {
		t.Fatalf("expected migration records removed by version, got %+v", db.applied)
	}
}

func TestApplyMigrationsWithDBSkipsUnappliedDownFileVersions(t *testing.T) {
	dir := t.TempDir()
	mustWriteMigrationFile(t, dir, "down", "000001_drop_all.down.sql", "   \n")
	mustWriteMigrationFile(t, dir, "down", "000002_drop_business_documents.down.sql", "   \n")

	db := &fakeMigrationDB{applied: map[string]bool{
		"000001_create_core_tables": true,
	}}
	if err := applyMigrationsWithDB(context.Background(), db, dir, MigrationDown); err != nil {
		t.Fatalf("apply down migrations: %v", err)
	}
	if len(db.usedTxs) != 1 {
		t.Fatalf("expected only applied rollback file to run, got %d", len(db.usedTxs))
	}
	if len(db.applied) != 0 {
		t.Fatalf("expected remaining migration record removed, got %+v", db.applied)
	}
}

func TestApplyProjectMigrationsUpAndDown(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("POSTGRES_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	schema := fmt.Sprintf("cloudpsi_migration_test_%d", time.Now().UnixNano())
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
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
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			_, _ = conn.Exec(ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schema))
			_ = conn.Close(ctx)
		}
	})

	migrationsDir := findProjectMigrationsDirForTest(t)
	if err := ApplyMigrations(ctx, pool, migrationsDir, MigrationUp); err != nil {
		t.Fatalf("apply project up migrations: %v", err)
	}
	assertMigrationTableExists(t, pool, "assets", true)
	assertMigrationColumnExists(t, pool, "assets", "photo_attachments", true)
	assertProjectMigrationRecordCount(t, pool, 10)

	if err := ApplyMigrations(ctx, pool, migrationsDir, MigrationDown); err != nil {
		t.Fatalf("apply project down migrations: %v", err)
	}
	assertMigrationTableExists(t, pool, "assets", false)
	assertMigrationTableExists(t, pool, "user_identity_bindings", false)
	assertProjectMigrationRecordCount(t, pool, 0)
}

func mustWriteMigrationFile(t *testing.T, dir, subDir, name, contents string) {
	t.Helper()

	targetDir := filepath.Join(dir, subDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", targetDir, err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, name), []byte(contents), 0o644); err != nil {
		t.Fatalf("write migration %s: %v", name, err)
	}
}

func findProjectMigrationsDirForTest(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	for {
		candidate := filepath.Join(dir, "internal", "infrastructure", "gateways", "persistence", "postgres", "migrations")
		if fi, err := os.Stat(filepath.Join(candidate, "up", "000001_create_core_tables.up.sql")); err == nil && !fi.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("failed to find postgres migrations directory from %s", dir)
		}
		dir = parent
	}
}

func assertMigrationTableExists(t *testing.T, pool *pgxpool.Pool, tableName string, want bool) {
	t.Helper()

	var exists bool
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = $1
		)
	`, tableName).Scan(&exists); err != nil {
		t.Fatalf("check table %s: %v", tableName, err)
	}
	if exists != want {
		t.Fatalf("table %s exists=%t, want %t", tableName, exists, want)
	}
}

func assertMigrationColumnExists(t *testing.T, pool *pgxpool.Pool, tableName, columnName string, want bool) {
	t.Helper()

	var exists bool
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2
		)
	`, tableName, columnName).Scan(&exists); err != nil {
		t.Fatalf("check column %s.%s: %v", tableName, columnName, err)
	}
	if exists != want {
		t.Fatalf("column %s.%s exists=%t, want %t", tableName, columnName, exists, want)
	}
}

func assertProjectMigrationRecordCount(t *testing.T, pool *pgxpool.Pool, want int) {
	t.Helper()

	var count int
	if err := pool.QueryRow(context.Background(), "SELECT COUNT(1) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if count != want {
		t.Fatalf("schema_migrations count=%d, want %d", count, want)
	}
}

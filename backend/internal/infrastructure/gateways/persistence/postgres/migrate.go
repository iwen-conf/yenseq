package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MigrationDirection string

const (
	MigrationUp   MigrationDirection = "up"
	MigrationDown MigrationDirection = "down"

	DefaultMigrationsDir = "internal/infrastructure/gateways/persistence/postgres/migrations"
)

type migrationDB interface {
	Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

func ApplyMigrations(ctx context.Context, pool *pgxpool.Pool, dir string, direction MigrationDirection) error {
	return applyMigrationsWithDB(ctx, pool, dir, direction)
}

func applyMigrationsWithDB(ctx context.Context, db migrationDB, dir string, direction MigrationDirection) error {
	if err := ensureSchemaMigrationsTable(ctx, db); err != nil {
		return err
	}

	files, err := collectMigrationFiles(dir, direction)
	if err != nil {
		return err
	}

	if direction == MigrationDown && len(files) == 1 {
		applied, err := hasAppliedMigrations(ctx, db)
		if err != nil {
			return fmt.Errorf("check applied migrations: %w", err)
		}
		if !applied {
			return nil
		}
		return applyMigrationFile(ctx, db, files[0], direction, true)
	}

	for _, file := range files {
		key := migrationKey(filepath.Base(file))
		applied, err := isMigrationAppliedForDirection(ctx, db, key, direction)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", key, err)
		}

		shouldApply := direction == MigrationUp && !applied
		shouldRollback := direction == MigrationDown && applied
		if !shouldApply && !shouldRollback {
			continue
		}

		if err := applyMigrationFile(ctx, db, file, direction, false); err != nil {
			return err
		}
	}

	return nil
}

func applyMigrationFile(ctx context.Context, db migrationDB, file string, direction MigrationDirection, clearAll bool) error {
	key := migrationKey(filepath.Base(file))

	sqlBytes, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", file, err)
	}
	sqlText := strings.TrimSpace(string(sqlBytes))
	if sqlText == "" {
		if clearAll {
			return clearMigrations(ctx, db)
		}
		return markMigration(ctx, db, key, direction)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", key, err)
	}

	if _, err := tx.Exec(ctx, sqlText); err != nil {
		if direction == MigrationUp && hasDuplicateObjectError(err) {
			_ = tx.Rollback(ctx)
			if err := applyMigrationStatementsIndividually(ctx, db, sqlText, key, direction); err != nil {
				return err
			}
			return nil
		}
		_ = tx.Rollback(ctx)
		return fmt.Errorf("apply migration %s: %w", key, err)
	}
	if clearAll {
		if err := clearMigrationsTx(ctx, tx); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("clear migrations %s: %w", key, err)
		}
	} else if err := markMigrationTx(ctx, tx, key, direction); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("mark migration %s: %w", key, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", key, err)
	}
	return nil
}

func applyMigrationStatementsIndividually(ctx context.Context, db migrationDB, sqlText, key string, direction MigrationDirection) error {
	statements := splitMigrationStatements(sqlText)
	if len(statements) == 0 {
		if err := markMigration(ctx, db, key, direction); err != nil {
			return fmt.Errorf("mark migration %s: %w", key, err)
		}
		return nil
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", key, err)
	}

	for _, stmt := range statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			if hasDuplicateObjectError(err) {
				continue
			}
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", key, err)
		}
	}

	if err := markMigrationTx(ctx, tx, key, direction); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("mark migration %s: %w", key, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", key, err)
	}
	return nil
}

func hasDuplicateObjectError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case "42P07", // duplicate_table
		"42710", // duplicate_object
		"42P16": // invalid_table_definition, e.g. multiple primary keys
		return true
	default:
		return false
	}
}

func splitMigrationStatements(sqlText string) []string {
	parts := strings.Split(sqlText, ";")
	statements := make([]string, 0, len(parts))
	for _, part := range parts {
		stmt := strings.TrimSpace(part)
		if stmt == "" {
			continue
		}
		statements = append(statements, stmt)
	}
	return statements
}

func ensureSchemaMigrationsTable(ctx context.Context, db migrationDB) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}
	return nil
}

func isMigrationApplied(ctx context.Context, db migrationDB, filename string) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = $1)", filename).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func isMigrationAppliedForDirection(ctx context.Context, db migrationDB, filename string, direction MigrationDirection) (bool, error) {
	if direction != MigrationDown {
		return isMigrationApplied(ctx, db, filename)
	}
	version := migrationVersion(filename)
	if version == "" {
		return isMigrationApplied(ctx, db, filename)
	}
	var exists bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM schema_migrations
			WHERE filename = $1 OR split_part(filename, '_', 1) = $2
		)
	`, filename, version).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func hasAppliedMigrations(ctx context.Context, db migrationDB) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations)").Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func clearMigrations(ctx context.Context, db migrationDB) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	if err := clearMigrationsTx(ctx, tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func clearMigrationsTx(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "DELETE FROM schema_migrations")
	return err
}

func markMigration(ctx context.Context, db migrationDB, filename string, direction MigrationDirection) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	if err := markMigrationTx(ctx, tx, filename, direction); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func markMigrationTx(ctx context.Context, tx pgx.Tx, filename string, direction MigrationDirection) error {
	switch direction {
	case MigrationUp:
		_, err := tx.Exec(ctx, "INSERT INTO schema_migrations(filename) VALUES ($1) ON CONFLICT (filename) DO NOTHING", filename)
		return err
	case MigrationDown:
		version := migrationVersion(filename)
		if version == "" {
			_, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE filename = $1", filename)
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE filename = $1 OR split_part(filename, '_', 1) = $2", filename, version)
		return err
	default:
		return fmt.Errorf("invalid migration direction: %s", direction)
	}
}

func migrationKey(filename string) string {
	switch {
	case strings.HasSuffix(filename, ".up.sql"):
		return strings.TrimSuffix(filename, ".up.sql")
	case strings.HasSuffix(filename, ".down.sql"):
		return strings.TrimSuffix(filename, ".down.sql")
	case strings.HasSuffix(filename, ".sql"):
		return strings.TrimSuffix(filename, ".sql")
	default:
		return filename
	}
}

func migrationVersion(filename string) string {
	filename = migrationKey(filename)
	idx := strings.Index(filename, "_")
	if idx <= 0 {
		return ""
	}
	version := filename[:idx]
	for _, r := range version {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return version
}

func collectMigrationFiles(dir string, direction MigrationDirection) ([]string, error) {
	var subDir string
	switch direction {
	case MigrationUp:
		subDir = "up"
	case MigrationDown:
		subDir = "down"
	default:
		return nil, fmt.Errorf("invalid migration direction: %s", direction)
	}

	targetDir := filepath.Join(dir, subDir)
	matches, err := filepath.Glob(filepath.Join(targetDir, "*.sql"))
	if err != nil {
		return nil, fmt.Errorf("list migration files: %w", err)
	}
	sort.Strings(matches)
	if direction == MigrationDown {
		for i, j := 0, len(matches)-1; i < j; i, j = i+1, j-1 {
			matches[i], matches[j] = matches[j], matches[i]
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no migration files found in %s", targetDir)
	}
	return matches, nil
}

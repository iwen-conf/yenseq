package sqlite_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	backupsqlite "cloudpsi-backend/internal/infrastructure/gateways/backup/sqlite"
	persistencesqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

func openBackupTestDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "cloudpsi-backup-engine.db")
	db, err := persistencesqlite.OpenDB(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := persistencesqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db, dbPath
}

func TestEngineInfoReportsSQLiteDatabase(t *testing.T) {
	t.Parallel()

	db, dbPath := openBackupTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("open sql db: %v", err)
	}
	engine, err := backupsqlite.NewEngine(sqlDB, dbPath)
	if err != nil {
		t.Fatalf("new backup engine: %v", err)
	}

	info, err := engine.Info(context.Background())
	if err != nil {
		t.Fatalf("load db info: %v", err)
	}
	if info.DriverName != "sqlite" {
		t.Fatalf("expected sqlite driver, got %q", info.DriverName)
	}
	if info.DisplayPath != filepath.Base(dbPath) {
		t.Fatalf("expected display path %q, got %+v", filepath.Base(dbPath), info)
	}
	if info.SizeBytes <= 0 {
		t.Fatalf("expected positive db size, got %+v", info)
	}
}

func TestEngineSnapshotProducesReadableSQLiteDatabase(t *testing.T) {
	t.Parallel()

	db, dbPath := openBackupTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("open sql db: %v", err)
	}
	engine, err := backupsqlite.NewEngine(sqlDB, dbPath)
	if err != nil {
		t.Fatalf("new backup engine: %v", err)
	}

	snapshotPath := filepath.Join(t.TempDir(), "snapshot.sqlite3")
	if err := engine.Snapshot(context.Background(), snapshotPath); err != nil {
		t.Fatalf("snapshot db: %v", err)
	}
	if err := validateSnapshot(snapshotPath); err != nil {
		t.Fatalf("validate snapshot: %v", err)
	}
}

func validateSnapshot(path string) error {
	db, err := persistencesqlite.OpenDB(path)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	var name string
	if err := db.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", "users").Scan(&name).Error; err != nil {
		return err
	}
	if name != "users" {
		return fmt.Errorf("unexpected table name %q", name)
	}
	return nil
}

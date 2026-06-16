package sqlite

import (
	"path/filepath"
	"testing"
)

func TestOpenDBCreatesParentDirectory(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "nested", "cloudpsi.db")
	db, err := OpenDB(dbPath)
	if err != nil {
		t.Fatalf("open db in nested dir: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
}


package sqlite

import (
	"path/filepath"
	"strings"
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

func TestSQLiteDSNWithPragmas(t *testing.T) {
	t.Parallel()

	got := sqliteDSNWithPragmas("/tmp/cloudpsi.db")
	for _, want := range []string{
		"/tmp/cloudpsi.db?",
		"_pragma=busy_timeout(5000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=synchronous(OFF)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in %q", want, got)
		}
	}

	withQuery := sqliteDSNWithPragmas("file:/tmp/cloudpsi.db?cache=shared")
	if !strings.Contains(withQuery, "cache=shared&_pragma=busy_timeout(5000)") {
		t.Fatalf("expected pragmas appended with &, got %q", withQuery)
	}

	for _, memoryDSN := range []string{":memory:", "file:test?mode=memory&cache=shared"} {
		if got := sqliteDSNWithPragmas(memoryDSN); got != memoryDSN {
			t.Fatalf("expected memory dsn %q to stay unchanged, got %q", memoryDSN, got)
		}
	}
}

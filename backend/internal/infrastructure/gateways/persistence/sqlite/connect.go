package sqlite

import (
	"os"
	"path/filepath"
	"strings"

	glebarez "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func OpenDB(dsn string) (*gorm.DB, error) {
	if err := ensureSQLiteParentDir(dsn); err != nil {
		return nil, err
	}
	return gorm.Open(glebarez.Open(dsn), &gorm.Config{})
}

func ensureSQLiteParentDir(dsn string) error {
	path := strings.TrimSpace(dsn)
	if path == "" || path == ":memory:" || strings.Contains(path, "mode=memory") {
		return nil
	}
	if strings.HasPrefix(path, "file:") {
		path = strings.TrimPrefix(path, "file:")
		if idx := strings.Index(path, "?"); idx >= 0 {
			path = path[:idx]
		}
	}
	if path == "" || path == ":memory:" || strings.HasPrefix(path, ":") {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

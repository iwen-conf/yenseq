package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"cloudpsi-backend/internal/infrastructure/gateways/backup"
)

type Engine struct {
	db  *sql.DB
	dsn string
}

var _ backup.Engine = (*Engine)(nil)

func NewEngine(db *sql.DB, dsn string) (*Engine, error) {
	if db == nil {
		return nil, errors.New("missing database")
	}
	return &Engine{db: db, dsn: strings.TrimSpace(dsn)}, nil
}

func (e *Engine) Info(ctx context.Context) (*backup.DatabaseInfo, error) {
	var info backup.DatabaseInfo
	err := e.withConn(ctx, func(conn *sql.Conn) error {
		path, err := mainDatabasePath(ctx, conn)
		if err != nil {
			return err
		}
		info.Path = path
		info.DisplayPath = displayPath(path, e.dsn)
		info.DriverName = "sqlite"
		if path != "" {
			stat, err := os.Stat(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err == nil {
				info.SizeBytes = stat.Size()
			}
		}
		if info.SizeBytes == 0 {
			sizeBytes, err := estimatedSize(ctx, conn)
			if err != nil {
				return err
			}
			info.SizeBytes = sizeBytes
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (e *Engine) Snapshot(ctx context.Context, targetPath string) error {
	if strings.TrimSpace(targetPath) == "" {
		return errors.New("missing target path")
	}
	return e.withConn(ctx, func(conn *sql.Conn) error {
		escapedPath := strings.ReplaceAll(targetPath, `'`, `''`)
		_, err := conn.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escapedPath))
		return err
	})
}

func (e *Engine) withConn(ctx context.Context, fn func(*sql.Conn) error) error {
	conn, err := e.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	return fn(conn)
}

func mainDatabasePath(ctx context.Context, conn *sql.Conn) (string, error) {
	rows, err := conn.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var seq int
		var name string
		var file string
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return "", err
		}
		if name == "main" {
			return strings.TrimSpace(file), nil
		}
	}
	return "", rows.Err()
}

func estimatedSize(ctx context.Context, conn *sql.Conn) (int64, error) {
	var pageCount int64
	if err := conn.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pageCount); err != nil {
		return 0, err
	}
	var pageSize int64
	if err := conn.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize); err != nil {
		return 0, err
	}
	return pageCount * pageSize, nil
}

func displayPath(path string, dsn string) string {
	if trimmed := strings.TrimSpace(path); trimmed != "" {
		return filepath.Base(trimmed)
	}

	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return "sqlite.db"
	}
	if dsn == ":memory:" {
		return ":memory:"
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		return filepath.Base(dsn)
	}
	if strings.EqualFold(parsed.Scheme, "file") {
		if strings.EqualFold(parsed.Query().Get("mode"), "memory") || parsed.Opaque == ":memory:" {
			return ":memory:"
		}
		if parsed.Path != "" {
			return filepath.Base(parsed.Path)
		}
		if parsed.Opaque != "" {
			return filepath.Base(parsed.Opaque)
		}
	}
	return filepath.Base(dsn)
}

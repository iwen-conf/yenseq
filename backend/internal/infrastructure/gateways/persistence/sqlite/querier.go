package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"cloudpsi-backend/internal/domain/repositories"
)

var placeholderPattern = regexp.MustCompile(`\$(\d+)`)

type sqlQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type querier struct {
	exec sqlQuerier
}

func NewDBQuerier(db *sql.DB) repositories.Querier {
	if db == nil {
		return nil
	}
	return &querier{exec: db}
}

func NewTxQuerier(tx *sql.Tx) repositories.Querier {
	if tx == nil {
		return nil
	}
	return &querier{exec: tx}
}

func (q *querier) Dialect() repositories.Dialect {
	return repositories.DialectSQLite
}

func (q *querier) Exec(ctx context.Context, query string, args ...any) error {
	if q == nil || q.exec == nil {
		return nil
	}
	_, err := q.exec.ExecContext(ctx, rebind(query), args...)
	return normalizeSQLiteError(err)
}

func (q *querier) Query(ctx context.Context, query string, args ...any) (repositories.Rows, error) {
	if q == nil || q.exec == nil {
		return nil, nil
	}
	rows, err := q.exec.QueryContext(ctx, rebind(query), args...)
	if err != nil {
		return nil, err
	}
	return &sqlRows{rows: rows}, nil
}

func (q *querier) QueryRow(ctx context.Context, query string, args ...any) repositories.Row {
	if q == nil || q.exec == nil {
		return nil
	}
	return q.exec.QueryRowContext(ctx, rebind(query), args...)
}

type sqlRows struct {
	rows *sql.Rows
}

func (r *sqlRows) Columns() ([]string, error) {
	if r == nil || r.rows == nil {
		return nil, nil
	}
	return r.rows.Columns()
}

func (r *sqlRows) Next() bool {
	return r != nil && r.rows != nil && r.rows.Next()
}

func (r *sqlRows) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *sqlRows) Err() error {
	if r == nil || r.rows == nil {
		return nil
	}
	return r.rows.Err()
}

func (r *sqlRows) Close() {
	if r == nil || r.rows == nil {
		return
	}
	_ = r.rows.Close()
}

func rebind(query string) string {
	return placeholderPattern.ReplaceAllString(query, `?$1`)
}

func normalizeSQLiteError(err error) error {
	if err == nil {
		return nil
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique constraint failed") {
		return fmt.Errorf("%w: %v", repositories.ErrUniqueConstraint, err)
	}
	return err
}

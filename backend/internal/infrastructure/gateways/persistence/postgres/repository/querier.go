package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxQuerier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type querier struct {
	exec pgxQuerier
}

func NewPoolQuerier(pool *pgxpool.Pool) repositories.Querier {
	if pool == nil {
		return nil
	}
	return &querier{exec: pool}
}

func NewTxQuerier(tx pgx.Tx) repositories.Querier {
	if tx == nil {
		return nil
	}
	return &querier{exec: tx}
}

func (q *querier) Dialect() repositories.Dialect {
	return repositories.DialectPostgres
}

func (q *querier) Exec(ctx context.Context, query string, args ...any) error {
	if q == nil || q.exec == nil {
		return nil
	}
	_, err := q.exec.Exec(ctx, query, args...)
	return normalizePgError(err)
}

func (q *querier) Query(ctx context.Context, query string, args ...any) (repositories.Rows, error) {
	if q == nil || q.exec == nil {
		return nil, nil
	}
	rows, err := q.exec.Query(ctx, query, args...)
	if err != nil {
		return nil, normalizePgError(err)
	}
	return &pgxRows{rows: rows}, nil
}

func (q *querier) QueryRow(ctx context.Context, query string, args ...any) repositories.Row {
	if q == nil || q.exec == nil {
		return nil
	}
	return pgxRow{row: q.exec.QueryRow(ctx, query, args...)}
}

type pgxRow struct {
	row pgx.Row
}

func (r pgxRow) Scan(dest ...any) error {
	if r.row == nil {
		return sql.ErrNoRows
	}
	return normalizePgError(r.row.Scan(dest...))
}

type pgxRows struct {
	rows pgx.Rows
}

func (r *pgxRows) Columns() ([]string, error) {
	if r == nil || r.rows == nil {
		return nil, nil
	}
	fields := r.rows.FieldDescriptions()
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		columns = append(columns, string(field.Name))
	}
	return columns, nil
}

func (r *pgxRows) Next() bool {
	return r != nil && r.rows != nil && r.rows.Next()
}

func (r *pgxRows) Scan(dest ...any) error {
	return normalizePgError(r.rows.Scan(dest...))
}

func (r *pgxRows) Err() error {
	if r == nil || r.rows == nil {
		return nil
	}
	return normalizePgError(r.rows.Err())
}

func (r *pgxRows) Close() {
	if r == nil || r.rows == nil {
		return
	}
	r.rows.Close()
}

func normalizePgError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return sql.ErrNoRows
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: %v", repositories.ErrUniqueConstraint, err)
	}
	return err
}

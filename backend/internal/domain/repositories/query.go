package repositories

import (
	"context"
	"errors"
)

var ErrUniqueConstraint = errors.New("unique constraint violated")

type Dialect string

const (
	DialectSQLite   Dialect = "sqlite"
	DialectPostgres Dialect = "postgres"
)

type Row interface {
	Scan(dest ...any) error
}

type Rows interface {
	Columns() ([]string, error)
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close()
}

type Querier interface {
	Dialect() Dialect
	Exec(ctx context.Context, query string, args ...any) error
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
}

type querierContextKey struct{}

func WithQuerier(ctx context.Context, q Querier) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if q == nil {
		return ctx
	}
	return context.WithValue(ctx, querierContextKey{}, q)
}

func QuerierFromContext(ctx context.Context, fallback Querier) Querier {
	if ctx == nil {
		return fallback
	}
	if q, ok := ctx.Value(querierContextKey{}).(Querier); ok && q != nil {
		return q
	}
	return fallback
}

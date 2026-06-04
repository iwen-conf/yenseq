package repositories

import (
	"context"

	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type SQLDB interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type TxFunc func(ctx context.Context, tx Tx) error

type TxFuncWithReturn func(ctx context.Context, tx Tx) (any, error)

type TxManager interface {
	Exec(ctx context.Context, fns ...TxFunc) error
	ExecWithReturn(ctx context.Context, fns ...TxFuncWithReturn) (any, error)
}

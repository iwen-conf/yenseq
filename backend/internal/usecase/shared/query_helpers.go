package shared

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows)
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return false
}

func decodeStringList(raw any) (entities.StringList, error) {
	switch v := raw.(type) {
	case nil:
		return nil, nil
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		var out entities.StringList
		return out, json.Unmarshal(v, &out)
	case string:
		if v == "" {
			return nil, nil
		}
		var out entities.StringList
		return out, json.Unmarshal([]byte(v), &out)
	default:
		return nil, nil
	}
}

type txQuerier struct {
	tx repositories.Tx
}

func NewTxQuerier(tx repositories.Tx) repositories.Querier {
	if tx == nil {
		return nil
	}
	return &txQuerier{tx: tx}
}

func (q *txQuerier) Dialect() repositories.Dialect {
	return repositories.DialectPostgres
}

func (q *txQuerier) Exec(ctx context.Context, query string, args ...any) error {
	if q == nil || q.tx == nil {
		return nil
	}
	_, err := q.tx.Exec(ctx, query, args...)
	return err
}

func (q *txQuerier) Query(context.Context, string, ...any) (repositories.Rows, error) {
	return nil, errors.New("transaction querier does not support streaming queries")
}

func (q *txQuerier) QueryRow(ctx context.Context, query string, args ...any) repositories.Row {
	if q == nil || q.tx == nil {
		return nil
	}
	return q.tx.QueryRow(ctx, query, args...)
}

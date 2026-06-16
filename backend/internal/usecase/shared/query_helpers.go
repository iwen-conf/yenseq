package shared

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

func isNoRows(err error) bool {
	// 1. 调用“errors.Is”生成并返回“shared.isNoRows”的业务处理结果
	return errors.Is(err, sql.ErrNoRows)
}

func isUniqueConstraintError(err error) bool {
	// 1. 调用“errors.Is”生成并返回“shared.isUniqueConstraintError”的业务处理结果
	return errors.Is(err, repositories.ErrUniqueConstraint)
}

func decodeStringList(raw any) (entities.StringList, error) {
	// 1. 调用“len”获取或更新“shared.decodeStringList”的业务数据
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
	// 1. 在“shared.NewTxQuerier”中校验业务分支条件
	if tx == nil {
		return nil
	}
	// 2. 返回“shared.NewTxQuerier”的业务处理结果
	return &txQuerier{tx: tx}
}

func (q *txQuerier) Dialect() repositories.Dialect {
	// 1. 返回“shared.Dialect”的业务处理结果
	return repositories.DialectPostgres
}

func (q *txQuerier) Exec(ctx context.Context, query string, args ...any) error {
	// 1. 在“shared.Exec”中校验业务分支条件
	if q == nil || q.tx == nil {
		return nil
	}
	// 2. 调用“q.tx.Exec”获取或更新“shared.Exec”的业务数据
	_, err := q.tx.Exec(ctx, query, args...)
	// 3. 返回“shared.Exec”的业务处理结果
	return err
}

func (q *txQuerier) Query(context.Context, string, ...any) (repositories.Rows, error) {
	// 1. 调用“errors.New”生成并返回“shared.Query”的业务处理结果
	return nil, errors.New("transaction querier does not support streaming queries")
}

func (q *txQuerier) QueryRow(ctx context.Context, query string, args ...any) repositories.Row {
	// 1. 在“shared.QueryRow”中校验业务分支条件
	if q == nil || q.tx == nil {
		return nil
	}
	// 2. 调用“q.tx.QueryRow”生成并返回“shared.QueryRow”的业务处理结果
	return q.tx.QueryRow(ctx, query, args...)
}

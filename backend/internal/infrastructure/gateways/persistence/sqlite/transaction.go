package sqlite

import (
	"context"
	"fmt"

	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type GormTxManager struct {
	db *gorm.DB
}

func NewGormTxManager(db *gorm.DB) repositories.TxManager {
	return &GormTxManager{db: db}
}

func (m *GormTxManager) Exec(ctx context.Context, fns ...repositories.TxFunc) error {
	if m == nil || m.db == nil {
		return fmt.Errorf("tx manager requires gorm db")
	}
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		adapter := &gormTx{db: tx, q: NewGormTxQuerier(tx)}
		for _, fn := range fns {
			if fn == nil {
				continue
			}
			if err := fn(ctx, adapter); err != nil {
				return err
			}
		}
		return nil
	})
}

func (m *GormTxManager) ExecWithReturn(ctx context.Context, fns ...repositories.TxFuncWithReturn) (any, error) {
	var result any
	err := m.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		var err error
		for _, fn := range fns {
			if fn == nil {
				continue
			}
			result, err = fn(txCtx, tx)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type gormTx struct {
	db *gorm.DB
	q  repositories.Querier
}

type commandResult struct {
	rowsAffected int64
}

func (r commandResult) RowsAffected() int64 {
	return r.rowsAffected
}

func (tx *gormTx) Exec(ctx context.Context, sql string, args ...any) (repositories.CommandResult, error) {
	if tx == nil || tx.db == nil {
		return commandResult{}, nil
	}
	result := tx.db.WithContext(ctx).Exec(rebind(sql), args...)
	if result.Error != nil {
		return commandResult{}, normalizeSQLiteError(result.Error)
	}
	return commandResult{rowsAffected: result.RowsAffected}, nil
}

func (tx *gormTx) QueryRow(ctx context.Context, sql string, args ...any) repositories.Row {
	if tx == nil || tx.q == nil {
		return nil
	}
	return tx.q.QueryRow(ctx, sql, args...)
}

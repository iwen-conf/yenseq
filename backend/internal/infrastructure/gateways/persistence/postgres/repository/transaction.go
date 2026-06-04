package repository

import (
	"context"
	"fmt"

	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) repositories.TxManager {
	return &TxManager{pool: pool}
}

func (t *TxManager) Exec(ctx context.Context, fns ...repositories.TxFunc) error {
	if t == nil || t.pool == nil {
		return fmt.Errorf("tx manager requires postgres pool")
	}
	tx, err := t.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadWrite})
	if err != nil {
		return err
	}
	for _, fn := range fns {
		if fn == nil {
			continue
		}
		if err = fn(ctx, tx); err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				return fmt.Errorf("business error: %w, rollback failed: %v", err, rbErr)
			}
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (t *TxManager) ExecWithReturn(ctx context.Context, fns ...repositories.TxFuncWithReturn) (any, error) {
	var result any
	err := t.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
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

package sqlite

import (
	"database/sql"

	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

func NewGormQuerier(db *gorm.DB) repositories.Querier {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil
	}
	return NewDBQuerier(sqlDB)
}

func NewGormTxQuerier(tx *gorm.DB) repositories.Querier {
	if tx == nil {
		return nil
	}
	if tx.Statement != nil && tx.Statement.ConnPool != nil {
		if sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx); ok {
			return NewTxQuerier(sqlTx)
		}
	}
	return NewGormQuerier(tx)
}

package sqlite

import (
	"database/sql"

	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

func SQLDB(tx *gorm.DB) repositories.SQLDB {
	if tx == nil {
		return nil
	}
	sqlDB, err := tx.DB()
	if err != nil {
		return nil
	}
	return sqlDB
}

func SQLTx(tx *gorm.DB) repositories.SQLDB {
	if tx == nil {
		return nil
	}
	if tx.Statement != nil && tx.Statement.ConnPool != nil {
		if sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx); ok {
			return sqlTx
		}
	}
	return SQLDB(tx)
}

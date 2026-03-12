package sqlite

import (
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"gorm.io/gorm"
)

func InitSchema(db *gorm.DB) error {
	if db == nil {
		return errors.New("nil db")
	}
	return db.AutoMigrate(
		&entities.User{},
		&entities.Warehouse{},
		&entities.Product{},
		&entities.Supplier{},
		&entities.PurchaseInbound{},
		&entities.PurchaseInboundLine{},
		&entities.StockMovement{},
	)
}

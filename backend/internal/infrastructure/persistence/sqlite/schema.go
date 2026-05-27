package sqlite

import (
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"gorm.io/gorm"
)

func InitSchema(db *gorm.DB) error {
	if db == nil {
		return errors.New("nil db")
	}

	if err := db.AutoMigrate(&entities.User{}); err != nil {
		return err
	}
	if err := ensureUserAuthColumns(db); err != nil {
		return err
	}

	models := []any{
		&entities.Warehouse{},
		&entities.Product{},
		&entities.Supplier{},
		&entities.Customer{},
		&entities.OrgNode{},
		&entities.Store{},
		&entities.UserStoreMembership{},
		&entities.PurchaseInbound{},
		&entities.PurchaseInboundLine{},
		&entities.PurchaseReturn{},
		&entities.PurchaseReturnLine{},
		&entities.SalesOutbound{},
		&entities.SalesOutboundLine{},
		&entities.SalesReturn{},
		&entities.SalesReturnLine{},
		&entities.StockCount{},
		&entities.StockCountLine{},
		&entities.StockAdjust{},
		&entities.StockAdjustLine{},
		&entities.StockMovement{},
		&entities.OrderRequest{},
		&entities.OrderRequestItem{},
		&entities.StoreTransfer{},
		&entities.StoreTransferItem{},
		&entities.StockDamage{},
		&entities.StockDamageItem{},
		&entities.WorkflowDefinition{},
		&entities.WorkflowInstance{},
		&entities.WorkflowTask{},
		&entities.AuditLog{},
		&entities.AuditChange{},
		&entities.SettlementLedger{},
		&entities.SettlementTransaction{},
		&entities.SystemSetting{},
	}

	for _, model := range models {
		if err := db.AutoMigrate(model); err != nil {
			if isIgnorableLegacyWarehouseIndexError(err) {
				continue
			}
			return err
		}
	}
	return nil
}

func isIgnorableLegacyWarehouseIndexError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint failed: warehouses.name")
}

func ensureUserAuthColumns(db *gorm.DB) error {
	if !db.Migrator().HasColumn(&entities.User{}, "auth_provider") {
		if err := db.Migrator().AddColumn(&entities.User{}, "AuthProvider"); err != nil {
			return err
		}
	}
	if !db.Migrator().HasColumn(&entities.User{}, "oidc_subject") {
		if err := db.Migrator().AddColumn(&entities.User{}, "OIDCSubject"); err != nil {
			return err
		}
	}
	return db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_users_oidc_subject
		ON users (oidc_subject)
		WHERE oidc_subject IS NOT NULL
	`).Error
}

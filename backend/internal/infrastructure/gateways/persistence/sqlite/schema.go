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
	if err := db.AutoMigrate(&entities.UserIdentityBinding{}); err != nil {
		return err
	}
	if err := ensureUserAuthColumns(db); err != nil {
		return err
	}

	models := []any{
		&entities.Warehouse{},
		&entities.ProductCategory{},
		&entities.Product{},
		&entities.Supplier{},
		&entities.SupplierProduct{},
		&entities.Customer{},
		&entities.AssetCategory{},
		&entities.Asset{},
		&entities.AssetEvent{},
		&entities.AssetClaim{},
		&entities.AssetRepair{},
		&entities.AssetScrap{},
		&entities.OrgNode{},
		&entities.Store{},
		&entities.UserStoreMembership{},
		&entities.PurchaseInbound{},
		&entities.PurchaseInboundLine{},
		&entities.PurchaseInboundActionIdempotency{},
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
		&entities.AdHocPurchase{},
		&entities.AdHocPurchaseItem{},
		&entities.Shipment{},
		&entities.FreightRecord{},
		&entities.NotificationState{},
		&entities.WorkflowDefinition{},
		&entities.WorkflowInstance{},
		&entities.WorkflowTask{},
		&entities.AuditLog{},
		&entities.AuditChange{},
		&entities.AIQueryLog{},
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
	if err := ensureProductCategoryColumns(db); err != nil {
		return err
	}
	if err := ensureScopedFactColumns(db); err != nil {
		return err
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

func ensureProductCategoryColumns(db *gorm.DB) error {
	if !db.Migrator().HasColumn(&entities.Product{}, "category_id") {
		if err := db.Migrator().AddColumn(&entities.Product{}, "CategoryID"); err != nil {
			return err
		}
	}
	return db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_products_category_id
		ON products (category_id)
	`).Error
}

func ensureScopedFactColumns(db *gorm.DB) error {
	statements := []string{
		`UPDATE purchase_inbounds
		 SET store_id = (
		 	SELECT stores.id FROM stores WHERE stores.warehouse_id = purchase_inbounds.warehouse_id LIMIT 1
		 ),
		     org_node_id = (
		 	SELECT stores.org_node_id FROM stores WHERE stores.warehouse_id = purchase_inbounds.warehouse_id LIMIT 1
		 )
		 WHERE (store_id IS NULL OR store_id = '')`,
		`UPDATE purchase_returns
		 SET store_id = (
		 	SELECT stores.id FROM stores WHERE stores.warehouse_id = purchase_returns.warehouse_id LIMIT 1
		 ),
		     org_node_id = (
		 	SELECT stores.org_node_id FROM stores WHERE stores.warehouse_id = purchase_returns.warehouse_id LIMIT 1
		 )
		 WHERE (store_id IS NULL OR store_id = '')`,
		`UPDATE sales_outbounds
		 SET store_id = (
		 	SELECT stores.id FROM stores WHERE stores.warehouse_id = sales_outbounds.warehouse_id LIMIT 1
		 ),
		     org_node_id = (
		 	SELECT stores.org_node_id FROM stores WHERE stores.warehouse_id = sales_outbounds.warehouse_id LIMIT 1
		 )
		 WHERE (store_id IS NULL OR store_id = '')`,
		`UPDATE sales_returns
		 SET store_id = (
		 	SELECT stores.id FROM stores WHERE stores.warehouse_id = sales_returns.warehouse_id LIMIT 1
		 ),
		     org_node_id = (
		 	SELECT stores.org_node_id FROM stores WHERE stores.warehouse_id = sales_returns.warehouse_id LIMIT 1
		 )
		 WHERE (store_id IS NULL OR store_id = '')`,
		`UPDATE stock_movements
		 SET store_id = (
		 	SELECT stores.id FROM stores WHERE stores.warehouse_id = stock_movements.warehouse_id LIMIT 1
		 ),
		     org_node_id = (
		 	SELECT stores.org_node_id FROM stores WHERE stores.warehouse_id = stock_movements.warehouse_id LIMIT 1
		 )
		 WHERE (store_id IS NULL OR store_id = '')`,
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

package entities

import "time"

type StockMovement struct {
	ID            string  `gorm:"primaryKey;size:64" json:"id"`
	MovementType  string  `gorm:"size:64;index" json:"movement_type"`
	StoreID       *string `gorm:"size:64;index:idx_stock_movements_store" json:"store_id,omitempty"`
	OrgNodeID     *string `gorm:"size:64;index:idx_stock_movements_org" json:"org_node_id,omitempty"`
	WarehouseID   string  `gorm:"size:64;index" json:"warehouse_id"`
	ProductID     string  `gorm:"size:64;index" json:"product_id"`
	QtyDelta      int64   `json:"qty_delta"`
	UnitCostCents int64   `json:"unit_cost_cents"`

	DocType    string    `gorm:"size:64" json:"doc_type"`
	DocID      string    `gorm:"size:64;index" json:"doc_id"`
	DocNo      string    `gorm:"size:64;index" json:"doc_no"`
	OccurredAt time.Time `gorm:"index" json:"occurred_at"`

	CreatedBy string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

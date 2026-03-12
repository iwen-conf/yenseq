package entities

import "time"

type PurchaseInbound struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	No          string    `gorm:"size:64;uniqueIndex" json:"no"`
	Status      string    `gorm:"size:32;index" json:"status"`
	SupplierID  string    `gorm:"size:64;index" json:"supplier_id"`
	WarehouseID string    `gorm:"size:64;index" json:"warehouse_id"`
	OccurredAt  time.Time `gorm:"index" json:"occurred_at"`
	Remark      string    `gorm:"size:1024" json:"remark"`
	CreatedBy   string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt time.Time `json:"completed_at"`

	Lines []PurchaseInboundLine `gorm:"foreignKey:PurchaseInboundID" json:"lines,omitempty"`
}

type PurchaseInboundLine struct {
	ID                string    `gorm:"primaryKey;size:64" json:"id"`
	PurchaseInboundID string    `gorm:"size:64;index" json:"purchase_inbound_id"`
	ProductID         string    `gorm:"size:64;index" json:"product_id"`
	Qty               int64     `json:"qty"`
	UnitPriceCents    int64     `json:"unit_price_cents"`
	CreatedAt         time.Time `json:"created_at"`
}

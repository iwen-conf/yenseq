package entities

import "time"

type SalesOutbound struct {
	ID            string    `gorm:"primaryKey;size:64" json:"id"`
	No            string    `gorm:"size:64;uniqueIndex" json:"no"`
	Status        string    `gorm:"size:32;index" json:"status"`
	CustomerID    string    `gorm:"size:64;index" json:"customer_id"`
	CustomerName  string    `gorm:"size:255" json:"customer_name"`
	WarehouseID   string    `gorm:"size:64;index" json:"warehouse_id"`
	WarehouseName string    `gorm:"size:128" json:"warehouse_name"`
	OccurredAt    time.Time `gorm:"index" json:"occurred_at"`
	Remark        string    `gorm:"size:1024" json:"remark"`
	CreatedBy     string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	SubmittedBy   string    `gorm:"size:64;index" json:"submitted_by"`
	SubmittedAt   time.Time `json:"submitted_at"`
	ApprovedBy    string    `gorm:"size:64;index" json:"approved_by"`
	ApprovedAt    time.Time `json:"approved_at"`
	CanceledBy    string    `gorm:"size:64;index" json:"canceled_by"`
	CanceledAt    time.Time `json:"canceled_at"`
	CompletedAt   time.Time `json:"completed_at"`

	Lines []SalesOutboundLine `gorm:"foreignKey:SalesOutboundID" json:"lines,omitempty"`
}

type SalesOutboundLine struct {
	ID              string    `gorm:"primaryKey;size:64" json:"id"`
	SalesOutboundID string    `gorm:"size:64;index" json:"sales_outbound_id"`
	ProductID       string    `gorm:"size:64;index" json:"product_id"`
	ProductName     string    `gorm:"size:255" json:"product_name"`
	Qty             int64     `json:"qty"`
	UnitPriceCents  int64     `json:"unit_price_cents"`
	CreatedAt       time.Time `json:"created_at"`
}

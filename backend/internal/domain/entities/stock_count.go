package entities

import "time"

type StockCount struct {
	ID            string    `gorm:"primaryKey;size:64" json:"id"`
	No            string    `gorm:"size:64;uniqueIndex" json:"no"`
	Status        string    `gorm:"size:32;index" json:"status"`
	WarehouseID   string    `gorm:"size:64;index" json:"warehouse_id"`
	WarehouseName string    `gorm:"size:128" json:"warehouse_name"`
	OccurredAt    time.Time `gorm:"index" json:"occurred_at"`
	Remark        string    `gorm:"size:1024" json:"remark"`
	EvidenceAttachments StringList `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy     string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	SubmittedBy   string    `gorm:"size:64;index" json:"submitted_by"`
	SubmittedAt   time.Time `json:"submitted_at"`
	ApprovedBy    string    `gorm:"size:64;index" json:"approved_by"`
	ApprovedAt    time.Time `json:"approved_at"`
	CanceledBy    string    `gorm:"size:64;index" json:"canceled_by"`
	CanceledAt    time.Time `json:"canceled_at"`
	CompletedAt   time.Time `json:"completed_at"`

	Lines []StockCountLine `gorm:"foreignKey:StockCountID" json:"lines,omitempty"`
}

type StockCountLine struct {
	ID            string    `gorm:"primaryKey;size:64" json:"id"`
	StockCountID  string    `gorm:"size:64;index" json:"stock_count_id"`
	ProductID     string    `gorm:"size:64;index" json:"product_id"`
	ProductName   string    `gorm:"size:255" json:"product_name"`
	CountQty      int64     `json:"count_qty"`
	SnapshotQty   int64     `json:"snapshot_qty"`
	DifferenceQty int64     `json:"difference_qty"`
	CreatedAt     time.Time `json:"created_at"`
}

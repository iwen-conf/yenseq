package entities

import "time"

type OrderRequest struct {
	ID               string             `gorm:"primaryKey;size:64" json:"id"`
	No               string             `gorm:"size:64;uniqueIndex" json:"no"`
	StoreID          string             `gorm:"size:64;index:idx_or_store" json:"store_id"`
	OrgNodeID        string             `gorm:"size:64;index" json:"org_node_id"`
	Status           string             `gorm:"size:32;index:idx_or_status" json:"status"`
	TotalAmountCents int64              `json:"total_amount_cents"`
	Remark           string             `gorm:"size:1024" json:"remark"`
	EvidenceAttachments StringList       `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy        string             `gorm:"size:36;index" json:"created_by"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
	Items            []OrderRequestItem `gorm:"foreignKey:RequestID" json:"items,omitempty"`
}

type OrderRequestItem struct {
	ID             string  `gorm:"primaryKey;size:64" json:"id"`
	RequestID      string  `gorm:"size:64;index:idx_or_items_req" json:"request_id"`
	ProductID      string  `gorm:"size:64;index" json:"product_id"`
	Quantity       float64 `gorm:"type:decimal(18,4)" json:"quantity"`
	UnitPriceCents *int64  `json:"unit_price_cents,omitempty"`
	Remark         string  `gorm:"size:512" json:"remark"`
}

package entities

import "time"

type StockDamage struct {
	ID               string            `gorm:"primaryKey;size:64" json:"id"`
	No               string            `gorm:"size:64;uniqueIndex" json:"no"`
	StoreID          string            `gorm:"size:64;index" json:"store_id"`
	OrgNodeID        string            `gorm:"size:64;index" json:"org_node_id"`
	Status           string            `gorm:"size:32;index" json:"status"`
	TotalAmountCents int64             `json:"total_amount_cents"`
	Reason           string            `gorm:"size:255" json:"reason"`
	Remark           string            `gorm:"size:1024" json:"remark"`
	EvidenceAttachments StringList     `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy        string            `gorm:"size:36;index" json:"created_by"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	Items            []StockDamageItem `gorm:"foreignKey:DamageID" json:"items,omitempty"`
}

type StockDamageItem struct {
	ID             string  `gorm:"primaryKey;size:64" json:"id"`
	DamageID       string  `gorm:"size:64;index" json:"damage_id"`
	ProductID      string  `gorm:"size:64;index" json:"product_id"`
	Quantity       float64 `gorm:"type:decimal(18,4)" json:"quantity"`
	UnitPriceCents *int64  `json:"unit_price_cents,omitempty"`
	Remark         string  `gorm:"size:512" json:"remark"`
}

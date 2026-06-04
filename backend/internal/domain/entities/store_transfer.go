package entities

import "time"

type StoreTransfer struct {
	ID               string              `gorm:"primaryKey;size:64" json:"id"`
	No               string              `gorm:"size:64;uniqueIndex" json:"no"`
	FromStoreID      string              `gorm:"size:64;index" json:"from_store_id"`
	ToStoreID        string              `gorm:"size:64;index" json:"to_store_id"`
	OrgNodeID        string              `gorm:"size:64;index" json:"org_node_id"`
	Status           string              `gorm:"size:32;index" json:"status"`
	TotalAmountCents int64               `json:"total_amount_cents"`
	Remark           string              `gorm:"size:1024" json:"remark"`
	EvidenceAttachments StringList        `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy        string              `gorm:"size:36;index" json:"created_by"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
	FreightSummary   *FreightSummary     `gorm:"-" json:"freight_summary,omitempty"`
	Items            []StoreTransferItem `gorm:"foreignKey:TransferID" json:"items,omitempty"`
}

type StoreTransferItem struct {
	ID             string  `gorm:"primaryKey;size:64" json:"id"`
	TransferID     string  `gorm:"size:64;index" json:"transfer_id"`
	ProductID      string  `gorm:"size:64;index" json:"product_id"`
	Quantity       float64 `gorm:"type:decimal(18,4)" json:"quantity"`
	UnitPriceCents *int64  `json:"unit_price_cents,omitempty"`
	Remark         string  `gorm:"size:512" json:"remark"`
}

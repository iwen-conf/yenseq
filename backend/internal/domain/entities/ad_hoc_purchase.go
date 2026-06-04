package entities

import "time"

type AdHocPurchase struct {
	ID               string              `gorm:"primaryKey;size:64" json:"id"`
	No               string              `gorm:"size:64;uniqueIndex:idx_ad_hoc_purchases_no" json:"no"`
	StoreID          string              `gorm:"size:64;index:idx_ad_hoc_purchases_store_id" json:"store_id"`
	OrgNodeID        string              `gorm:"size:64;index:idx_ad_hoc_purchases_org_node" json:"org_node_id"`
	Kind             string              `gorm:"size:16;index:idx_ad_hoc_purchases_kind" json:"kind"`
	Status           string              `gorm:"size:32;index:idx_ad_hoc_purchases_status" json:"status"`
	TotalAmountCents int64               `json:"total_amount_cents"`
	Reason           string              `gorm:"size:255" json:"reason"`
	Remark           string              `gorm:"size:1024" json:"remark"`
	EvidenceAttachments StringList       `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy        string              `gorm:"size:36;index:idx_ad_hoc_purchases_created_by" json:"created_by"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
	Items            []AdHocPurchaseItem `gorm:"foreignKey:PurchaseID" json:"items,omitempty"`
}

type AdHocPurchaseItem struct {
	ID             string  `gorm:"primaryKey;size:64" json:"id"`
	PurchaseID     string  `gorm:"size:64;index:idx_ad_hoc_purchase_items_purchase_id" json:"purchase_id"`
	ProductID      string  `gorm:"size:64;index:idx_ad_hoc_purchase_items_product_id" json:"product_id"`
	Quantity       float64 `gorm:"type:decimal(18,4)" json:"quantity"`
	UnitPriceCents *int64  `json:"unit_price_cents,omitempty"`
	Remark         string  `gorm:"size:512" json:"remark"`
}

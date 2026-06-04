package entities

import "time"

type Asset struct {
	ID                string    `gorm:"primaryKey;size:64" json:"id"`
	Code              string    `gorm:"size:64;uniqueIndex" json:"code"`
	Name              string    `gorm:"size:128;index" json:"name"`
	CategoryID        string    `gorm:"size:64;index" json:"category_id"`
	OrgNodeID         string    `gorm:"size:64;index" json:"org_node_id"`
	StoreID           *string   `gorm:"size:64;index" json:"store_id,omitempty"`
	HolderUserID      *string   `gorm:"size:36;index" json:"holder_user_id,omitempty"`
	Status            string    `gorm:"size:32;index" json:"status"`
	PurchaseDate      *time.Time `gorm:"type:date" json:"purchase_date,omitempty"`
	PurchaseCostCents int64     `json:"purchase_cost_cents"`
	SupplierID        *string   `gorm:"size:64;index" json:"supplier_id,omitempty"`
	WarrantyUntil     *time.Time `gorm:"type:date" json:"warranty_until,omitempty"`
	SpecJSON          JSONValue `gorm:"type:jsonb" json:"spec_json"`
	Remark            string    `gorm:"size:1024" json:"remark"`
	PhotoAttachments  StringList `gorm:"type:text" json:"photo_attachments,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

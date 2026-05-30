package entities

import "time"

type AssetCategory struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	ParentID  *string   `gorm:"size:64;index:idx_asset_categories_parent_code,unique" json:"parent_id,omitempty"`
	Code      string    `gorm:"size:64;index:idx_asset_categories_parent_code,unique" json:"code"`
	Name      string    `gorm:"size:128;index" json:"name"`
	Path      string    `gorm:"size:512;index:idx_asset_categories_path" json:"path"`
	Depth     int       `json:"depth"`
	Status    string    `gorm:"size:32;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

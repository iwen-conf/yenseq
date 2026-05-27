package entities

import "time"

type OrgNode struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	ParentID  *string   `gorm:"size:64;index:idx_org_nodes_parent" json:"parent_id,omitempty"`
	Kind      string    `gorm:"size:32;index" json:"kind"`
	Code      string    `gorm:"size:64;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:128" json:"name"`
	Path      string    `gorm:"size:512;index:idx_org_nodes_path" json:"path"`
	Depth     int       `json:"depth"`
	Status    string    `gorm:"size:32;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

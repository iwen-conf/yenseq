package entities

import "time"

type UserStoreMembership struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	UserID    string    `gorm:"size:36;index:idx_usm_user" json:"user_id"`
	OrgNodeID string    `gorm:"size:64;index:idx_usm_node" json:"org_node_id"`
	Role      string    `gorm:"size:64" json:"role"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
}

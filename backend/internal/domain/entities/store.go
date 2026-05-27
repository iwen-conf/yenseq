package entities

import "time"

type Store struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	OrgNodeID   string    `gorm:"size:64;uniqueIndex" json:"org_node_id"`
	WarehouseID string    `gorm:"size:64;index" json:"warehouse_id"`
	Contact     string    `gorm:"size:128" json:"contact"`
	Address     string    `gorm:"size:512" json:"address"`
	Timezone    string    `gorm:"size:64" json:"timezone"`
	Status      string    `gorm:"size:32;index" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

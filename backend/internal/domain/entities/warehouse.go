package entities

import "time"

type Warehouse struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Status    string    `gorm:"size:32;index" json:"status"`
	Name      string    `gorm:"size:128;uniqueIndex" json:"name"`
	Remark    string    `gorm:"size:512" json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

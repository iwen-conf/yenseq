package entities

import "time"

type SystemSetting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	ValueJSON string    `gorm:"type:text" json:"value_json"`
	UpdatedBy string    `gorm:"size:64;index" json:"updated_by"`
	UpdatedAt time.Time `gorm:"index" json:"updated_at"`
}

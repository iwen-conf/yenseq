package entities

import "time"

type AuditLog struct {
	ID         string    `gorm:"primaryKey;size:64" json:"id"`
	Action     string    `gorm:"size:128;index" json:"action"`
	DocType    string    `gorm:"size:64;index" json:"doc_type"`
	DocID      string    `gorm:"size:64;index" json:"doc_id"`
	DocNo      string    `gorm:"size:64;index" json:"doc_no"`
	ActorID    string    `gorm:"size:64;index" json:"actor_id"`
	ActorName  string    `gorm:"-" json:"actor_name,omitempty"`
	DetailJSON string    `gorm:"type:text" json:"detail_json"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

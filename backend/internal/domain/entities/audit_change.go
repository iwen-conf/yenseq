package entities

import "time"

type AuditChange struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	AuditID   string    `gorm:"size:64;index:idx_audit_changes_log" json:"audit_id"`
	FieldPath string    `gorm:"size:255" json:"field_path"`
	BeforeVal string    `gorm:"type:text" json:"before_val"`
	AfterVal  string    `gorm:"type:text" json:"after_val"`
	CreatedAt time.Time `json:"created_at"`
}

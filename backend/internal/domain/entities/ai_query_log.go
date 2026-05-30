package entities

import "time"

type AIQueryLog struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	UserID       string    `gorm:"size:36;not null;index:idx_ai_query_logs_user" json:"user_id"`
	Question     string    `gorm:"size:2048;not null" json:"question"`
	GeneratedSQL string    `gorm:"type:text" json:"generated_sql"`
	ExecutedSQL  string    `gorm:"type:text" json:"executed_sql"`
	Status       string    `gorm:"size:32;not null;index:idx_ai_query_logs_status" json:"status"`
	RejectReason string    `gorm:"size:256" json:"reject_reason"`
	RowCount     int64     `gorm:"not null;default:0" json:"row_count"`
	DurationMs   int64     `gorm:"not null;default:0" json:"duration_ms"`
	CreatedAt    time.Time `gorm:"not null;index:idx_ai_query_logs_created" json:"created_at"`
}

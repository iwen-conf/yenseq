package entities

import "time"

type NotificationState struct {
	ID          string     `gorm:"primaryKey;size:64" json:"id"`
	UserID      string     `gorm:"size:36;uniqueIndex:uq_notification_state_source,priority:1;index:idx_notification_states_user_read,priority:1" json:"user_id"`
	SourceType  string     `gorm:"size:32;uniqueIndex:uq_notification_state_source,priority:2" json:"source_type"`
	SourceID    string     `gorm:"size:64;uniqueIndex:uq_notification_state_source,priority:3" json:"source_id"`
	ReadAt      *time.Time `gorm:"index:idx_notification_states_user_read,priority:2" json:"read_at,omitempty"`
	DismissedAt *time.Time `json:"dismissed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

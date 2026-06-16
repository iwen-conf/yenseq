package entities

import "time"

type UserIdentityBinding struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	UserID    string    `gorm:"size:36;index" json:"user_id"`
	Provider  string    `gorm:"size:32;uniqueIndex:idx_user_identity_provider_subject;index" json:"provider"`
	Subject   string    `gorm:"size:255;uniqueIndex:idx_user_identity_provider_subject" json:"subject"`
	CreatedAt time.Time `json:"created_at"`
}

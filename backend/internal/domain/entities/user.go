package entities

import "time"

type User struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	Status       string    `gorm:"size:32;index" json:"status"`
	Email        string    `gorm:"size:255;uniqueIndex" json:"email"`
	Nickname     string    `gorm:"size:128" json:"nickname"`
	Role         string    `gorm:"size:64;index" json:"role"`
	AuthProvider string    `gorm:"size:32;index" json:"auth_provider,omitempty"`
	OIDCSubject  *string   `gorm:"column:oidc_subject;size:255" json:"oidc_subject,omitempty"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	WechatBound  bool      `gorm:"-" json:"wechat_bound,omitempty"`
}

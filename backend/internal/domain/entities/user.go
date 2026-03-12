package entities

import "time"

type User struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	Status       string    `gorm:"size:32;index" json:"status"`
	Email        string    `gorm:"size:255;uniqueIndex" json:"email"`
	Nickname     string    `gorm:"size:128" json:"nickname"`
	Role         string    `gorm:"size:64;index" json:"role"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

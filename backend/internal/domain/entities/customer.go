package entities

import "time"

type Customer struct {
	ID              string    `gorm:"primaryKey;size:64" json:"id"`
	Status          string    `gorm:"size:32;index" json:"status"`
	Name            string    `gorm:"size:255;uniqueIndex" json:"name"`
	ContactName     string    `gorm:"size:128" json:"contact_name"`
	Phone           string    `gorm:"size:64" json:"phone"`
	Email           string    `gorm:"size:255" json:"email"`
	Address         string    `gorm:"size:512" json:"address"`
	TaxNo           string    `gorm:"size:64" json:"tax_no"`
	PaymentTermDays int       `json:"payment_term_days"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

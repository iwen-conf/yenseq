package entities

import "time"

type Product struct {
	ID                        string    `gorm:"primaryKey;size:64" json:"id"`
	Status                    string    `gorm:"size:32;index" json:"status"`
	Name                      string    `gorm:"size:255;uniqueIndex" json:"name"`
	SKUCode                   string    `gorm:"size:64;index" json:"sku_code"`
	Barcode                   string    `gorm:"size:64;index" json:"barcode"`
	CategoryID                *string   `gorm:"size:64;index" json:"category_id,omitempty"`
	CategoryName              string    `gorm:"size:128;index" json:"category_name"`
	UnitName                  string    `gorm:"size:64" json:"unit_name"`
	DefaultPurchasePriceCents int64     `json:"default_purchase_price_cents"`
	DefaultSalePriceCents     int64     `json:"default_sale_price_cents"`
	DefaultTaxRateBps         int       `json:"default_tax_rate_bps"`
	TaxMode                   string    `gorm:"size:32" json:"tax_mode"`
	LowStockThreshold         int64     `json:"low_stock_threshold"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

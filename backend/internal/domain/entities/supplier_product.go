package entities

import "time"

type SupplierProduct struct {
	ID               string     `gorm:"primaryKey;size:64" json:"id"`
	SupplierID       string     `gorm:"size:64;index;uniqueIndex:idx_supplier_products_supplier_product" json:"supplier_id"`
	SupplierName     string     `gorm:"size:255" json:"supplier_name"`
	ProductID        string     `gorm:"size:64;index;uniqueIndex:idx_supplier_products_supplier_product" json:"product_id"`
	ProductName      string     `gorm:"size:255" json:"product_name"`
	SupplierSKU      string     `gorm:"size:128;index" json:"supplier_sku"`
	Status           string     `gorm:"size:32;index" json:"status"`
	IsPrimary        bool       `gorm:"index" json:"is_primary"`
	PriceCents       int64      `json:"price_cents"`
	TaxRateBps       int        `json:"tax_rate_bps"`
	MinOrderQty      int64      `json:"min_order_qty"`
	LeadDays         int        `json:"lead_days"`
	DeliveryWeekdays string     `gorm:"size:64" json:"delivery_weekdays"`
	CutoffTime       string     `gorm:"size:16" json:"cutoff_time"`
	ValidFrom        *time.Time `gorm:"index" json:"valid_from,omitempty"`
	ValidTo          *time.Time `gorm:"index" json:"valid_to,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

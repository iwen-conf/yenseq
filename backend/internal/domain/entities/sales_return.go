package entities

import "time"

type SalesReturn struct {
	ID                 string    `gorm:"primaryKey;size:64" json:"id"`
	No                 string    `gorm:"size:64;uniqueIndex" json:"no"`
	Status             string    `gorm:"size:32;index" json:"status"`
	SourceDocType      string    `gorm:"size:64;index" json:"source_doc_type"`
	SourceDocID        string    `gorm:"size:64;index" json:"source_doc_id"`
	SourceDocNo        string    `gorm:"size:64;index" json:"source_doc_no"`
	CustomerID         string    `gorm:"size:64;index" json:"customer_id"`
	CustomerName       string    `gorm:"size:255" json:"customer_name"`
	StoreID            *string   `gorm:"size:64;index:idx_sales_returns_store" json:"store_id,omitempty"`
	OrgNodeID          *string   `gorm:"size:64;index:idx_sales_returns_org" json:"org_node_id,omitempty"`
	WarehouseID        string    `gorm:"size:64;index" json:"warehouse_id"`
	WarehouseName      string    `gorm:"size:128" json:"warehouse_name"`
	AmountExclTaxCents int64     `json:"amount_excl_tax_cents"`
	AmountTaxCents     int64     `json:"amount_tax_cents"`
	AmountTotalCents   int64     `json:"amount_total_cents"`
	DueAt              time.Time `gorm:"index" json:"due_at"`
	OccurredAt         time.Time `gorm:"index" json:"occurred_at"`
	Remark             string    `gorm:"size:1024" json:"remark"`
	CreatedBy          string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
	SubmittedBy        string    `gorm:"size:64;index" json:"submitted_by"`
	SubmittedAt        time.Time `json:"submitted_at"`
	ApprovedBy         string    `gorm:"size:64;index" json:"approved_by"`
	ApprovedAt         time.Time `json:"approved_at"`
	CanceledBy         string    `gorm:"size:64;index" json:"canceled_by"`
	CanceledAt         time.Time `json:"canceled_at"`
	CompletedAt        time.Time `json:"completed_at"`

	Lines []SalesReturnLine `gorm:"foreignKey:SalesReturnID" json:"lines,omitempty"`
}

type SalesReturnLine struct {
	ID                string    `gorm:"primaryKey;size:64" json:"id"`
	SalesReturnID     string    `gorm:"size:64;index" json:"sales_return_id"`
	SourceLineID      string    `gorm:"size:64;index" json:"source_line_id"`
	ProductID         string    `gorm:"size:64;index" json:"product_id"`
	ProductName       string    `gorm:"size:255" json:"product_name"`
	Qty               int64     `json:"qty"`
	UnitPriceCents    int64     `json:"unit_price_cents"`
	UnitCostCents     int64     `json:"unit_cost_cents"`
	TaxMode           string    `gorm:"size:32" json:"tax_mode"`
	TaxRateBps        int       `json:"tax_rate_bps"`
	LineSubtotalCents int64     `json:"line_subtotal_cents"`
	LineTaxCents      int64     `json:"line_tax_cents"`
	LineTotalCents    int64     `json:"line_total_cents"`
	LineCostCents     int64     `json:"line_cost_cents"`
	CreatedAt         time.Time `json:"created_at"`
}

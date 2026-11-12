package entities

import "time"

type PurchaseInbound struct {
	ID                     string          `gorm:"primaryKey;size:64" json:"id"`
	No                     string          `gorm:"size:64;uniqueIndex" json:"no"`
	Status                 string          `gorm:"size:32;index" json:"status"`
	SupplierID             string          `gorm:"size:64;index" json:"supplier_id"`
	SupplierName           string          `gorm:"size:255" json:"supplier_name"`
	StoreID                *string         `gorm:"size:64;index:idx_purchase_inbounds_store" json:"store_id,omitempty"`
	OrgNodeID              *string         `gorm:"size:64;index:idx_purchase_inbounds_org" json:"org_node_id,omitempty"`
	WarehouseID            string          `gorm:"size:64;index" json:"warehouse_id"`
	WarehouseName          string          `gorm:"size:128" json:"warehouse_name"`
	AmountExclTaxCents     int64           `json:"amount_excl_tax_cents"`
	AmountTaxCents         int64           `json:"amount_tax_cents"`
	AmountTotalCents       int64           `json:"amount_total_cents"`
	DueAt                  time.Time       `gorm:"index" json:"due_at"`
	OccurredAt             time.Time       `gorm:"index" json:"occurred_at"`
	Remark                 string          `gorm:"size:1024" json:"remark"`
	EvidenceAttachments    StringList      `gorm:"type:text" json:"evidence_attachments,omitempty"`
	CreatedBy              string          `gorm:"size:64;index;uniqueIndex:uniq_purchase_inbound_idempotency" json:"created_by"`
	IdempotencyKey         *string         `gorm:"size:128;uniqueIndex:uniq_purchase_inbound_idempotency" json:"idempotency_key,omitempty"`
	IdempotencyFingerprint string          `gorm:"size:64" json:"-"`
	CreatedAt              time.Time       `json:"created_at"`
	SubmittedBy            string          `gorm:"size:64;index" json:"submitted_by"`
	SubmittedAt            time.Time       `json:"submitted_at"`
	ApprovedBy             string          `gorm:"size:64;index" json:"approved_by"`
	ApprovedAt             time.Time       `json:"approved_at"`
	CanceledBy             string          `gorm:"size:64;index" json:"canceled_by"`
	CanceledAt             time.Time       `json:"canceled_at"`
	CompletedAt            time.Time       `json:"completed_at"`
	FreightSummary         *FreightSummary `gorm:"-" json:"freight_summary,omitempty"`

	Lines []PurchaseInboundLine `gorm:"foreignKey:PurchaseInboundID" json:"lines,omitempty"`
}

type PurchaseInboundLine struct {
	ID                string    `gorm:"primaryKey;size:64" json:"id"`
	PurchaseInboundID string    `gorm:"size:64;index" json:"purchase_inbound_id"`
	ProductID         string    `gorm:"size:64;index" json:"product_id"`
	ProductName       string    `gorm:"size:255" json:"product_name"`
	Qty               int64     `json:"qty"`
	UnitPriceCents    int64     `json:"unit_price_cents"`
	TaxMode           string    `gorm:"size:32" json:"tax_mode"`
	TaxRateBps        int       `json:"tax_rate_bps"`
	LineSubtotalCents int64     `json:"line_subtotal_cents"`
	LineTaxCents      int64     `json:"line_tax_cents"`
	LineTotalCents    int64     `json:"line_total_cents"`
	CreatedAt         time.Time `json:"created_at"`
}

type PurchaseInboundActionIdempotency struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	CreatedBy   string    `gorm:"size:64;uniqueIndex:uniq_purchase_inbound_action_idempotency" json:"-"`
	Key         string    `gorm:"column:idempotency_key;size:128;uniqueIndex:uniq_purchase_inbound_action_idempotency" json:"-"`
	DocumentID  string    `gorm:"size:64;index" json:"document_id"`
	Action      string    `gorm:"size:32;index" json:"action"`
	Fingerprint string    `gorm:"size:64" json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}

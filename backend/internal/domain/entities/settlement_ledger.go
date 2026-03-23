package entities

import "time"

type SettlementLedger struct {
	ID                     string    `gorm:"primaryKey;size:64" json:"id"`
	Direction              string    `gorm:"size:32;index;uniqueIndex:uniq_source_direction" json:"direction"`
	CounterpartyType       string    `gorm:"size:32;index" json:"counterparty_type"`
	CounterpartyID         string    `gorm:"size:64;index" json:"counterparty_id"`
	CounterpartyName       string    `gorm:"size:255;index" json:"counterparty_name"`
	SourceDocType          string    `gorm:"size:64;index" json:"source_doc_type"`
	SourceDocID            string    `gorm:"size:64;index;uniqueIndex:uniq_source_direction" json:"source_doc_id"`
	SourceDocNo            string    `gorm:"size:64;index" json:"source_doc_no"`
	Currency               string    `gorm:"size:16" json:"currency"`
	AmountDueCents         int64     `json:"amount_due_cents"`
	AmountSettledCents     int64     `json:"amount_settled_cents"`
	AmountOutstandingCents int64     `json:"amount_outstanding_cents"`
	Status                 string    `gorm:"size:32;index" json:"status"`
	DueAt                  time.Time `gorm:"index" json:"due_at"`
	OccurredAt             time.Time `gorm:"index" json:"occurred_at"`
	LastSettledAt          time.Time `gorm:"index" json:"last_settled_at"`
	CreatedBy              string    `gorm:"size:64;index" json:"created_by"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

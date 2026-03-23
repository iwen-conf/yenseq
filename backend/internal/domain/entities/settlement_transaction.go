package entities

import "time"

type SettlementTransaction struct {
	ID             string     `gorm:"primaryKey;size:64" json:"id"`
	LedgerID       string     `gorm:"size:64;index;uniqueIndex:uniq_ledger_direction_idempotency" json:"ledger_id"`
	Direction      string     `gorm:"size:32;index;uniqueIndex:uniq_ledger_direction_idempotency" json:"direction"`
	IdempotencyKey *string    `gorm:"size:128;uniqueIndex:uniq_ledger_direction_idempotency" json:"idempotency_key,omitempty"`
	AmountCents    int64      `json:"amount_cents"`
	OccurredAt     time.Time  `gorm:"index" json:"occurred_at"`
	Remark         string     `gorm:"size:1024" json:"remark"`
	Attachments    StringList `gorm:"type:text" json:"attachments,omitempty"`
	CreatedBy      string     `gorm:"size:64;index" json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
}

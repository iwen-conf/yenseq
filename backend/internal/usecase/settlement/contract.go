package settlement

import (
	"context"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListLedgers(ctx context.Context, p ListLedgersParams) ([]entities.SettlementLedger, error)
	GetLedger(ctx context.Context, id string) (*entities.SettlementLedger, error)
	ListTransactions(ctx context.Context, p ListTransactionsParams) ([]entities.SettlementTransaction, error)
	RegisterReceipt(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error)
	RegisterPayment(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error)
	ListCounterpartySummary(ctx context.Context, p ListSummaryParams) ([]CounterpartySummary, error)
}

type ListLedgersParams struct {
	Direction        string
	Status           string
	CounterpartyName string
	Limit            int
}

type ListTransactionsParams struct {
	LedgerID string
	Limit    int
}

type RegisterTxParams struct {
	LedgerID       string
	AmountCents    int64
	OccurredAt     *time.Time
	Remark         string
	CreatedBy      string
	IdempotencyKey string
}

type RegisterTxResult struct {
	Ledger      *entities.SettlementLedger      `json:"ledger"`
	Transaction *entities.SettlementTransaction `json:"transaction"`
}

type ListSummaryParams struct {
	CounterpartyType string
	Keyword          string
	Limit            int
}

type CounterpartySummary struct {
	CounterpartyID         string `json:"counterparty_id"`
	CounterpartyName       string `json:"counterparty_name"`
	OpenLedgerCount        int64  `json:"open_ledger_count"`
	AmountDueCents         int64  `json:"amount_due_cents"`
	AmountSettledCents     int64  `json:"amount_settled_cents"`
	AmountOutstandingCents int64  `json:"amount_outstanding_cents"`
}

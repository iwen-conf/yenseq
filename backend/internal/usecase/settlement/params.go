package settlement

import "time"

type ListLedgersParams struct {
	Direction        string
	CounterpartyType string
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
	Attachments    []string
	CreatedBy      string
	ActorRole      string
	IdempotencyKey string
}

type ListSummaryParams struct {
	CounterpartyType string
	Keyword          string
	Limit            int
}

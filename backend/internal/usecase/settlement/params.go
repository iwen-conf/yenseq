package settlement

import "time"

import authdomain "cloudpsi-backend/internal/domain/auth"

type ListLedgersParams struct {
	Actor            *authdomain.ActorScope
	Direction        string
	CounterpartyType string
	Status           string
	CounterpartyName string
	Limit            int
}

type ListTransactionsParams struct {
	Actor    *authdomain.ActorScope
	LedgerID string
	Limit    int
}

type RegisterTxParams struct {
	Actor          *authdomain.ActorScope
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
	Actor            *authdomain.ActorScope
	CounterpartyType string
	Keyword          string
	Limit            int
}

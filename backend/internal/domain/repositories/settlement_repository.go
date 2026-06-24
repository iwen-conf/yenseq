package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Settlement interface {
	ListLedgers(ctx context.Context, filter SettlementLedgerFilter) ([]entities.SettlementLedger, error)
	GetLedger(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SettlementLedger, error)
	ListTransactions(ctx context.Context, filter SettlementTransactionFilter) ([]entities.SettlementTransaction, error)
	ListCounterpartySummary(ctx context.Context, filter SettlementSummaryFilter) ([]SettlementCounterpartySummary, error)
}

type SettlementLedgerFilter struct {
	Actor            *authdomain.ActorScope
	Direction        string
	CounterpartyType string
	Status           string
	CounterpartyName string
	Limit            int
}

type SettlementTransactionFilter struct {
	Actor    *authdomain.ActorScope
	LedgerID string
	Limit    int
}

type SettlementSummaryFilter struct {
	Actor            *authdomain.ActorScope
	CounterpartyType string
	Keyword          string
	Limit            int
}

type SettlementCounterpartySummary struct {
	CounterpartyID             string
	CounterpartyName           string
	OpenLedgerCount            int64
	ReceivableOpenLedgerCount  int64
	PayableOpenLedgerCount     int64
	AmountDueCents             int64
	AmountSettledCents         int64
	AmountOutstandingCents     int64
	ReceivableDueCents         int64
	ReceivableSettledCents     int64
	ReceivableOutstandingCents int64
	PayableDueCents            int64
	PayableSettledCents        int64
	PayableOutstandingCents    int64
	NetOutstandingCents        int64
}

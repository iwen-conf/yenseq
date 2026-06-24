package settlement

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListLedgers(ctx context.Context, p ListLedgersParams) ([]entities.SettlementLedger, error)
	GetLedger(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SettlementLedger, error)
	ListTransactions(ctx context.Context, p ListTransactionsParams) ([]entities.SettlementTransaction, error)
	RegisterReceipt(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error)
	RegisterPayment(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error)
	ListCounterpartySummary(ctx context.Context, p ListSummaryParams) ([]CounterpartySummary, error)
}

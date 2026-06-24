package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type SalesOutbound interface {
	Create(ctx context.Context, q Querier, doc *entities.SalesOutbound) error
	Update(ctx context.Context, q Querier, doc *entities.SalesOutbound) error
	UpdateLineCosts(ctx context.Context, q Querier, lineID string, unitCostCents, lineCostCents, lineGrossProfitCents int64) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SalesOutbound, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.SalesOutbound, error)
}

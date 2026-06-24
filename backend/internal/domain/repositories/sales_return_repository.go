package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type SalesReturn interface {
	Create(ctx context.Context, q Querier, doc *entities.SalesReturn) error
	Update(ctx context.Context, q Querier, doc *entities.SalesReturn) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SalesReturn, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.SalesReturn, error)
	ReturnedQtyForSourceLine(ctx context.Context, q Querier, sourceDocID, sourceLineID string) (int64, error)
}

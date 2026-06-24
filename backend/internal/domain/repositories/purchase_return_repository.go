package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type PurchaseReturn interface {
	Create(ctx context.Context, q Querier, doc *entities.PurchaseReturn) error
	Update(ctx context.Context, q Querier, doc *entities.PurchaseReturn) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.PurchaseReturn, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.PurchaseReturn, error)
	ReturnedQtyForSourceLine(ctx context.Context, q Querier, sourceDocID, sourceLineID string) (int64, error)
}

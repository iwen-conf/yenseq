package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type PurchaseInbound interface {
	Create(ctx context.Context, q Querier, doc *entities.PurchaseInbound) error
	Update(ctx context.Context, q Querier, doc *entities.PurchaseInbound) error
	GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.PurchaseInbound, error)
	ListRecent(ctx context.Context, limit int) ([]entities.PurchaseInbound, error)
}

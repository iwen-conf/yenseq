package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type AdHocPurchaseRepository interface {
	Create(ctx context.Context, doc *entities.AdHocPurchase) error
	Update(ctx context.Context, doc *entities.AdHocPurchase) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error)
}

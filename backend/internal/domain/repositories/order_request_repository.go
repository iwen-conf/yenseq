package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type OrderRequestRepository interface {
	Create(ctx context.Context, doc *entities.OrderRequest) error
	Update(ctx context.Context, doc *entities.OrderRequest) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error)
}

type StoreTransferRepository interface {
	Create(ctx context.Context, doc *entities.StoreTransfer) error
	Update(ctx context.Context, doc *entities.StoreTransfer) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StoreTransfer, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StoreTransfer, error)
}

type StockDamageRepository interface {
	Create(ctx context.Context, doc *entities.StockDamage) error
	Update(ctx context.Context, doc *entities.StockDamage) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StockDamage, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockDamage, error)
}

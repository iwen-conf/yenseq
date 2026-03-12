package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type ProductRepository interface {
	GetByID(ctx context.Context, id string) (*entities.Product, error)
	GetByName(ctx context.Context, name string) (*entities.Product, error)
	Create(ctx context.Context, p *entities.Product) error
}

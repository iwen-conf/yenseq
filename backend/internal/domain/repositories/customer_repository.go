package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Customer interface {
	List(ctx context.Context, limit int, keyword string) ([]entities.Customer, error)
	GetByID(ctx context.Context, id string) (*entities.Customer, error)
	GetByName(ctx context.Context, name string) (*entities.Customer, error)
	Create(ctx context.Context, c *entities.Customer) error
	Update(ctx context.Context, c *entities.Customer) error
	Delete(ctx context.Context, id string) (bool, error)
	CountReferences(ctx context.Context, id string) (int64, error)
}

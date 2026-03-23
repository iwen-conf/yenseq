package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type CustomerRepository interface {
	List(ctx context.Context, limit int, keyword string) ([]entities.Customer, error)
	GetByID(ctx context.Context, id string) (*entities.Customer, error)
	GetByName(ctx context.Context, name string) (*entities.Customer, error)
	Create(ctx context.Context, c *entities.Customer) error
	Update(ctx context.Context, c *entities.Customer) error
}

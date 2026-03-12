package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type SupplierRepository interface {
	GetByID(ctx context.Context, id string) (*entities.Supplier, error)
	GetByName(ctx context.Context, name string) (*entities.Supplier, error)
	Create(ctx context.Context, s *entities.Supplier) error
}

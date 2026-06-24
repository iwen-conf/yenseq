package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Supplier interface {
	List(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error)
	GetByID(ctx context.Context, id string) (*entities.Supplier, error)
	GetByName(ctx context.Context, name string) (*entities.Supplier, error)
	Create(ctx context.Context, s *entities.Supplier) error
	Update(ctx context.Context, s *entities.Supplier) error
	Delete(ctx context.Context, id string) (bool, error)
	CountReferences(ctx context.Context, id string) (int64, error)
}

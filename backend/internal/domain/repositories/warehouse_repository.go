package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type WarehouseRepository interface {
	List(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error)
	GetFirst(ctx context.Context) (*entities.Warehouse, error)
	GetByID(ctx context.Context, id string) (*entities.Warehouse, error)
	GetByName(ctx context.Context, name string) (*entities.Warehouse, error)
	Create(ctx context.Context, wh *entities.Warehouse) error
}

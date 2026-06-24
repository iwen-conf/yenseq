package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Product interface {
	List(ctx context.Context, limit int, keyword string) ([]entities.Product, error)
	GetByID(ctx context.Context, id string) (*entities.Product, error)
	GetByName(ctx context.Context, name string) (*entities.Product, error)
	GetBySKUCode(ctx context.Context, skuCode string) (*entities.Product, error)
	GetByBarcode(ctx context.Context, barcode string) (*entities.Product, error)
	CountByCategoryID(ctx context.Context, categoryID string) (int64, error)
	CountReferences(ctx context.Context, id string) (int64, error)
	Create(ctx context.Context, p *entities.Product) error
	Update(ctx context.Context, p *entities.Product) error
	Delete(ctx context.Context, id string) (bool, error)
}

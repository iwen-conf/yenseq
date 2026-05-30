package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type ProductCategoryRepository interface {
	List(ctx context.Context) ([]entities.ProductCategory, error)
	GetByID(ctx context.Context, id string) (*entities.ProductCategory, error)
	GetByName(ctx context.Context, name string) (*entities.ProductCategory, error)
	GetByParentAndCode(ctx context.Context, parentID *string, code string) (*entities.ProductCategory, error)
	ListChildren(ctx context.Context, parentID *string) ([]entities.ProductCategory, error)
	Create(ctx context.Context, category *entities.ProductCategory) error
	Update(ctx context.Context, category *entities.ProductCategory) error
	Delete(ctx context.Context, id string) error
	PeekNextSKU(ctx context.Context, categoryID string) (string, error)
	NextSKU(ctx context.Context, categoryID string) (string, error)
}

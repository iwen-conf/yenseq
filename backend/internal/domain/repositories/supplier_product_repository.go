package repositories

import (
	"context"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type SupplierProduct interface {
	ListBySupplier(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error)
	GetByID(ctx context.Context, id string) (*entities.SupplierProduct, error)
	GetBySupplierAndProduct(ctx context.Context, supplierID, productID string) (*entities.SupplierProduct, error)
	FindEffective(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error)
	Create(ctx context.Context, item *entities.SupplierProduct) error
	Update(ctx context.Context, item *entities.SupplierProduct) error
	Delete(ctx context.Context, id string) (bool, error)
	ClearPrimaryForProduct(ctx context.Context, productID, exceptID string) error
}

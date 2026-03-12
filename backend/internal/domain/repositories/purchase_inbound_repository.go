package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type PurchaseInboundRepository interface {
	Create(ctx context.Context, doc *entities.PurchaseInbound) error
	GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error)
	ListRecent(ctx context.Context, limit int) ([]entities.PurchaseInbound, error)
}

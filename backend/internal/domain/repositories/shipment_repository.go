package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type ShipmentRepository interface {
	Create(ctx context.Context, item *entities.Shipment) error
	Update(ctx context.Context, item *entities.Shipment) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error)
	GetByBiz(ctx context.Context, bizType, bizID string) (*entities.Shipment, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Shipment, error)
}

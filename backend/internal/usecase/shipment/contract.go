package shipment

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	PrepareOrderRequestApproval(ctx context.Context, documentID, actorID string) error
	PrepareStoreTransferApproval(ctx context.Context, documentID, actorID string) error
	Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Shipment, error)
	Allocate(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error)
	Ship(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error)
	Receive(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string) (*entities.Shipment, error)
}

type UpdateParams struct {
	Carrier    string
	TrackingNo string
	Remark     string
}

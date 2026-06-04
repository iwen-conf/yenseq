package purchaseinbound

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseInbound, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error)
	Get(ctx context.Context, id string) (*entities.PurchaseInbound, error)
	List(ctx context.Context, status string, limit int) ([]entities.PurchaseInbound, error)
}

package salesoutbound

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesOutbound, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.SalesOutbound, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error)
	Get(ctx context.Context, id string) (*entities.SalesOutbound, error)
	List(ctx context.Context, status string, limit int) ([]entities.SalesOutbound, error)
}

package stockcount

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockCount, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.StockCount, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error)
	Get(ctx context.Context, id string) (*entities.StockCount, error)
	List(ctx context.Context, status string, limit int) ([]entities.StockCount, error)
}

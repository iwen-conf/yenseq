package salesreturn

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesReturn, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.SalesReturn, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error)
	Get(ctx context.Context, id string) (*entities.SalesReturn, error)
	List(ctx context.Context, status string, limit int) ([]entities.SalesReturn, error)
}

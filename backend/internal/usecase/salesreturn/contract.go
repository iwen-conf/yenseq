package salesreturn

import (
	"context"
	"time"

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

type CreateDraftParams struct {
	CreatedBy   string
	SourceDocID string
	Remark      string
	OccurredAt  *time.Time
	Lines       []LineParam
}

type LineParam struct {
	SourceLineID string
	Qty          int64
}

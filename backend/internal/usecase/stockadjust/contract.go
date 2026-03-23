package stockadjust

import (
	"context"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockAdjust, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.StockAdjust, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error)
	Get(ctx context.Context, id string) (*entities.StockAdjust, error)
	List(ctx context.Context, status string, limit int) ([]entities.StockAdjust, error)
}

type CreateDraftParams struct {
	CreatedBy  string
	Reason     string
	Remark     string
	OccurredAt *time.Time
	Lines      []LineParam
}

type LineParam struct {
	ProductName string
	QtyDelta    int64
}

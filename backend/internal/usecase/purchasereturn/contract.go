package purchasereturn

import (
	"context"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseReturn, error)
	Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseReturn, error)
	Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error)
	Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error)
	Get(ctx context.Context, id string) (*entities.PurchaseReturn, error)
	List(ctx context.Context, status string, limit int) ([]entities.PurchaseReturn, error)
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

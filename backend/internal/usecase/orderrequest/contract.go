package orderrequest

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.OrderRequest, error)
	Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.OrderRequest, error)
	Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error)
	HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error
	HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error
}

type CreateParams struct {
	StoreID   string
	Remark    string
	CreatedBy string
	Items     []ItemParam
}

type ItemParam struct {
	ProductID      string
	Quantity       float64
	UnitPriceCents *int64
	Remark         string
}

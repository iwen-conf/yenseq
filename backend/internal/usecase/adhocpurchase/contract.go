package adhocpurchase

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.AdHocPurchase, error)
	Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.AdHocPurchase, error)
	Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error)
	HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error
	HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error
}

type CreateParams struct {
	StoreID   string
	Kind      string
	Reason    string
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

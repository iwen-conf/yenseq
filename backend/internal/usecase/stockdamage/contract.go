package stockdamage

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.StockDamage, error)
	Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.StockDamage, error)
	Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StockDamage, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockDamage, error)
	HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error
	HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error
}

type CreateParams struct {
	StoreID   string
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

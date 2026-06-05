package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type StockCount interface {
	Create(ctx context.Context, q Querier, doc *entities.StockCount) error
	Update(ctx context.Context, q Querier, doc *entities.StockCount) error
	UpdateLine(ctx context.Context, q Querier, line *entities.StockCountLine) error
	GetByID(ctx context.Context, id string) (*entities.StockCount, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockCount, error)
}

type StockAdjust interface {
	Create(ctx context.Context, q Querier, doc *entities.StockAdjust) error
	Update(ctx context.Context, q Querier, doc *entities.StockAdjust) error
	GetByID(ctx context.Context, id string) (*entities.StockAdjust, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockAdjust, error)
}

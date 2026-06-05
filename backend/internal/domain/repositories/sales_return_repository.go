package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type SalesReturn interface {
	Create(ctx context.Context, q Querier, doc *entities.SalesReturn) error
	Update(ctx context.Context, q Querier, doc *entities.SalesReturn) error
	GetByID(ctx context.Context, id string) (*entities.SalesReturn, error)
	List(ctx context.Context, status string, limit int) ([]entities.SalesReturn, error)
	ReturnedQtyForSourceLine(ctx context.Context, q Querier, sourceDocID, sourceLineID string) (int64, error)
}

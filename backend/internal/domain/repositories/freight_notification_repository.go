package repositories

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type FreightRecordRepository interface {
	Create(ctx context.Context, item *entities.FreightRecord) error
	Update(ctx context.Context, item *entities.FreightRecord) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error)
	List(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID, paymentStatus string, limit int) ([]entities.FreightRecord, error)
	Summarize(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error)
	FindOverdueUnpaidByCreator(ctx context.Context, actor *authdomain.ActorScope, userID string, createdBefore time.Time, limit int) ([]entities.FreightRecord, error)
}

type NotificationStateRepository interface {
	Get(ctx context.Context, userID, sourceType, sourceID string) (*entities.NotificationState, error)
	UpsertRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	UpsertDismiss(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	MarkAllRead(ctx context.Context, userID string, items []NotificationSourceRef, at time.Time) error
}

type NotificationSourceRef struct {
	SourceType string
	SourceID   string
}

package freightnotification

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	CreateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID string, p CreateFreightRecordParams) (*entities.FreightRecord, error)
	ListFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID, paymentStatus string, limit int) ([]entities.FreightRecord, error)
	GetFreightRecord(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error)
	UpdateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string, p UpdateFreightRecordParams) (*entities.FreightRecord, error)
	MarkFreightRecordPaid(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, bool, error)
	DeleteFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, error)
	GetFreightSummary(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error)
	SummarizeFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) ([]FreightSummaryRow, error)
	ListNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error)
	GetNotificationUnreadCount(ctx context.Context, actor *authdomain.ActorScope, userID string) (int64, error)
	MarkNotificationRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	DismissNotification(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	MarkAllNotificationsRead(ctx context.Context, actor *authdomain.ActorScope, userID string, at time.Time) error
}

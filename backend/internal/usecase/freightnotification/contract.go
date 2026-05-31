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
	UpdateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, id string, p UpdateFreightRecordParams) (*entities.FreightRecord, error)
	MarkFreightRecordPaid(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, bool, error)
	DeleteFreightRecord(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error)
	SummarizeFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) ([]FreightSummaryRow, error)
	ListNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error)
	GetNotificationUnreadCount(ctx context.Context, actor *authdomain.ActorScope, userID string) (int64, error)
	MarkNotificationRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	DismissNotification(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error
	MarkAllNotificationsRead(ctx context.Context, actor *authdomain.ActorScope, userID string, at time.Time) error
}

type CreateFreightRecordParams struct {
	BizType       string
	BizID         string
	Carrier       string
	TrackingNo    string
	AmountCents   int64
	Remark        string
	AttachmentURL string
}

type UpdateFreightRecordParams struct {
	Carrier       string
	TrackingNo    string
	AmountCents   int64
	Remark        string
	AttachmentURL string
}

type FreightSummaryRow struct {
	Key               string `json:"key"`
	BizType           string `json:"biz_type"`
	BizID             string `json:"biz_id"`
	Count             int64  `json:"count"`
	TotalAmountCents  int64  `json:"total_amount_cents"`
	UnpaidAmountCents int64  `json:"unpaid_amount_cents"`
}

type NotificationFeedItem struct {
	SourceType string             `json:"source_type"`
	SourceID   string             `json:"source_id"`
	Title      string             `json:"title"`
	Summary    string             `json:"summary"`
	BizRef     NotificationBizRef `json:"biz_ref"`
	Actor      NotificationActor  `json:"actor"`
	OccurredAt time.Time          `json:"occurred_at"`
	Read       bool               `json:"read"`
	Dismissed  bool               `json:"dismissed"`
	Meta       map[string]any     `json:"meta,omitempty"`
}

type NotificationBizRef struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type NotificationActor struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

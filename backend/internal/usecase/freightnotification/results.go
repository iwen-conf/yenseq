package freightnotification

import "time"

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

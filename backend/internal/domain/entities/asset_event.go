package entities

import "time"

type AssetEvent struct {
	ID          string     `gorm:"primaryKey;size:64" json:"id"`
	AssetID     string     `gorm:"size:64;index:idx_asset_events_asset_occured,priority:1" json:"asset_id"`
	EventType   string     `gorm:"size:32;index" json:"event_type"`
	FromStatus  *string    `gorm:"size:32" json:"from_status,omitempty"`
	ToStatus    string     `gorm:"size:32" json:"to_status"`
	ActorUserID string     `gorm:"size:36;index" json:"actor_user_id"`
	BizRefType  string     `gorm:"size:32" json:"biz_ref_type"`
	BizRefID    string     `gorm:"size:64" json:"biz_ref_id"`
	PayloadJSON JSONValue  `gorm:"type:jsonb" json:"payload_json"`
	OccurredAt  time.Time  `gorm:"index:idx_asset_events_asset_occured,priority:2" json:"occurred_at"`
}

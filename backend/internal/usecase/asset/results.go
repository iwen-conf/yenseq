package asset

import (
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type AssetListItem struct {
	Asset    entities.Asset    `json:"asset"`
	Category AssetCategoryView `json:"category"`
	Holder   AssetHolderView   `json:"holder"`
	Store    AssetStoreView    `json:"store"`
}

type AssetDetail struct {
	Asset  AssetListItem        `json:"asset"`
	Events []AssetEventTimeline `json:"events"`
}

type AssetCategoryView struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Name string `json:"name"`
}

type AssetHolderView struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type AssetStoreView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AssetEventTimeline struct {
	ID         string          `json:"id"`
	EventType  string          `json:"event_type"`
	FromStatus string          `json:"from_status,omitempty"`
	ToStatus   string          `json:"to_status"`
	Actor      AssetHolderView `json:"actor"`
	BizRefType string          `json:"biz_ref_type"`
	BizRefID   string          `json:"biz_ref_id"`
	OccurredAt time.Time       `json:"occurred_at"`
}

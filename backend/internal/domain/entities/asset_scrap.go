package entities

import "time"

type AssetScrap struct {
	ID                 string    `gorm:"primaryKey;size:64" json:"id"`
	No                 string    `gorm:"size:64;uniqueIndex" json:"no"`
	AssetID            string    `gorm:"size:64;index" json:"asset_id"`
	RequesterID        string    `gorm:"size:36;index" json:"requester_id"`
	OrgNodeID          string    `gorm:"size:64;index" json:"org_node_id"`
	Reason             string    `gorm:"size:2048" json:"reason"`
	ResidualValueCents int64     `json:"residual_value_cents"`
	EvidenceAttachments StringList `gorm:"type:text" json:"evidence_attachments,omitempty"`
	Status             string    `gorm:"size:32;index" json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

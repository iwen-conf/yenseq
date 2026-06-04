package entities

import "time"

type AssetRepair struct {
	ID                 string    `gorm:"primaryKey;size:64" json:"id"`
	No                 string    `gorm:"size:64;uniqueIndex" json:"no"`
	AssetID            string    `gorm:"size:64;index" json:"asset_id"`
	RequesterID        string    `gorm:"size:36;index" json:"requester_id"`
	OrgNodeID          string    `gorm:"size:64;index" json:"org_node_id"`
	Problem            string    `gorm:"size:2048" json:"problem"`
	Vendor             string    `gorm:"size:256" json:"vendor"`
	EstimatedCostCents int64     `json:"estimated_cost_cents"`
	ActualCostCents    int64     `json:"actual_cost_cents"`
	EvidenceAttachments StringList `gorm:"type:text" json:"evidence_attachments,omitempty"`
	Status             string    `gorm:"size:32;index" json:"status"`
	PriorAssetStatus   string    `gorm:"size:32" json:"prior_asset_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

package entities

import "time"

type AssetClaim struct {
	ID                 string     `gorm:"primaryKey;size:64" json:"id"`
	No                 string     `gorm:"size:64;uniqueIndex" json:"no"`
	AssetID            string     `gorm:"size:64;index" json:"asset_id"`
	RequesterID        string     `gorm:"size:36;index" json:"requester_id"`
	OrgNodeID          string     `gorm:"size:64;index" json:"org_node_id"`
	ExpectedReturnDate *time.Time `gorm:"type:date" json:"expected_return_date,omitempty"`
	Purpose            string     `gorm:"size:1024" json:"purpose"`
	EvidenceAttachments StringList `gorm:"type:text" json:"evidence_attachments,omitempty"`
	Status             string     `gorm:"size:32;index" json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

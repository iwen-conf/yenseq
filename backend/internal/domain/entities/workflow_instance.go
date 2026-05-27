package entities

import "time"

type WorkflowInstance struct {
	ID                 string     `gorm:"primaryKey;size:64" json:"id"`
	DefinitionID       string     `gorm:"size:64;index" json:"definition_id"`
	DefinitionCode     string     `gorm:"size:64;index" json:"definition_code"`
	DefinitionVersion  int        `json:"definition_version"`
	DefinitionSnapshot JSONValue  `gorm:"type:jsonb" json:"definition_snapshot"`
	BizType            string     `gorm:"size:64;index:idx_wf_inst_biz" json:"biz_type"`
	BizID              string     `gorm:"size:64;index:idx_wf_inst_biz" json:"biz_id"`
	BizOrgNodeID       string     `gorm:"size:64;index" json:"biz_org_node_id"`
	CurrentNode        string     `gorm:"size:64" json:"current_node"`
	Status             string     `gorm:"size:32;index:idx_wf_inst_status" json:"status"`
	ContextJSON        JSONValue  `gorm:"type:jsonb" json:"context_json"`
	StartedBy          string     `gorm:"size:36;index" json:"started_by"`
	StartedAt          time.Time  `json:"started_at"`
	FinishedAt         *time.Time `json:"finished_at,omitempty"`
}

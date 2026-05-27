package entities

import "time"

type WorkflowDefinition struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Code      string    `gorm:"size:64;index:idx_wf_def_code_version,unique" json:"code"`
	Version   int       `gorm:"index:idx_wf_def_code_version,unique" json:"version"`
	Name      string    `gorm:"size:128" json:"name"`
	BodyJSON  JSONValue `gorm:"type:jsonb" json:"body_json"`
	Status    string    `gorm:"size:32;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

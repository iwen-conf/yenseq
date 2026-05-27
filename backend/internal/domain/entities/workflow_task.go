package entities

import "time"

type WorkflowTask struct {
	ID              string     `gorm:"primaryKey;size:64" json:"id"`
	InstanceID      string     `gorm:"size:64;index:idx_wf_task_inst" json:"instance_id"`
	Node            string     `gorm:"size:64" json:"node"`
	AssigneeType    string     `gorm:"size:32" json:"assignee_type"`
	AssigneeRef     string     `gorm:"size:128" json:"assignee_ref"`
	CandidateUserID *string    `gorm:"size:36;index:idx_wf_task_candidate" json:"candidate_user_id,omitempty"`
	Status          string     `gorm:"size:32;index:idx_wf_task_candidate" json:"status"`
	Action          string     `gorm:"size:32" json:"action"`
	Comment         string     `gorm:"size:1024" json:"comment"`
	ActedBy         string     `gorm:"size:36" json:"acted_by"`
	ActedAt         *time.Time `json:"acted_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

package responses

import "time"

type WorkflowRouteDecisionResponse struct {
	When string `json:"when"`
	To   string `json:"to"`
}

type WorkflowNodeSummaryResponse struct {
	ID     string                          `json:"id"`
	Name   string                          `json:"name"`
	Next   string                          `json:"next,omitempty"`
	Routes []WorkflowRouteDecisionResponse `json:"routes,omitempty"`
}

type WorkflowDefinitionSummaryResponse struct {
	Code      string                        `json:"code"`
	Version   int                           `json:"version"`
	StartNode string                        `json:"start_node"`
	Nodes     []WorkflowNodeSummaryResponse `json:"nodes"`
}

type WorkflowCurrentNodeResponse struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

type WorkflowInstanceResponse struct {
	ID                string                            `json:"id"`
	DefinitionID      string                            `json:"definition_id"`
	DefinitionCode    string                            `json:"definition_code"`
	DefinitionVersion int                               `json:"definition_version"`
	Definition        WorkflowDefinitionSummaryResponse `json:"definition"`
	BizType           string                            `json:"biz_type"`
	BizID             string                            `json:"biz_id"`
	BizOrgNodeID      string                            `json:"biz_org_node_id"`
	CurrentNode       WorkflowCurrentNodeResponse       `json:"current_node"`
	Status            string                            `json:"status"`
	Context           map[string]any                    `json:"context"`
	StartedBy         string                            `json:"started_by"`
	StartedAt         time.Time                         `json:"started_at"`
	FinishedAt        *time.Time                        `json:"finished_at,omitempty"`
}

type WorkflowTaskHistoryItemResponse struct {
	ID              string     `json:"id"`
	InstanceID      string     `json:"instance_id"`
	Node            string     `json:"node"`
	NodeName        string     `json:"node_name,omitempty"`
	AssigneeType    string     `json:"assignee_type"`
	AssigneeRef     string     `json:"assignee_ref"`
	CandidateUserID string     `json:"candidate_user_id,omitempty"`
	Status          string     `json:"status"`
	Action          string     `json:"action,omitempty"`
	Comment         string     `json:"comment,omitempty"`
	ActedBy         string     `json:"acted_by,omitempty"`
	ActedAt         *time.Time `json:"acted_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type WorkflowTaskHistoryListResponse struct {
	Items []WorkflowTaskHistoryItemResponse `json:"items"`
}

type WorkflowTaskResponse struct {
	ID              string `json:"id"`
	InstanceID      string `json:"instance_id"`
	Node            string `json:"node"`
	Status          string `json:"status"`
	AssigneeType    string `json:"assignee_type"`
	AssigneeRef     string `json:"assignee_ref"`
	CandidateUserID string `json:"candidate_user_id,omitempty"`
}

type WorkflowTaskListResponse struct {
	Items []WorkflowTaskResponse `json:"items"`
}

package workflow

import "time"

type Definition struct {
	Code      string    `json:"code"`
	Version   int       `json:"version"`
	StartNode string    `json:"start_node"`
	Nodes     []NodeDef `json:"nodes"`
}

type NodeDef struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Assignee AssigneeDef     `json:"assignee"`
	Next     string          `json:"next"`
	Routes   []RouteDecision `json:"routes"`
}

type AssigneeDef struct {
	Type     string   `json:"type"`
	Role     string   `json:"role"`
	Roles    []string `json:"roles"`
	Scope    string   `json:"scope"`
	JoinMode string   `json:"join_mode"`
	UserID   string   `json:"user_id"`
	LevelsUp int      `json:"levels_up"`
}

type RouteDecision struct {
	When string `json:"when"`
	To   string `json:"to"`
}

type Instance struct {
	ID            string
	DefinitionID  string
	Definition    Definition
	Biz           BizRef
	CurrentNode   string
	Status        string
	ContextValues map[string]any
	StartedBy     string
}

type TaskView struct {
	ID              string
	InstanceID      string
	Node            string
	Status          string
	AssigneeType    string
	AssigneeRef     string
	CandidateUserID string
}

type InstanceView struct {
	ID                string
	DefinitionID      string
	DefinitionCode    string
	DefinitionVersion int
	Definition        Definition
	Biz               BizRef
	CurrentNode       string
	CurrentNodeName   string
	Status            string
	ContextValues     map[string]any
	StartedBy         string
	StartedAt         time.Time
	FinishedAt        *time.Time
}

type TaskHistoryItem struct {
	ID              string
	InstanceID      string
	Node            string
	NodeName        string
	AssigneeType    string
	AssigneeRef     string
	CandidateUserID string
	Status          string
	Action          string
	Comment         string
	ActedBy         string
	ActedAt         *time.Time
	CreatedAt       time.Time
}

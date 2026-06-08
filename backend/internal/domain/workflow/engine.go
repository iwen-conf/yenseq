package workflow

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Action string

const (
	ActionApprove Action = "approve"
	ActionReject  Action = "reject"
)

type BizRef struct {
	Type      string
	ID        string
	OrgNodeID string
}

type Engine interface {
	Start(ctx context.Context, code string, biz BizRef, ctxVars map[string]any, startedBy string) (*Instance, error)
	Act(ctx context.Context, taskID string, actor string, action Action, comment string) error
	Cancel(ctx context.Context, instanceID string, actor string, reason string) error
	ListDefinitions(ctx context.Context, code string) ([]entities.WorkflowDefinition, error)
	GetMyTasks(ctx context.Context, userID string, actor *authdomain.ActorScope) ([]TaskView, error)
	GetMyTask(ctx context.Context, taskID, userID string, actor *authdomain.ActorScope) (*TaskView, error)
	GetInstanceByBiz(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) (*InstanceView, error)
	ListInstanceTasks(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) ([]TaskHistoryItem, error)
}

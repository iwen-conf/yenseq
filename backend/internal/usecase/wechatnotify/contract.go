package wechatnotify

import (
	"context"
	"errors"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
)

var ErrTokenCacheMiss = errors.New("wechat token cache miss")

type Contract interface {
	NotifyWorkflowTasks(ctx context.Context, inst *workflowdomain.Instance, tasks []entities.WorkflowTask) error
	NotifyDocumentRejected(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error
}

type Sender interface {
	Enabled() bool
	SendSubscribeMessage(ctx context.Context, msg SubscribeMessage) error
}

type TokenCache interface {
	GetJSON(ctx context.Context, key string, dst any) error
	SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
}

type SubscribeMessage struct {
	ToUser           string
	TemplateID       string
	Page             string
	MiniprogramState string
	Lang             string
	Data             map[string]TemplateValue
}

type TemplateValue struct {
	Value string `json:"value"`
}

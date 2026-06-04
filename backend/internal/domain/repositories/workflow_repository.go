package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type WorkflowDefinition interface {
	Create(ctx context.Context, def *entities.WorkflowDefinition) error
	GetActiveByCode(ctx context.Context, code string) (*entities.WorkflowDefinition, error)
	GetByID(ctx context.Context, id string) (*entities.WorkflowDefinition, error)
	List(ctx context.Context, code string) ([]entities.WorkflowDefinition, error)
}

type WorkflowInstance interface {
	Create(ctx context.Context, inst *entities.WorkflowInstance) error
	Update(ctx context.Context, inst *entities.WorkflowInstance) error
	GetByID(ctx context.Context, id string) (*entities.WorkflowInstance, error)
	GetByBiz(ctx context.Context, bizType, bizID string) (*entities.WorkflowInstance, error)
}

type WorkflowTask interface {
	CreateBatch(ctx context.Context, tasks []entities.WorkflowTask) error
	Update(ctx context.Context, task *entities.WorkflowTask) error
	UpdateStatusesByNode(ctx context.Context, instanceID, node, fromStatus, toStatus string, excludeTaskID string) error
	ListPendingByCandidate(ctx context.Context, userID string) ([]entities.WorkflowTask, error)
	ListByInstance(ctx context.Context, instanceID string) ([]entities.WorkflowTask, error)
	GetByID(ctx context.Context, id string) (*entities.WorkflowTask, error)
}

type AuditChange interface {
	CreateBatch(ctx context.Context, items []entities.AuditChange) error
	ListByAuditID(ctx context.Context, auditID string) ([]entities.AuditChange, error)
}

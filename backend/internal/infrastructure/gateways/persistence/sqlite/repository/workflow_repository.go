package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type WorkflowDefinition struct {
	db *gorm.DB
}

func NewWorkflowDefinitionRepository(db *gorm.DB) repositories.WorkflowDefinition {
	return &WorkflowDefinition{db: db}
}

func (r *WorkflowDefinition) Create(ctx context.Context, def *entities.WorkflowDefinition) error {
	if def == nil {
		return errors.New("nil workflow definition")
	}
	return r.db.WithContext(ctx).Create(def).Error
}

func (r *WorkflowDefinition) GetActiveByCode(ctx context.Context, code string) (*entities.WorkflowDefinition, error) {
	var item entities.WorkflowDefinition
	err := r.db.WithContext(ctx).
		Where("code = ? AND status = ?", code, "active").
		Order("version desc").
		First(&item).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowDefinition) GetByID(ctx context.Context, id string) (*entities.WorkflowDefinition, error) {
	var item entities.WorkflowDefinition
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowDefinition) List(ctx context.Context, code string) ([]entities.WorkflowDefinition, error) {
	q := r.db.WithContext(ctx).Order("code asc, version desc")
	if code = strings.TrimSpace(code); code != "" {
		q = q.Where("code = ?", code)
	}
	var items []entities.WorkflowDefinition
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type WorkflowInstance struct {
	db *gorm.DB
}

func NewWorkflowInstanceRepository(db *gorm.DB) repositories.WorkflowInstance {
	return &WorkflowInstance{db: db}
}

func (r *WorkflowInstance) Create(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	return r.db.WithContext(ctx).Create(inst).Error
}

func (r *WorkflowInstance) Update(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	return r.db.WithContext(ctx).Save(inst).Error
}

func (r *WorkflowInstance) GetByID(ctx context.Context, id string) (*entities.WorkflowInstance, error) {
	var item entities.WorkflowInstance
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowInstance) GetByBiz(ctx context.Context, bizType, bizID string) (*entities.WorkflowInstance, error) {
	if strings.TrimSpace(bizType) == "" || strings.TrimSpace(bizID) == "" {
		return nil, nil
	}
	var item entities.WorkflowInstance
	if err := r.db.WithContext(ctx).First(&item, "biz_type = ? AND biz_id = ?", bizType, bizID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

type WorkflowTask struct {
	db *gorm.DB
}

func NewWorkflowTaskRepository(db *gorm.DB) repositories.WorkflowTask {
	return &WorkflowTask{db: db}
}

func (r *WorkflowTask) CreateBatch(ctx context.Context, tasks []entities.WorkflowTask) error {
	if len(tasks) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&tasks).Error
}

func (r *WorkflowTask) Update(ctx context.Context, task *entities.WorkflowTask) error {
	if task == nil {
		return errors.New("nil workflow task")
	}
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *WorkflowTask) UpdateStatusesByNode(ctx context.Context, instanceID, node, fromStatus, toStatus string, excludeTaskID string) error {
	q := r.db.WithContext(ctx).
		Model(&entities.WorkflowTask{}).
		Where("instance_id = ? AND node = ? AND status = ?", instanceID, node, fromStatus)
	if strings.TrimSpace(excludeTaskID) != "" {
		q = q.Where("id <> ?", excludeTaskID)
	}
	return q.Update("status", toStatus).Error
}

func (r *WorkflowTask) ListPendingByCandidate(ctx context.Context, userID string) ([]entities.WorkflowTask, error) {
	var items []entities.WorkflowTask
	if err := r.db.WithContext(ctx).
		Where("candidate_user_id = ? AND status = ?", userID, "pending").
		Order("created_at asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *WorkflowTask) ListByInstance(ctx context.Context, instanceID string) ([]entities.WorkflowTask, error) {
	var items []entities.WorkflowTask
	if err := r.db.WithContext(ctx).
		Where("instance_id = ?", instanceID).
		Order("created_at asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *WorkflowTask) GetByID(ctx context.Context, id string) (*entities.WorkflowTask, error) {
	var item entities.WorkflowTask
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

type AuditChange struct {
	db *gorm.DB
}

func NewAuditChangeRepository(db *gorm.DB) repositories.AuditChange {
	return &AuditChange{db: db}
}

func (r *AuditChange) CreateBatch(ctx context.Context, items []entities.AuditChange) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *AuditChange) ListByAuditID(ctx context.Context, auditID string) ([]entities.AuditChange, error) {
	var items []entities.AuditChange
	if err := r.db.WithContext(ctx).Where("audit_id = ?", auditID).Order("created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

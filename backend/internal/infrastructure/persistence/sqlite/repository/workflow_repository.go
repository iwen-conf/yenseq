package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type WorkflowDefinitionRepository struct {
	db *gorm.DB
}

func NewWorkflowDefinitionRepository(db *gorm.DB) repositories.WorkflowDefinitionRepository {
	return &WorkflowDefinitionRepository{db: db}
}

func (r *WorkflowDefinitionRepository) Create(ctx context.Context, def *entities.WorkflowDefinition) error {
	if def == nil {
		return errors.New("nil workflow definition")
	}
	return r.db.WithContext(ctx).Create(def).Error
}

func (r *WorkflowDefinitionRepository) GetActiveByCode(ctx context.Context, code string) (*entities.WorkflowDefinition, error) {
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

func (r *WorkflowDefinitionRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowDefinition, error) {
	var item entities.WorkflowDefinition
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowDefinitionRepository) List(ctx context.Context, code string) ([]entities.WorkflowDefinition, error) {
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

type WorkflowInstanceRepository struct {
	db *gorm.DB
}

func NewWorkflowInstanceRepository(db *gorm.DB) repositories.WorkflowInstanceRepository {
	return &WorkflowInstanceRepository{db: db}
}

func (r *WorkflowInstanceRepository) Create(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	return r.db.WithContext(ctx).Create(inst).Error
}

func (r *WorkflowInstanceRepository) Update(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	return r.db.WithContext(ctx).Save(inst).Error
}

func (r *WorkflowInstanceRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowInstance, error) {
	var item entities.WorkflowInstance
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowInstanceRepository) GetByBiz(ctx context.Context, bizType, bizID string) (*entities.WorkflowInstance, error) {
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

type WorkflowTaskRepository struct {
	db *gorm.DB
}

func NewWorkflowTaskRepository(db *gorm.DB) repositories.WorkflowTaskRepository {
	return &WorkflowTaskRepository{db: db}
}

func (r *WorkflowTaskRepository) CreateBatch(ctx context.Context, tasks []entities.WorkflowTask) error {
	if len(tasks) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&tasks).Error
}

func (r *WorkflowTaskRepository) Update(ctx context.Context, task *entities.WorkflowTask) error {
	if task == nil {
		return errors.New("nil workflow task")
	}
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *WorkflowTaskRepository) UpdateStatusesByNode(ctx context.Context, instanceID, node, fromStatus, toStatus string, excludeTaskID string) error {
	q := r.db.WithContext(ctx).
		Model(&entities.WorkflowTask{}).
		Where("instance_id = ? AND node = ? AND status = ?", instanceID, node, fromStatus)
	if strings.TrimSpace(excludeTaskID) != "" {
		q = q.Where("id <> ?", excludeTaskID)
	}
	return q.Update("status", toStatus).Error
}

func (r *WorkflowTaskRepository) ListPendingByCandidate(ctx context.Context, userID string) ([]entities.WorkflowTask, error) {
	var items []entities.WorkflowTask
	if err := r.db.WithContext(ctx).
		Where("candidate_user_id = ? AND status = ?", userID, "pending").
		Order("created_at asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *WorkflowTaskRepository) ListByInstance(ctx context.Context, instanceID string) ([]entities.WorkflowTask, error) {
	var items []entities.WorkflowTask
	if err := r.db.WithContext(ctx).
		Where("instance_id = ?", instanceID).
		Order("created_at asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *WorkflowTaskRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowTask, error) {
	var item entities.WorkflowTask
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

type AuditChangeRepository struct {
	db *gorm.DB
}

func NewAuditChangeRepository(db *gorm.DB) repositories.AuditChangeRepository {
	return &AuditChangeRepository{db: db}
}

func (r *AuditChangeRepository) CreateBatch(ctx context.Context, items []entities.AuditChange) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *AuditChangeRepository) ListByAuditID(ctx context.Context, auditID string) ([]entities.AuditChange, error) {
	var items []entities.AuditChange
	if err := r.db.WithContext(ctx).Where("audit_id = ?", auditID).Order("created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

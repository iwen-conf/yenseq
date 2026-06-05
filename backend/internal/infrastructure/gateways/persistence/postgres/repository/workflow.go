package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WorkflowDefinitionRepository struct {
	pool *pgxpool.Pool
}

func NewWorkflowDefinitionRepository(pool *pgxpool.Pool) repositories.WorkflowDefinition {
	return &WorkflowDefinitionRepository{pool: pool}
}

func (r *WorkflowDefinitionRepository) Create(ctx context.Context, def *entities.WorkflowDefinition) error {
	if def == nil {
		return errors.New("nil workflow definition")
	}
	bodyJSON, err := jsonValue(def.BodyJSON)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO workflow_definitions (id, code, version, name, body_json, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, def.ID, def.Code, def.Version, def.Name, bodyJSON, def.Status, def.CreatedAt)
	return err
}

func (r *WorkflowDefinitionRepository) GetActiveByCode(ctx context.Context, code string) (*entities.WorkflowDefinition, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var item entities.WorkflowDefinition
	if err := scanWorkflowDefinition(r.pool.QueryRow(ctx, workflowDefinitionSelectSQL()+`
		WHERE code = $1 AND status = $2
		ORDER BY version DESC
		LIMIT 1
	`, code, "active"), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowDefinitionRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowDefinition, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.WorkflowDefinition
	if err := scanWorkflowDefinition(r.pool.QueryRow(ctx, workflowDefinitionSelectSQL()+`
		WHERE id = $1
	`, id), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowDefinitionRepository) List(ctx context.Context, code string) ([]entities.WorkflowDefinition, error) {
	query := workflowDefinitionSelectSQL()
	args := make([]any, 0, 1)
	if code = strings.TrimSpace(code); code != "" {
		args = append(args, code)
		query += " WHERE code = $1"
	}
	query += " ORDER BY code ASC, version DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.WorkflowDefinition, 0)
	for rows.Next() {
		var item entities.WorkflowDefinition
		if err := scanWorkflowDefinition(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type WorkflowInstanceRepository struct {
	pool *pgxpool.Pool
}

func NewWorkflowInstanceRepository(pool *pgxpool.Pool) repositories.WorkflowInstance {
	return &WorkflowInstanceRepository{pool: pool}
}

func (r *WorkflowInstanceRepository) Create(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	definitionSnapshot, err := jsonValue(inst.DefinitionSnapshot)
	if err != nil {
		return err
	}
	contextJSON, err := jsonValue(inst.ContextJSON)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO workflow_instances (
			id, definition_id, definition_code, definition_version, definition_snapshot,
			biz_type, biz_id, biz_org_node_id, current_node, status, context_json,
			started_by, started_at, finished_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, inst.ID, inst.DefinitionID, inst.DefinitionCode, inst.DefinitionVersion, definitionSnapshot, inst.BizType, inst.BizID, inst.BizOrgNodeID, inst.CurrentNode, inst.Status, contextJSON, inst.StartedBy, inst.StartedAt, inst.FinishedAt)
	return err
}

func (r *WorkflowInstanceRepository) Update(ctx context.Context, inst *entities.WorkflowInstance) error {
	if inst == nil {
		return errors.New("nil workflow instance")
	}
	definitionSnapshot, err := jsonValue(inst.DefinitionSnapshot)
	if err != nil {
		return err
	}
	contextJSON, err := jsonValue(inst.ContextJSON)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE workflow_instances
		SET definition_id = $2,
		    definition_code = $3,
		    definition_version = $4,
		    definition_snapshot = $5,
		    biz_type = $6,
		    biz_id = $7,
		    biz_org_node_id = $8,
		    current_node = $9,
		    status = $10,
		    context_json = $11,
		    started_by = $12,
		    started_at = $13,
		    finished_at = $14
		WHERE id = $1
	`, inst.ID, inst.DefinitionID, inst.DefinitionCode, inst.DefinitionVersion, definitionSnapshot, inst.BizType, inst.BizID, inst.BizOrgNodeID, inst.CurrentNode, inst.Status, contextJSON, inst.StartedBy, inst.StartedAt, inst.FinishedAt)
	return err
}

func (r *WorkflowInstanceRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowInstance, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.WorkflowInstance
	if err := scanWorkflowInstance(r.pool.QueryRow(ctx, workflowInstanceSelectSQL()+`
		WHERE id = $1
	`, id), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowInstanceRepository) GetByBiz(ctx context.Context, bizType, bizID string) (*entities.WorkflowInstance, error) {
	bizType = strings.TrimSpace(bizType)
	bizID = strings.TrimSpace(bizID)
	if bizType == "" || bizID == "" {
		return nil, nil
	}
	var item entities.WorkflowInstance
	if err := scanWorkflowInstance(r.pool.QueryRow(ctx, workflowInstanceSelectSQL()+`
		WHERE biz_type = $1 AND biz_id = $2
	`, bizType, bizID), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

type WorkflowTaskRepository struct {
	pool *pgxpool.Pool
}

func NewWorkflowTaskRepository(pool *pgxpool.Pool) repositories.WorkflowTask {
	return &WorkflowTaskRepository{pool: pool}
}

func (r *WorkflowTaskRepository) CreateBatch(ctx context.Context, tasks []entities.WorkflowTask) error {
	if len(tasks) == 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for i := range tasks {
		task := &tasks[i]
		if _, err := tx.Exec(ctx, `
			INSERT INTO workflow_tasks (
				id, instance_id, node, assignee_type, assignee_ref, candidate_user_id,
				status, action, comment, acted_by, acted_at, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, task.ID, task.InstanceID, task.Node, task.AssigneeType, task.AssigneeRef, task.CandidateUserID, task.Status, task.Action, task.Comment, task.ActedBy, task.ActedAt, task.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *WorkflowTaskRepository) Update(ctx context.Context, task *entities.WorkflowTask) error {
	if task == nil {
		return errors.New("nil workflow task")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE workflow_tasks
		SET instance_id = $2,
		    node = $3,
		    assignee_type = $4,
		    assignee_ref = $5,
		    candidate_user_id = $6,
		    status = $7,
		    action = $8,
		    comment = $9,
		    acted_by = $10,
		    acted_at = $11,
		    created_at = $12
		WHERE id = $1
	`, task.ID, task.InstanceID, task.Node, task.AssigneeType, task.AssigneeRef, task.CandidateUserID, task.Status, task.Action, task.Comment, task.ActedBy, task.ActedAt, task.CreatedAt)
	return err
}

func (r *WorkflowTaskRepository) UpdateStatusesByNode(ctx context.Context, instanceID, node, fromStatus, toStatus string, excludeTaskID string) error {
	query := `
		UPDATE workflow_tasks
		SET status = $4
		WHERE instance_id = $1 AND node = $2 AND status = $3
	`
	args := []any{instanceID, node, fromStatus, toStatus}
	if excludeTaskID = strings.TrimSpace(excludeTaskID); excludeTaskID != "" {
		args = append(args, excludeTaskID)
		query += " AND id <> $" + itoa(len(args))
	}
	_, err := r.pool.Exec(ctx, query, args...)
	return err
}

func (r *WorkflowTaskRepository) ListPendingByCandidate(ctx context.Context, userID string) ([]entities.WorkflowTask, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return []entities.WorkflowTask{}, nil
	}
	return r.list(ctx, workflowTaskSelectSQL()+`
		WHERE candidate_user_id = $1 AND status = $2
		ORDER BY created_at ASC
	`, userID, "pending")
}

func (r *WorkflowTaskRepository) ListByInstance(ctx context.Context, instanceID string) ([]entities.WorkflowTask, error) {
	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return []entities.WorkflowTask{}, nil
	}
	return r.list(ctx, workflowTaskSelectSQL()+`
		WHERE instance_id = $1
		ORDER BY created_at ASC
	`, instanceID)
}

func (r *WorkflowTaskRepository) GetByID(ctx context.Context, id string) (*entities.WorkflowTask, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.WorkflowTask
	if err := scanWorkflowTask(r.pool.QueryRow(ctx, workflowTaskSelectSQL()+`
		WHERE id = $1
	`, id), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowTaskRepository) list(ctx context.Context, query string, args ...any) ([]entities.WorkflowTask, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.WorkflowTask, 0)
	for rows.Next() {
		var item entities.WorkflowTask
		if err := scanWorkflowTask(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func workflowDefinitionSelectSQL() string {
	return `
		SELECT id, code, version, name, body_json, status, created_at
		FROM workflow_definitions
	`
}

func workflowInstanceSelectSQL() string {
	return `
		SELECT id, definition_id, definition_code, definition_version, definition_snapshot,
		       biz_type, biz_id, biz_org_node_id, current_node, status, context_json,
		       started_by, started_at, finished_at
		FROM workflow_instances
	`
}

func workflowTaskSelectSQL() string {
	return `
		SELECT id, instance_id, node, assignee_type, assignee_ref, candidate_user_id,
		       status, action, comment, acted_by, acted_at, created_at
		FROM workflow_tasks
	`
}

func scanWorkflowDefinition(row repositories.Row, item *entities.WorkflowDefinition) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.Code,
		&item.Version,
		&item.Name,
		&item.BodyJSON,
		&item.Status,
		&item.CreatedAt,
	)
}

func scanWorkflowInstance(row repositories.Row, item *entities.WorkflowInstance) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.DefinitionID,
		&item.DefinitionCode,
		&item.DefinitionVersion,
		&item.DefinitionSnapshot,
		&item.BizType,
		&item.BizID,
		&item.BizOrgNodeID,
		&item.CurrentNode,
		&item.Status,
		&item.ContextJSON,
		&item.StartedBy,
		&item.StartedAt,
		&item.FinishedAt,
	)
}

func scanWorkflowTask(row repositories.Row, item *entities.WorkflowTask) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.InstanceID,
		&item.Node,
		&item.AssigneeType,
		&item.AssigneeRef,
		&item.CandidateUserID,
		&item.Status,
		&item.Action,
		&item.Comment,
		&item.ActedBy,
		&item.ActedAt,
		&item.CreatedAt,
	)
}

func jsonValue(value entities.JSONValue) (any, error) {
	raw, err := value.Value()
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return "{}", nil
	}
	return raw, nil
}

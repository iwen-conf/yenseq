package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	wechatnotify "cloudpsi-backend/internal/usecase/wechatnotify"
	"github.com/google/uuid"
)

type Service struct {
	defs        repositories.WorkflowDefinition
	instances   repositories.WorkflowInstance
	tasks       repositories.WorkflowTask
	orgs        repositories.OrgNode
	stores      repositories.Store
	memberships repositories.UserStoreMembership
	onApproved  func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error
	onRejected  func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error
	notifier    wechatnotify.Contract
}

func New(
	defs repositories.WorkflowDefinition,
	instances repositories.WorkflowInstance,
	tasks repositories.WorkflowTask,
	orgs repositories.OrgNode,
	stores repositories.Store,
	memberships repositories.UserStoreMembership,
) workflowdomain.Engine {
	// 1. 返回“workflow.New”的业务处理结果
	return &Service{
		defs:        defs,
		instances:   instances,
		tasks:       tasks,
		orgs:        orgs,
		stores:      stores,
		memberships: memberships,
	}
}

func (s *Service) WithCallbacks(
	onApproved func(context.Context, *entities.WorkflowInstance, string) error,
	onRejected func(context.Context, *entities.WorkflowInstance, string) error,
) *Service {
	// 1. 在“workflow.WithCallbacks”中计算并保存业务中间结果
	s.onApproved = onApproved
	// 2. 在“workflow.WithCallbacks”中计算并保存业务中间结果
	s.onRejected = onRejected
	// 3. 返回“workflow.WithCallbacks”的业务处理结果
	return s
}

func (s *Service) WithNotifier(notifier wechatnotify.Contract) *Service {
	// 1. 在“workflow.WithNotifier”中计算并保存业务中间结果
	s.notifier = notifier
	// 2. 返回“workflow.WithNotifier”的业务处理结果
	return s
}

func (s *Service) Start(ctx context.Context, code string, biz workflowdomain.BizRef, ctxVars map[string]any, startedBy string) (*workflowdomain.Instance, error) {
	// 1. 调用“errors.New”校验“workflow.Start”的业务前置条件或分支条件
	if s.defs == nil || s.instances == nil || s.tasks == nil {
		return nil, errors.New("workflow dependencies unavailable")
	}
	// 2. 调用“s.defs.GetActiveByCode”获取或更新“workflow.Start”的业务数据
	def, err := s.defs.GetActiveByCode(ctx, strings.TrimSpace(code))
	// 3. 在“workflow.Start”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“workflow.Start”的业务前置条件或分支条件
	if def == nil {
		return nil, errors.New("WORKFLOW_DEFINITION_NOT_FOUND")
	}
	// 5. 调用“parseDefinition”获取或更新“workflow.Start”的业务数据
	parsed, err := parseDefinition(def)
	// 6. 在“workflow.Start”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“s.instances.GetByBiz”校验“workflow.Start”的业务前置条件或分支条件
	if existed, err := s.instances.GetByBiz(ctx, biz.Type, biz.ID); err != nil {
		return nil, err
	} else if existed != nil && existed.Status == "running" {
		return nil, errors.New("WORKFLOW_INSTANCE_EXISTS")
	}
	// 8. 调用“UTC”获取或更新“workflow.Start”的业务数据
	now := time.Now().UTC()
	// 9. 调用“uuid.NewString”获取或更新“workflow.Start”的业务数据
	instEntity := &entities.WorkflowInstance{
		ID:                 uuid.NewString(),
		DefinitionID:       def.ID,
		DefinitionCode:     def.Code,
		DefinitionVersion:  def.Version,
		DefinitionSnapshot: def.BodyJSON,
		BizType:            strings.TrimSpace(biz.Type),
		BizID:              strings.TrimSpace(biz.ID),
		BizOrgNodeID:       strings.TrimSpace(biz.OrgNodeID),
		CurrentNode:        parsed.StartNode,
		Status:             "running",
		ContextJSON:        toJSONValue(ctxVars),
		StartedBy:          strings.TrimSpace(startedBy),
		StartedAt:          now,
	}
	// 10. 调用“s.instances.Create”校验“workflow.Start”的业务前置条件或分支条件
	if err := s.instances.Create(ctx, instEntity); err != nil {
		return nil, err
	}
	// 11. 调用“hydrateInstance”获取或更新“workflow.Start”的业务数据
	inst := hydrateInstance(instEntity, parsed)
	// 12. 调用“s.spawnNodeTasks”校验“workflow.Start”的业务前置条件或分支条件
	if err := s.spawnNodeTasks(ctx, inst, parsed.StartNode); err != nil {
		return nil, err
	}
	// 13. 返回“workflow.Start”的业务处理结果
	return inst, nil
}

func (s *Service) Act(ctx context.Context, taskID string, actor string, action workflowdomain.Action, comment string) error {
	// 1. 调用“s.tasks.GetByID”获取或更新“workflow.Act”的业务数据
	task, err := s.tasks.GetByID(ctx, strings.TrimSpace(taskID))
	// 2. 在“workflow.Act”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“workflow.Act”的业务前置条件或分支条件
	if task == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“workflow.Act”的业务前置条件或分支条件
	if task.Status != "pending" {
		return errors.New("INVALID_STATUS")
	}
	// 5. 调用“strings.TrimSpace”获取或更新“workflow.Act”的业务数据
	actor = strings.TrimSpace(actor)
	// 6. 调用“strings.TrimSpace”校验“workflow.Act”的业务前置条件或分支条件
	if actor == "" || task.CandidateUserID == nil || strings.TrimSpace(*task.CandidateUserID) != actor {
		return errors.New("FORBIDDEN")
	}
	// 7. 调用“s.instances.GetByID”获取或更新“workflow.Act”的业务数据
	instEntity, err := s.instances.GetByID(ctx, task.InstanceID)
	// 8. 在“workflow.Act”中校验业务分支条件
	if err != nil {
		return err
	}
	// 9. 调用“errors.New”校验“workflow.Act”的业务前置条件或分支条件
	if instEntity == nil {
		return errors.New("NOT_FOUND")
	}
	// 10. 调用“parseInstanceDefinition”获取或更新“workflow.Act”的业务数据
	parsed, err := parseInstanceDefinition(instEntity)
	// 11. 在“workflow.Act”中校验业务分支条件
	if err != nil {
		return err
	}
	// 12. 调用“UTC”获取或更新“workflow.Act”的业务数据
	now := time.Now().UTC()
	// 13. 调用“string”获取或更新“workflow.Act”的业务数据
	task.Action = string(action)
	// 14. 调用“strings.TrimSpace”获取或更新“workflow.Act”的业务数据
	task.Comment = strings.TrimSpace(comment)
	// 15. 在“workflow.Act”中计算并保存业务中间结果
	task.ActedBy = actor
	// 16. 在“workflow.Act”中计算并保存业务中间结果
	task.ActedAt = &now
	// 17. 调用“s.tasks.Update”获取或更新“workflow.Act”的业务数据
	switch action {
	case workflowdomain.ActionApprove:
		task.Status = "done"
		if err := s.tasks.Update(ctx, task); err != nil {
			return err
		}
		if err := s.tasks.UpdateStatusesByNode(ctx, task.InstanceID, task.Node, "pending", "superseded", task.ID); err != nil {
			return err
		}
		nextNode, complete, err := s.resolveNextNode(parsed, instEntity, task.Node)
		if err != nil {
			return err
		}
		if complete {
			instEntity.Status = "completed"
			instEntity.CurrentNode = "__end__"
			instEntity.FinishedAt = &now
			if err := s.instances.Update(ctx, instEntity); err != nil {
				return err
			}
			if s.onApproved != nil {
				return s.onApproved(ctx, instEntity, actor)
			}
			return nil
		}
		instEntity.CurrentNode = nextNode
		if err := s.instances.Update(ctx, instEntity); err != nil {
			return err
		}
		return s.spawnNodeTasks(ctx, hydrateInstance(instEntity, parsed), nextNode)
	case workflowdomain.ActionReject:
		task.Status = "done"
		if err := s.tasks.Update(ctx, task); err != nil {
			return err
		}
		if err := s.tasks.UpdateStatusesByNode(ctx, task.InstanceID, task.Node, "pending", "canceled", task.ID); err != nil {
			return err
		}
		instEntity.Status = "rejected"
		instEntity.CurrentNode = task.Node
		instEntity.FinishedAt = &now
		if err := s.instances.Update(ctx, instEntity); err != nil {
			return err
		}
		if s.onRejected != nil {
			return s.onRejected(ctx, instEntity, actor)
		}
		return nil
	default:
		return errors.New("INVALID_ACTION")
	}
}

func (s *Service) Cancel(ctx context.Context, instanceID string, actor string, reason string) error {
	// 1. 调用“s.instances.GetByID”获取或更新“workflow.Cancel”的业务数据
	inst, err := s.instances.GetByID(ctx, strings.TrimSpace(instanceID))
	// 2. 在“workflow.Cancel”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“workflow.Cancel”的业务前置条件或分支条件
	if inst == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“workflow.Cancel”的业务前置条件或分支条件
	if inst.Status != "running" {
		return errors.New("INVALID_STATUS")
	}
	// 5. 调用“UTC”获取或更新“workflow.Cancel”的业务数据
	now := time.Now().UTC()
	// 6. 在“workflow.Cancel”中计算并保存业务中间结果
	inst.Status = "canceled"
	// 7. 在“workflow.Cancel”中计算并保存业务中间结果
	inst.FinishedAt = &now
	// 8. 调用“s.instances.Update”校验“workflow.Cancel”的业务前置条件或分支条件
	if err := s.instances.Update(ctx, inst); err != nil {
		return err
	}
	// 9. 在“workflow.Cancel”中计算并保存业务中间结果
	_ = actor
	// 10. 在“workflow.Cancel”中计算并保存业务中间结果
	_ = reason
	// 11. 调用“s.tasks.UpdateStatusesByNode”生成并返回“workflow.Cancel”的业务处理结果
	return s.tasks.UpdateStatusesByNode(ctx, inst.ID, inst.CurrentNode, "pending", "canceled", "")
}

func (s *Service) ListDefinitions(ctx context.Context, code string) ([]entities.WorkflowDefinition, error) {
	// 1. 调用“errors.New”校验“workflow.ListDefinitions”的业务前置条件或分支条件
	if s.defs == nil {
		return nil, errors.New("workflow dependencies unavailable")
	}
	// 2. 调用“s.defs.List”生成并返回“workflow.ListDefinitions”的业务处理结果
	return s.defs.List(ctx, strings.TrimSpace(code))
}

func (s *Service) GetMyTasks(ctx context.Context, userID string, actor *authdomain.ActorScope) ([]workflowdomain.TaskView, error) {
	// 1. 调用“s.tasks.ListPendingByCandidate”获取或更新“workflow.GetMyTasks”的业务数据
	items, err := s.tasks.ListPendingByCandidate(ctx, strings.TrimSpace(userID))
	// 2. 在“workflow.GetMyTasks”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“make”获取或更新“workflow.GetMyTasks”的业务数据
	result := make([]workflowdomain.TaskView, 0, len(items))
	// 4. 调用“s.instances.GetByID”遍历并处理“workflow.GetMyTasks”的业务数据
	for _, item := range items {
		inst, err := s.instances.GetByID(ctx, item.InstanceID)
		if err != nil {
			return nil, err
		}
		if inst == nil || !canAccessInstance(actor, inst.BizOrgNodeID) {
			continue
		}
		result = append(result, buildTaskView(item))
	}
	// 5. 返回“workflow.GetMyTasks”的业务处理结果
	return result, nil
}

func (s *Service) GetMyTask(ctx context.Context, taskID, userID string, actor *authdomain.ActorScope) (*workflowdomain.TaskView, error) {
	// 1. 调用“s.tasks.GetByID”获取或更新“workflow.GetMyTask”的业务数据
	task, err := s.tasks.GetByID(ctx, strings.TrimSpace(taskID))
	// 2. 在“workflow.GetMyTask”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”校验“workflow.GetMyTask”的业务前置条件或分支条件
	if task == nil || task.Status != "pending" || strings.TrimSpace(userID) == "" || task.CandidateUserID == nil || strings.TrimSpace(*task.CandidateUserID) != strings.TrimSpace(userID) {
		return nil, nil
	}
	// 4. 调用“s.instances.GetByID”获取或更新“workflow.GetMyTask”的业务数据
	inst, err := s.instances.GetByID(ctx, task.InstanceID)
	// 5. 在“workflow.GetMyTask”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“canAccessInstance”校验“workflow.GetMyTask”的业务前置条件或分支条件
	if inst == nil || !canAccessInstance(actor, inst.BizOrgNodeID) {
		return nil, nil
	}
	// 7. 调用“buildTaskView”获取或更新“workflow.GetMyTask”的业务数据
	view := buildTaskView(*task)
	// 8. 返回“workflow.GetMyTask”的业务处理结果
	return &view, nil
}

func (s *Service) GetInstanceByBiz(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) (*workflowdomain.InstanceView, error) {
	// 1. 调用“s.loadScopedInstance”获取或更新“workflow.GetInstanceByBiz”的业务数据
	instEntity, parsed, err := s.loadScopedInstance(ctx, bizType, bizID, actor)
	// 2. 在“workflow.GetInstanceByBiz”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“workflow.GetInstanceByBiz”中校验业务分支条件
	if instEntity == nil {
		return nil, nil
	}
	// 4. 在“workflow.GetInstanceByBiz”中计算并保存业务中间结果
	currentNodeName := ""
	// 5. 调用“findNode”校验“workflow.GetInstanceByBiz”的业务前置条件或分支条件
	if node, ok := findNode(parsed, instEntity.CurrentNode); ok {
		currentNodeName = node.Name
	}
	// 6. 返回“workflow.GetInstanceByBiz”的业务处理结果
	return &workflowdomain.InstanceView{
		ID:                instEntity.ID,
		DefinitionID:      instEntity.DefinitionID,
		DefinitionCode:    instEntity.DefinitionCode,
		DefinitionVersion: instEntity.DefinitionVersion,
		Definition:        parsed,
		Biz: workflowdomain.BizRef{
			Type:      instEntity.BizType,
			ID:        instEntity.BizID,
			OrgNodeID: instEntity.BizOrgNodeID,
		},
		CurrentNode:     instEntity.CurrentNode,
		CurrentNodeName: currentNodeName,
		Status:          instEntity.Status,
		ContextValues:   map[string]any(instEntity.ContextJSON),
		StartedBy:       instEntity.StartedBy,
		StartedAt:       instEntity.StartedAt,
		FinishedAt:      instEntity.FinishedAt,
	}, nil
}

func (s *Service) ListInstanceTasks(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) ([]workflowdomain.TaskHistoryItem, error) {
	// 1. 调用“s.loadScopedInstance”获取或更新“workflow.ListInstanceTasks”的业务数据
	instEntity, parsed, err := s.loadScopedInstance(ctx, bizType, bizID, actor)
	// 2. 在“workflow.ListInstanceTasks”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“workflow.ListInstanceTasks”中校验业务分支条件
	if instEntity == nil {
		return []workflowdomain.TaskHistoryItem{}, nil
	}
	// 4. 调用“s.tasks.ListByInstance”获取或更新“workflow.ListInstanceTasks”的业务数据
	items, err := s.tasks.ListByInstance(ctx, instEntity.ID)
	// 5. 在“workflow.ListInstanceTasks”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“make”获取或更新“workflow.ListInstanceTasks”的业务数据
	result := make([]workflowdomain.TaskHistoryItem, 0, len(items))
	// 7. 调用“findNode”遍历并处理“workflow.ListInstanceTasks”的业务数据
	for _, item := range items {
		nodeName := ""
		if node, ok := findNode(parsed, item.Node); ok {
			nodeName = node.Name
		}
		result = append(result, workflowdomain.TaskHistoryItem{
			ID:              item.ID,
			InstanceID:      item.InstanceID,
			Node:            item.Node,
			NodeName:        nodeName,
			AssigneeType:    item.AssigneeType,
			AssigneeRef:     item.AssigneeRef,
			CandidateUserID: stringValue(item.CandidateUserID),
			Status:          item.Status,
			Action:          item.Action,
			Comment:         item.Comment,
			ActedBy:         item.ActedBy,
			ActedAt:         item.ActedAt,
			CreatedAt:       item.CreatedAt,
		})
	}
	// 8. 返回“workflow.ListInstanceTasks”的业务处理结果
	return result, nil
}

func (s *Service) spawnNodeTasks(ctx context.Context, inst *workflowdomain.Instance, nodeID string) error {
	// 1. 调用“findNode”获取或更新“workflow.spawnNodeTasks”的业务数据
	node, ok := findNode(inst.Definition, nodeID)
	// 2. 调用“errors.New”校验“workflow.spawnNodeTasks”的业务前置条件或分支条件
	if !ok {
		return errors.New("WORKFLOW_NODE_NOT_FOUND")
	}
	// 3. 调用“s.resolveCandidates”获取或更新“workflow.spawnNodeTasks”的业务数据
	candidates, assigneeRef, err := s.resolveCandidates(ctx, node, inst)
	// 4. 在“workflow.spawnNodeTasks”中校验业务分支条件
	if err != nil {
		return err
	}
	// 5. 调用“len”校验“workflow.spawnNodeTasks”的业务前置条件或分支条件
	if len(candidates) == 0 {
		return errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	// 6. 调用“UTC”获取或更新“workflow.spawnNodeTasks”的业务数据
	now := time.Now().UTC()
	// 7. 调用“make”获取或更新“workflow.spawnNodeTasks”的业务数据
	tasks := make([]entities.WorkflowTask, 0, len(candidates))
	// 8. 调用“append”遍历并处理“workflow.spawnNodeTasks”的业务数据
	for _, candidate := range candidates {
		candidateID := candidate
		tasks = append(tasks, entities.WorkflowTask{
			ID:              uuid.NewString(),
			InstanceID:      inst.ID,
			Node:            node.ID,
			AssigneeType:    node.Assignee.Type,
			AssigneeRef:     assigneeRef,
			CandidateUserID: &candidateID,
			Status:          "pending",
			CreatedAt:       now,
		})
	}
	// 9. 调用“s.tasks.CreateBatch”校验“workflow.spawnNodeTasks”的业务前置条件或分支条件
	if err := s.tasks.CreateBatch(ctx, tasks); err != nil {
		return err
	}
	// 10. 调用“s.notifier.NotifyWorkflowTasks”校验“workflow.spawnNodeTasks”的业务前置条件或分支条件
	if s.notifier != nil {
		if err := s.notifier.NotifyWorkflowTasks(ctx, inst, tasks); err != nil {
			log.Printf("wechat workflow task notification failed: instance=%s node=%s err=%v", inst.ID, nodeID, err)
		}
	}
	// 11. 返回“workflow.spawnNodeTasks”的业务处理结果
	return nil
}

func (s *Service) resolveCandidates(ctx context.Context, node workflowdomain.NodeDef, inst *workflowdomain.Instance) ([]string, string, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“workflow.resolveCandidates”的业务数据
	switch node.Assignee.Type {
	case "user_direct":
		userID := strings.TrimSpace(node.Assignee.UserID)
		if userID == "" {
			return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
		}
		return []string{userID}, "user:" + userID, nil
	case "org_superior":
		return s.resolveOrgSuperior(ctx, node, inst)
	default:
		return s.resolveRoleBased(ctx, node, inst)
	}
}

func (s *Service) resolveRoleBased(ctx context.Context, node workflowdomain.NodeDef, inst *workflowdomain.Instance) ([]string, string, error) {
	// 1. 调用“make”获取或更新“workflow.resolveRoleBased”的业务数据
	roles := make([]string, 0, 2)
	// 2. 调用“strings.TrimSpace”校验“workflow.resolveRoleBased”的业务前置条件或分支条件
	if role := strings.TrimSpace(node.Assignee.Role); role != "" {
		roles = append(roles, role)
	}
	// 3. 调用“strings.TrimSpace”遍历并处理“workflow.resolveRoleBased”的业务数据
	for _, role := range node.Assignee.Roles {
		if role = strings.TrimSpace(role); role != "" {
			roles = append(roles, role)
		}
	}
	// 4. 调用“len”校验“workflow.resolveRoleBased”的业务前置条件或分支条件
	if len(roles) == 0 {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	// 5. 调用“make”获取或更新“workflow.resolveRoleBased”的业务数据
	unique := make(map[string]struct{})
	// 6. 调用“make”获取或更新“workflow.resolveRoleBased”的业务数据
	candidates := make([]string, 0)
	// 7. 调用“strings.TrimSpace”遍历并处理“workflow.resolveRoleBased”的业务数据
	for _, role := range roles {
		scope := strings.TrimSpace(node.Assignee.Scope)
		if scope == "" {
			scope = "global"
		}
		list, err := s.memberships.ListByRole(ctx, role)
		if err != nil {
			return nil, "", err
		}
		for _, item := range list {
			if scope == "same_store" && item.OrgNodeID != inst.Biz.OrgNodeID {
				continue
			}
			if scope == "region" {
				ok, err := s.sameRegion(ctx, item.OrgNodeID, inst.Biz.OrgNodeID)
				if err != nil {
					return nil, "", err
				}
				if !ok {
					continue
				}
			}
			if _, exists := unique[item.UserID]; exists {
				continue
			}
			unique[item.UserID] = struct{}{}
			candidates = append(candidates, item.UserID)
		}
	}
	// 8. 调用“strings.Join”生成并返回“workflow.resolveRoleBased”的业务处理结果
	return candidates, "role:" + strings.Join(roles, ","), nil
}

func (s *Service) resolveOrgSuperior(ctx context.Context, node workflowdomain.NodeDef, inst *workflowdomain.Instance) ([]string, string, error) {
	// 1. 调用“errors.New”校验“workflow.resolveOrgSuperior”的业务前置条件或分支条件
	if s.orgs == nil || s.memberships == nil {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	// 2. 调用“s.orgs.GetByID”获取或更新“workflow.resolveOrgSuperior”的业务数据
	current, err := s.orgs.GetByID(ctx, inst.Biz.OrgNodeID)
	// 3. 在“workflow.resolveOrgSuperior”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 4. 调用“errors.New”校验“workflow.resolveOrgSuperior”的业务前置条件或分支条件
	if current == nil {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	// 5. 在“workflow.resolveOrgSuperior”中计算并保存业务中间结果
	levels := node.Assignee.LevelsUp
	// 6. 在“workflow.resolveOrgSuperior”中校验业务分支条件
	if levels <= 0 {
		levels = 1
	}
	// 7. 调用“strings.TrimSpace”遍历并处理“workflow.resolveOrgSuperior”的业务数据
	for levels > 0 && current.ParentID != nil && strings.TrimSpace(*current.ParentID) != "" {
		current, err = s.orgs.GetByID(ctx, *current.ParentID)
		if err != nil {
			return nil, "", err
		}
		if current == nil {
			return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
		}
		levels--
	}
	// 8. 调用“s.memberships.ListByOrgNodeID”获取或更新“workflow.resolveOrgSuperior”的业务数据
	list, err := s.memberships.ListByOrgNodeID(ctx, current.ID)
	// 9. 在“workflow.resolveOrgSuperior”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 10. 调用“strings.TrimSpace”获取或更新“workflow.resolveOrgSuperior”的业务数据
	role := strings.TrimSpace(node.Assignee.Role)
	// 11. 调用“make”获取或更新“workflow.resolveOrgSuperior”的业务数据
	candidates := make([]string, 0, len(list))
	// 12. 调用“make”获取或更新“workflow.resolveOrgSuperior”的业务数据
	seen := make(map[string]struct{})
	// 13. 调用“append”遍历并处理“workflow.resolveOrgSuperior”的业务数据
	for _, item := range list {
		if role != "" && item.Role != role {
			continue
		}
		if _, ok := seen[item.UserID]; ok {
			continue
		}
		seen[item.UserID] = struct{}{}
		candidates = append(candidates, item.UserID)
	}
	// 14. 返回“workflow.resolveOrgSuperior”的业务处理结果
	return candidates, "org_superior:" + current.ID, nil
}

func (s *Service) sameRegion(ctx context.Context, leftID, rightID string) (bool, error) {
	// 1. 在“workflow.sameRegion”中校验业务分支条件
	if leftID == "" || rightID == "" || s.orgs == nil {
		return false, nil
	}
	// 2. 调用“s.orgs.GetByID”获取或更新“workflow.sameRegion”的业务数据
	left, err := s.orgs.GetByID(ctx, leftID)
	// 3. 在“workflow.sameRegion”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 4. 调用“s.orgs.GetByID”获取或更新“workflow.sameRegion”的业务数据
	right, err := s.orgs.GetByID(ctx, rightID)
	// 5. 在“workflow.sameRegion”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 6. 在“workflow.sameRegion”中校验业务分支条件
	if left == nil || right == nil {
		return false, nil
	}
	// 7. 调用“regionRoot”生成并返回“workflow.sameRegion”的业务处理结果
	return regionRoot(left.Path) == regionRoot(right.Path), nil
}

func (s *Service) resolveNextNode(def workflowdomain.Definition, inst *entities.WorkflowInstance, nodeID string) (string, bool, error) {
	// 1. 调用“findNode”获取或更新“workflow.resolveNextNode”的业务数据
	node, ok := findNode(def, nodeID)
	// 2. 调用“errors.New”校验“workflow.resolveNextNode”的业务前置条件或分支条件
	if !ok {
		return "", false, errors.New("WORKFLOW_NODE_NOT_FOUND")
	}
	// 3. 调用“len”校验“workflow.resolveNextNode”的业务前置条件或分支条件
	if len(node.Routes) > 0 {
		ctxVars := map[string]any(inst.ContextJSON)
		for _, route := range node.Routes {
			matched, err := workflowdomain.EvaluateRoute(route.When, ctxVars)
			if err != nil {
				return "", false, err
			}
			if matched {
				if route.To == "__end__" {
					return "", true, nil
				}
				return route.To, false, nil
			}
		}
	}
	// 4. 调用“strings.TrimSpace”获取或更新“workflow.resolveNextNode”的业务数据
	next := strings.TrimSpace(node.Next)
	// 5. 在“workflow.resolveNextNode”中校验业务分支条件
	if next == "" || next == "__end__" {
		return "", true, nil
	}
	// 6. 返回“workflow.resolveNextNode”的业务处理结果
	return next, false, nil
}

func parseDefinition(def *entities.WorkflowDefinition) (workflowdomain.Definition, error) {
	// 1. 在“workflow.parseDefinition”中声明业务处理所需数据
	var parsed workflowdomain.Definition
	// 2. 调用“errors.New”校验“workflow.parseDefinition”的业务前置条件或分支条件
	if def == nil {
		return parsed, errors.New("WORKFLOW_DEFINITION_NOT_FOUND")
	}
	// 3. 调用“json.Marshal”获取或更新“workflow.parseDefinition”的业务数据
	raw, err := json.Marshal(def.BodyJSON)
	// 4. 在“workflow.parseDefinition”中校验业务分支条件
	if err != nil {
		return parsed, err
	}
	// 5. 调用“json.Unmarshal”校验“workflow.parseDefinition”的业务前置条件或分支条件
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return parsed, err
	}
	// 6. 在“workflow.parseDefinition”中校验业务分支条件
	if parsed.Code == "" {
		parsed.Code = def.Code
	}
	// 7. 在“workflow.parseDefinition”中校验业务分支条件
	if parsed.Version == 0 {
		parsed.Version = def.Version
	}
	// 8. 返回“workflow.parseDefinition”的业务处理结果
	return parsed, nil
}

func (s *Service) loadScopedInstance(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) (*entities.WorkflowInstance, workflowdomain.Definition, error) {
	// 1. 调用“s.instances.GetByBiz”获取或更新“workflow.loadScopedInstance”的业务数据
	instEntity, err := s.instances.GetByBiz(ctx, strings.TrimSpace(bizType), strings.TrimSpace(bizID))
	// 2. 在“workflow.loadScopedInstance”中校验业务分支条件
	if err != nil {
		return nil, workflowdomain.Definition{}, err
	}
	// 3. 调用“canAccessInstance”校验“workflow.loadScopedInstance”的业务前置条件或分支条件
	if instEntity == nil || !canAccessInstance(actor, instEntity.BizOrgNodeID) {
		return nil, workflowdomain.Definition{}, nil
	}
	// 4. 调用“parseInstanceDefinition”获取或更新“workflow.loadScopedInstance”的业务数据
	parsed, err := parseInstanceDefinition(instEntity)
	// 5. 在“workflow.loadScopedInstance”中校验业务分支条件
	if err != nil {
		return nil, workflowdomain.Definition{}, err
	}
	// 6. 返回“workflow.loadScopedInstance”的业务处理结果
	return instEntity, parsed, nil
}

func canAccessInstance(actor *authdomain.ActorScope, bizOrgNodeID string) bool {
	// 1. 在“workflow.canAccessInstance”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return true
	}
	// 2. 调用“strings.TrimSpace”获取或更新“workflow.canAccessInstance”的业务数据
	bizOrgNodeID = strings.TrimSpace(bizOrgNodeID)
	// 3. 调用“len”校验“workflow.canAccessInstance”的业务前置条件或分支条件
	if bizOrgNodeID == "" || len(actor.OrgNodeIDs) == 0 {
		return false
	}
	// 4. 调用“strings.TrimSpace”遍历并处理“workflow.canAccessInstance”的业务数据
	for _, id := range actor.OrgNodeIDs {
		if strings.TrimSpace(id) == bizOrgNodeID {
			return true
		}
	}
	// 5. 返回“workflow.canAccessInstance”的业务处理结果
	return false
}

func parseInstanceDefinition(inst *entities.WorkflowInstance) (workflowdomain.Definition, error) {
	// 1. 调用“json.Marshal”获取或更新“workflow.parseInstanceDefinition”的业务数据
	raw, err := json.Marshal(inst.DefinitionSnapshot)
	// 2. 在“workflow.parseInstanceDefinition”中校验业务分支条件
	if err != nil {
		return workflowdomain.Definition{}, err
	}
	// 3. 在“workflow.parseInstanceDefinition”中声明业务处理所需数据
	var parsed workflowdomain.Definition
	// 4. 调用“json.Unmarshal”校验“workflow.parseInstanceDefinition”的业务前置条件或分支条件
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return workflowdomain.Definition{}, err
	}
	// 5. 在“workflow.parseInstanceDefinition”中校验业务分支条件
	if parsed.Code == "" {
		parsed.Code = inst.DefinitionCode
	}
	// 6. 在“workflow.parseInstanceDefinition”中校验业务分支条件
	if parsed.Version == 0 {
		parsed.Version = inst.DefinitionVersion
	}
	// 7. 返回“workflow.parseInstanceDefinition”的业务处理结果
	return parsed, nil
}

func hydrateInstance(inst *entities.WorkflowInstance, def workflowdomain.Definition) *workflowdomain.Instance {
	// 1. 返回“workflow.hydrateInstance”的业务处理结果
	return &workflowdomain.Instance{
		ID:            inst.ID,
		DefinitionID:  inst.DefinitionID,
		Definition:    def,
		Biz:           workflowdomain.BizRef{Type: inst.BizType, ID: inst.BizID, OrgNodeID: inst.BizOrgNodeID},
		CurrentNode:   inst.CurrentNode,
		Status:        inst.Status,
		ContextValues: map[string]any(inst.ContextJSON),
		StartedBy:     inst.StartedBy,
	}
}

func toJSONValue(input map[string]any) entities.JSONValue {
	// 1. 在“workflow.toJSONValue”中校验业务分支条件
	if input == nil {
		return entities.JSONValue{}
	}
	// 2. 调用“make”获取或更新“workflow.toJSONValue”的业务数据
	out := make(entities.JSONValue, len(input))
	// 3. 在“workflow.toJSONValue”中遍历业务数据并逐项处理
	for key, value := range input {
		out[key] = value
	}
	// 4. 返回“workflow.toJSONValue”的业务处理结果
	return out
}

func findNode(def workflowdomain.Definition, id string) (workflowdomain.NodeDef, bool) {
	// 1. 在“workflow.findNode”中遍历业务数据并逐项处理
	for _, node := range def.Nodes {
		if node.ID == id {
			return node, true
		}
	}
	// 2. 返回“workflow.findNode”的业务处理结果
	return workflowdomain.NodeDef{}, false
}

func regionRoot(path string) string {
	// 1. 调用“strings.Split”获取或更新“workflow.regionRoot”的业务数据
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// 2. 调用“len”校验“workflow.regionRoot”的业务前置条件或分支条件
	if len(parts) >= 2 {
		return parts[0] + "/" + parts[1]
	}
	// 3. 调用“strings.Trim”生成并返回“workflow.regionRoot”的业务处理结果
	return strings.Trim(path, "/")
}

func stringValue(input *string) string {
	// 1. 在“workflow.stringValue”中校验业务分支条件
	if input == nil {
		return ""
	}
	// 2. 调用“strings.TrimSpace”生成并返回“workflow.stringValue”的业务处理结果
	return strings.TrimSpace(*input)
}

func buildTaskView(item entities.WorkflowTask) workflowdomain.TaskView {
	// 1. 调用“stringValue”生成并返回“workflow.buildTaskView”的业务处理结果
	return workflowdomain.TaskView{
		ID:              item.ID,
		InstanceID:      item.InstanceID,
		Node:            item.Node,
		Status:          item.Status,
		AssigneeType:    item.AssigneeType,
		AssigneeRef:     item.AssigneeRef,
		CandidateUserID: stringValue(item.CandidateUserID),
	}
}

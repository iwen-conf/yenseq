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
	s.onApproved = onApproved
	s.onRejected = onRejected
	return s
}

func (s *Service) WithNotifier(notifier wechatnotify.Contract) *Service {
	s.notifier = notifier
	return s
}

func (s *Service) Start(ctx context.Context, code string, biz workflowdomain.BizRef, ctxVars map[string]any, startedBy string) (*workflowdomain.Instance, error) {
	if s.defs == nil || s.instances == nil || s.tasks == nil {
		return nil, errors.New("workflow dependencies unavailable")
	}
	def, err := s.defs.GetActiveByCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return nil, err
	}
	if def == nil {
		return nil, errors.New("WORKFLOW_DEFINITION_NOT_FOUND")
	}
	parsed, err := parseDefinition(def)
	if err != nil {
		return nil, err
	}
	if existed, err := s.instances.GetByBiz(ctx, biz.Type, biz.ID); err != nil {
		return nil, err
	} else if existed != nil && existed.Status == "running" {
		return nil, errors.New("WORKFLOW_INSTANCE_EXISTS")
	}
	now := time.Now().UTC()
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
	if err := s.instances.Create(ctx, instEntity); err != nil {
		return nil, err
	}
	inst := hydrateInstance(instEntity, parsed)
	if err := s.spawnNodeTasks(ctx, inst, parsed.StartNode); err != nil {
		return nil, err
	}
	return inst, nil
}

func (s *Service) Act(ctx context.Context, taskID string, actor string, action workflowdomain.Action, comment string) error {
	task, err := s.tasks.GetByID(ctx, strings.TrimSpace(taskID))
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("NOT_FOUND")
	}
	if task.Status != "pending" {
		return errors.New("INVALID_STATUS")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" || task.CandidateUserID == nil || strings.TrimSpace(*task.CandidateUserID) != actor {
		return errors.New("FORBIDDEN")
	}
	instEntity, err := s.instances.GetByID(ctx, task.InstanceID)
	if err != nil {
		return err
	}
	if instEntity == nil {
		return errors.New("NOT_FOUND")
	}
	parsed, err := parseInstanceDefinition(instEntity)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	task.Action = string(action)
	task.Comment = strings.TrimSpace(comment)
	task.ActedBy = actor
	task.ActedAt = &now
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
	inst, err := s.instances.GetByID(ctx, strings.TrimSpace(instanceID))
	if err != nil {
		return err
	}
	if inst == nil {
		return errors.New("NOT_FOUND")
	}
	if inst.Status != "running" {
		return errors.New("INVALID_STATUS")
	}
	now := time.Now().UTC()
	inst.Status = "canceled"
	inst.FinishedAt = &now
	if err := s.instances.Update(ctx, inst); err != nil {
		return err
	}
	_ = actor
	_ = reason
	return s.tasks.UpdateStatusesByNode(ctx, inst.ID, inst.CurrentNode, "pending", "canceled", "")
}

func (s *Service) ListDefinitions(ctx context.Context, code string) ([]entities.WorkflowDefinition, error) {
	if s.defs == nil {
		return nil, errors.New("workflow dependencies unavailable")
	}
	return s.defs.List(ctx, strings.TrimSpace(code))
}

func (s *Service) GetMyTasks(ctx context.Context, userID string, actor *authdomain.ActorScope) ([]workflowdomain.TaskView, error) {
	items, err := s.tasks.ListPendingByCandidate(ctx, strings.TrimSpace(userID))
	if err != nil {
		return nil, err
	}
	result := make([]workflowdomain.TaskView, 0, len(items))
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
	return result, nil
}

func (s *Service) GetMyTask(ctx context.Context, taskID, userID string, actor *authdomain.ActorScope) (*workflowdomain.TaskView, error) {
	task, err := s.tasks.GetByID(ctx, strings.TrimSpace(taskID))
	if err != nil {
		return nil, err
	}
	if task == nil || task.Status != "pending" || strings.TrimSpace(userID) == "" || task.CandidateUserID == nil || strings.TrimSpace(*task.CandidateUserID) != strings.TrimSpace(userID) {
		return nil, nil
	}
	inst, err := s.instances.GetByID(ctx, task.InstanceID)
	if err != nil {
		return nil, err
	}
	if inst == nil || !canAccessInstance(actor, inst.BizOrgNodeID) {
		return nil, nil
	}
	view := buildTaskView(*task)
	return &view, nil
}

func (s *Service) GetInstanceByBiz(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) (*workflowdomain.InstanceView, error) {
	instEntity, parsed, err := s.loadScopedInstance(ctx, bizType, bizID, actor)
	if err != nil {
		return nil, err
	}
	if instEntity == nil {
		return nil, nil
	}
	currentNodeName := ""
	if node, ok := findNode(parsed, instEntity.CurrentNode); ok {
		currentNodeName = node.Name
	}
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
	instEntity, parsed, err := s.loadScopedInstance(ctx, bizType, bizID, actor)
	if err != nil {
		return nil, err
	}
	if instEntity == nil {
		return []workflowdomain.TaskHistoryItem{}, nil
	}
	items, err := s.tasks.ListByInstance(ctx, instEntity.ID)
	if err != nil {
		return nil, err
	}
	result := make([]workflowdomain.TaskHistoryItem, 0, len(items))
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
	return result, nil
}

func (s *Service) spawnNodeTasks(ctx context.Context, inst *workflowdomain.Instance, nodeID string) error {
	node, ok := findNode(inst.Definition, nodeID)
	if !ok {
		return errors.New("WORKFLOW_NODE_NOT_FOUND")
	}
	candidates, assigneeRef, err := s.resolveCandidates(ctx, node, inst)
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		return errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	now := time.Now().UTC()
	tasks := make([]entities.WorkflowTask, 0, len(candidates))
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
	if err := s.tasks.CreateBatch(ctx, tasks); err != nil {
		return err
	}
	if s.notifier != nil {
		if err := s.notifier.NotifyWorkflowTasks(ctx, inst, tasks); err != nil {
			log.Printf("wechat workflow task notification failed: instance=%s node=%s err=%v", inst.ID, nodeID, err)
		}
	}
	return nil
}

func (s *Service) resolveCandidates(ctx context.Context, node workflowdomain.NodeDef, inst *workflowdomain.Instance) ([]string, string, error) {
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
	roles := make([]string, 0, 2)
	if role := strings.TrimSpace(node.Assignee.Role); role != "" {
		roles = append(roles, role)
	}
	for _, role := range node.Assignee.Roles {
		if role = strings.TrimSpace(role); role != "" {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	unique := make(map[string]struct{})
	candidates := make([]string, 0)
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
	return candidates, "role:" + strings.Join(roles, ","), nil
}

func (s *Service) resolveOrgSuperior(ctx context.Context, node workflowdomain.NodeDef, inst *workflowdomain.Instance) ([]string, string, error) {
	if s.orgs == nil || s.memberships == nil {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	current, err := s.orgs.GetByID(ctx, inst.Biz.OrgNodeID)
	if err != nil {
		return nil, "", err
	}
	if current == nil {
		return nil, "", errors.New("WORKFLOW_ASSIGNEE_NOT_FOUND")
	}
	levels := node.Assignee.LevelsUp
	if levels <= 0 {
		levels = 1
	}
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
	list, err := s.memberships.ListByOrgNodeID(ctx, current.ID)
	if err != nil {
		return nil, "", err
	}
	role := strings.TrimSpace(node.Assignee.Role)
	candidates := make([]string, 0, len(list))
	seen := make(map[string]struct{})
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
	return candidates, "org_superior:" + current.ID, nil
}

func (s *Service) sameRegion(ctx context.Context, leftID, rightID string) (bool, error) {
	if leftID == "" || rightID == "" || s.orgs == nil {
		return false, nil
	}
	left, err := s.orgs.GetByID(ctx, leftID)
	if err != nil {
		return false, err
	}
	right, err := s.orgs.GetByID(ctx, rightID)
	if err != nil {
		return false, err
	}
	if left == nil || right == nil {
		return false, nil
	}
	return regionRoot(left.Path) == regionRoot(right.Path), nil
}

func (s *Service) resolveNextNode(def workflowdomain.Definition, inst *entities.WorkflowInstance, nodeID string) (string, bool, error) {
	node, ok := findNode(def, nodeID)
	if !ok {
		return "", false, errors.New("WORKFLOW_NODE_NOT_FOUND")
	}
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
	next := strings.TrimSpace(node.Next)
	if next == "" || next == "__end__" {
		return "", true, nil
	}
	return next, false, nil
}

func parseDefinition(def *entities.WorkflowDefinition) (workflowdomain.Definition, error) {
	var parsed workflowdomain.Definition
	if def == nil {
		return parsed, errors.New("WORKFLOW_DEFINITION_NOT_FOUND")
	}
	raw, err := json.Marshal(def.BodyJSON)
	if err != nil {
		return parsed, err
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return parsed, err
	}
	if parsed.Code == "" {
		parsed.Code = def.Code
	}
	if parsed.Version == 0 {
		parsed.Version = def.Version
	}
	return parsed, nil
}

func (s *Service) loadScopedInstance(ctx context.Context, bizType, bizID string, actor *authdomain.ActorScope) (*entities.WorkflowInstance, workflowdomain.Definition, error) {
	instEntity, err := s.instances.GetByBiz(ctx, strings.TrimSpace(bizType), strings.TrimSpace(bizID))
	if err != nil {
		return nil, workflowdomain.Definition{}, err
	}
	if instEntity == nil || !canAccessInstance(actor, instEntity.BizOrgNodeID) {
		return nil, workflowdomain.Definition{}, nil
	}
	parsed, err := parseInstanceDefinition(instEntity)
	if err != nil {
		return nil, workflowdomain.Definition{}, err
	}
	return instEntity, parsed, nil
}

func canAccessInstance(actor *authdomain.ActorScope, bizOrgNodeID string) bool {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return true
	}
	bizOrgNodeID = strings.TrimSpace(bizOrgNodeID)
	if bizOrgNodeID == "" || len(actor.OrgNodeIDs) == 0 {
		return false
	}
	for _, id := range actor.OrgNodeIDs {
		if strings.TrimSpace(id) == bizOrgNodeID {
			return true
		}
	}
	return false
}

func parseInstanceDefinition(inst *entities.WorkflowInstance) (workflowdomain.Definition, error) {
	raw, err := json.Marshal(inst.DefinitionSnapshot)
	if err != nil {
		return workflowdomain.Definition{}, err
	}
	var parsed workflowdomain.Definition
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return workflowdomain.Definition{}, err
	}
	if parsed.Code == "" {
		parsed.Code = inst.DefinitionCode
	}
	if parsed.Version == 0 {
		parsed.Version = inst.DefinitionVersion
	}
	return parsed, nil
}

func hydrateInstance(inst *entities.WorkflowInstance, def workflowdomain.Definition) *workflowdomain.Instance {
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
	if input == nil {
		return entities.JSONValue{}
	}
	out := make(entities.JSONValue, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func findNode(def workflowdomain.Definition, id string) (workflowdomain.NodeDef, bool) {
	for _, node := range def.Nodes {
		if node.ID == id {
			return node, true
		}
	}
	return workflowdomain.NodeDef{}, false
}

func regionRoot(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		return parts[0] + "/" + parts[1]
	}
	return strings.Trim(path, "/")
}

func stringValue(input *string) string {
	if input == nil {
		return ""
	}
	return strings.TrimSpace(*input)
}

func buildTaskView(item entities.WorkflowTask) workflowdomain.TaskView {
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

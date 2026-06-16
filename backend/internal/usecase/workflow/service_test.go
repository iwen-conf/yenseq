package workflow

import (
	"context"
	"fmt"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	sqliteinfra "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func openWorkflowTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := sqliteinfra.OpenDB(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqliteinfra.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func seedWorkflowFixtures(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now().UTC()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed create: %v", err)
		}
	}
	mustCreate(&entities.OrgNode{ID: "org_company", Kind: "company", Code: "company", Name: "Company", Path: "/company", Depth: 0, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_region", ParentID: stringPtr("org_company"), Kind: "region", Code: "region", Name: "Region", Path: "/company/region", Depth: 1, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_a", ParentID: stringPtr("org_region"), Kind: "store", Code: "store-a", Name: "Store A", Path: "/company/region/store-a", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_b", ParentID: stringPtr("org_region"), Kind: "store", Code: "store-b", Name: "Store B", Path: "/company/region/store-b", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_a", Status: "active", Timezone: "Asia/Shanghai", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_b", Status: "active", Timezone: "Asia/Shanghai", CreatedAt: now, UpdatedAt: now})
	for _, user := range []entities.User{
		{ID: "owner", Status: "active", Email: "owner@test.local", Nickname: "owner", Role: "owner", CreatedAt: now},
		{ID: "manager_a", Status: "active", Email: "manager_a@test.local", Nickname: "manager_a", Role: "store_manager", CreatedAt: now},
		{ID: "manager_b", Status: "active", Email: "manager_b@test.local", Nickname: "manager_b", Role: "store_manager", CreatedAt: now},
		{ID: "product", Status: "active", Email: "product@test.local", Nickname: "product", Role: "product_lead", CreatedAt: now},
		{ID: "operations", Status: "active", Email: "operations@test.local", Nickname: "operations", Role: "operations_lead", CreatedAt: now},
		{ID: "supply", Status: "active", Email: "supply@test.local", Nickname: "supply", Role: "supply_chain_lead", CreatedAt: now},
	} {
		item := user
		mustCreate(&item)
	}
	for _, link := range []entities.UserStoreMembership{
		{ID: uuid.NewString(), UserID: "manager_a", OrgNodeID: "org_store_a", Role: "store_manager", CreatedAt: now},
		{ID: uuid.NewString(), UserID: "manager_b", OrgNodeID: "org_store_b", Role: "store_manager", CreatedAt: now},
		{ID: uuid.NewString(), UserID: "owner", OrgNodeID: "org_company", Role: "owner", CreatedAt: now},
		{ID: uuid.NewString(), UserID: "product", OrgNodeID: "org_company", Role: "product_lead", CreatedAt: now},
		{ID: uuid.NewString(), UserID: "operations", OrgNodeID: "org_company", Role: "operations_lead", CreatedAt: now},
		{ID: uuid.NewString(), UserID: "supply", OrgNodeID: "org_company", Role: "supply_chain_lead", CreatedAt: now},
	} {
		item := link
		mustCreate(&item)
	}
	body := entities.JSONValue{
		"code":       "order_request",
		"version":    1,
		"start_node": "store_manager_review",
		"nodes": []map[string]any{
			{
				"id":       "store_manager_review",
				"name":     "店长初审",
				"assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"},
				"next":     "biz_review",
			},
			{
				"id":       "biz_review",
				"name":     "业务审",
				"assignee": map[string]any{"type": "role_based", "roles": []string{"product_lead", "operations_lead"}, "scope": "global", "join_mode": "or"},
				"routes": []map[string]any{
					{"when": "context.total_amount_cents > 1000000", "to": "owner_approve"},
					{"when": "default", "to": "supply_chain_execute"},
				},
			},
			{
				"id":       "owner_approve",
				"name":     "老板审",
				"assignee": map[string]any{"type": "role_based", "role": "owner", "scope": "global"},
				"next":     "supply_chain_execute",
			},
			{
				"id":       "supply_chain_execute",
				"name":     "执行",
				"assignee": map[string]any{"type": "role_based", "role": "supply_chain_lead", "scope": "global"},
				"next":     "__end__",
			},
		},
	}
	mustCreate(&entities.WorkflowDefinition{ID: "wf_order_request", Code: "order_request", Version: 1, Name: "Order Request", BodyJSON: body, Status: "active", CreatedAt: now})
}

func TestWorkflowORJoinApproveSupersedesPeers(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	inst, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_or",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 500000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	firstTasks, err := repo.NewWorkflowTaskRepository(db).ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list first tasks: %v", err)
	}
	if len(firstTasks) != 1 || *firstTasks[0].CandidateUserID != "manager_a" {
		t.Fatalf("unexpected first tasks: %+v", firstTasks)
	}
	if err := service.Act(context.Background(), firstTasks[0].ID, "manager_a", workflowdomain.ActionApprove, "ok"); err != nil {
		t.Fatalf("approve manager task: %v", err)
	}
	secondTasks, err := repo.NewWorkflowTaskRepository(db).ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list second tasks: %v", err)
	}
	var pendingBiz int
	var productTaskID, operationsTaskID string
	for _, task := range secondTasks {
		if task.Node == "biz_review" && task.Status == "pending" {
			pendingBiz++
			if task.CandidateUserID != nil && *task.CandidateUserID == "product" {
				productTaskID = task.ID
			}
			if task.CandidateUserID != nil && *task.CandidateUserID == "operations" {
				operationsTaskID = task.ID
			}
		}
	}
	if pendingBiz != 2 || productTaskID == "" || operationsTaskID == "" {
		t.Fatalf("unexpected biz review tasks: %+v", secondTasks)
	}
	if err := service.Act(context.Background(), productTaskID, "product", workflowdomain.ActionApprove, "approve"); err != nil {
		t.Fatalf("approve product task: %v", err)
	}
	finalTasks, err := repo.NewWorkflowTaskRepository(db).ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list final tasks: %v", err)
	}
	var superseded bool
	var supplyPending bool
	for _, task := range finalTasks {
		if task.ID == operationsTaskID && task.Status == "superseded" {
			superseded = true
		}
		if task.Node == "supply_chain_execute" && task.Status == "pending" && task.CandidateUserID != nil && *task.CandidateUserID == "supply" {
			supplyPending = true
		}
	}
	if !superseded || !supplyPending {
		t.Fatalf("unexpected post-approve tasks: %+v", finalTasks)
	}
}

func TestWorkflowConditionRouteEscalatesToOwner(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	inst, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_big",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 1500000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	tasksRepo := repo.NewWorkflowTaskRepository(db)
	initialTasks, _ := tasksRepo.ListByInstance(context.Background(), inst.ID)
	if err := service.Act(context.Background(), initialTasks[0].ID, "manager_a", workflowdomain.ActionApprove, "ok"); err != nil {
		t.Fatalf("approve manager task: %v", err)
	}
	bizTasks, _ := tasksRepo.ListByInstance(context.Background(), inst.ID)
	var productTaskID string
	for _, task := range bizTasks {
		if task.Node == "biz_review" && task.CandidateUserID != nil && *task.CandidateUserID == "product" {
			productTaskID = task.ID
		}
	}
	if productTaskID == "" {
		t.Fatalf("missing product task: %+v", bizTasks)
	}
	if err := service.Act(context.Background(), productTaskID, "product", workflowdomain.ActionApprove, "ok"); err != nil {
		t.Fatalf("approve biz task: %v", err)
	}
	allTasks, _ := tasksRepo.ListByInstance(context.Background(), inst.ID)
	var ownerPending bool
	for _, task := range allTasks {
		if task.Node == "owner_approve" && task.Status == "pending" && task.CandidateUserID != nil && *task.CandidateUserID == "owner" {
			ownerPending = true
		}
	}
	if !ownerPending {
		t.Fatalf("expected owner pending task, got %+v", allTasks)
	}
}

func TestWorkflowRejectRollsBackToRejected(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)
	rejected := false
	service.WithCallbacks(nil, func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
		rejected = inst.Status == "rejected" && actorID == "manager_a"
		return nil
	})

	inst, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_reject",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 500000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	tasks, _ := repo.NewWorkflowTaskRepository(db).ListByInstance(context.Background(), inst.ID)
	if err := service.Act(context.Background(), tasks[0].ID, "manager_a", workflowdomain.ActionReject, "reject"); err != nil {
		t.Fatalf("reject manager task: %v", err)
	}
	instEntity, err := repo.NewWorkflowInstanceRepository(db).GetByID(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("get instance: %v", err)
	}
	if instEntity == nil || instEntity.Status != "rejected" || !rejected {
		t.Fatalf("unexpected rejected state: inst=%+v callback=%v", instEntity, rejected)
	}
}

func TestWorkflowGetMyTasksRespectsScopeIsolation(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	instA, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_scope_a",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 1000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow A: %v", err)
	}
	instB, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_scope_b",
		OrgNodeID: "org_store_b",
	}, map[string]any{"total_amount_cents": 1000}, "clerk_b")
	if err != nil {
		t.Fatalf("start workflow B: %v", err)
	}
	_ = instA
	_ = instB

	scopeA, err := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).Resolve(context.Background(), "manager_a", "")
	if err != nil {
		t.Fatalf("resolve scope A: %v", err)
	}
	scopeB, err := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).Resolve(context.Background(), "manager_b", "")
	if err != nil {
		t.Fatalf("resolve scope B: %v", err)
	}
	if scopeA.Mode != authdomain.ScopeModeOrg || scopeB.Mode != authdomain.ScopeModeOrg {
		t.Fatalf("unexpected scope modes: A=%+v B=%+v", scopeA, scopeB)
	}

	tasksA, err := service.GetMyTasks(context.Background(), "manager_a", scopeA)
	if err != nil {
		t.Fatalf("get my tasks A: %v", err)
	}
	if len(tasksA) != 1 {
		t.Fatalf("expected one task for manager_a, got %+v", tasksA)
	}
	instRepo := repo.NewWorkflowInstanceRepository(db)
	inst, err := instRepo.GetByID(context.Background(), tasksA[0].InstanceID)
	if err != nil {
		t.Fatalf("get instance A: %v", err)
	}
	if inst == nil || inst.BizOrgNodeID != "org_store_a" {
		t.Fatalf("unexpected instance for manager_a: %+v", inst)
	}

	tasksB, err := service.GetMyTasks(context.Background(), "manager_b", scopeB)
	if err != nil {
		t.Fatalf("get my tasks B: %v", err)
	}
	if len(tasksB) != 1 {
		t.Fatalf("expected one task for manager_b, got %+v", tasksB)
	}
	inst, err = instRepo.GetByID(context.Background(), tasksB[0].InstanceID)
	if err != nil {
		t.Fatalf("get instance B: %v", err)
	}
	if inst == nil || inst.BizOrgNodeID != "org_store_b" {
		t.Fatalf("unexpected instance for manager_b: %+v", inst)
	}
}

func TestWorkflowGetMyTaskRespectsCandidateAndScope(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	inst, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_task_detail",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 1000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	tasks, err := repo.NewWorkflowTaskRepository(db).ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %+v", tasks)
	}

	resolver := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	scopeA, err := resolver.Resolve(context.Background(), "manager_a", "")
	if err != nil {
		t.Fatalf("resolve scope A: %v", err)
	}
	scopeB, err := resolver.Resolve(context.Background(), "manager_b", "")
	if err != nil {
		t.Fatalf("resolve scope B: %v", err)
	}

	visible, err := service.GetMyTask(context.Background(), tasks[0].ID, "manager_a", scopeA)
	if err != nil {
		t.Fatalf("get visible task: %v", err)
	}
	if visible == nil || visible.ID != tasks[0].ID || visible.CandidateUserID != "manager_a" {
		t.Fatalf("unexpected visible task: %+v", visible)
	}
	otherCandidate, err := service.GetMyTask(context.Background(), tasks[0].ID, "manager_b", scopeA)
	if err != nil {
		t.Fatalf("get other candidate task: %v", err)
	}
	if otherCandidate != nil {
		t.Fatalf("expected other candidate to be hidden, got %+v", otherCandidate)
	}
	hiddenScope, err := service.GetMyTask(context.Background(), tasks[0].ID, "manager_a", scopeB)
	if err != nil {
		t.Fatalf("get hidden scope task: %v", err)
	}
	if hiddenScope != nil {
		t.Fatalf("expected hidden scope task to be nil, got %+v", hiddenScope)
	}
}

func TestWorkflowGetInstanceByBizRespectsScopeIsolation(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	if _, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_visible_a",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 1000}, "clerk_a"); err != nil {
		t.Fatalf("start workflow A: %v", err)
	}
	if _, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_hidden_b",
		OrgNodeID: "org_store_b",
	}, map[string]any{"total_amount_cents": 1000}, "clerk_b"); err != nil {
		t.Fatalf("start workflow B: %v", err)
	}

	resolver := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	scopeA, err := resolver.Resolve(context.Background(), "manager_a", "")
	if err != nil {
		t.Fatalf("resolve scope A: %v", err)
	}

	visible, err := service.GetInstanceByBiz(context.Background(), "order_request", "doc_visible_a", scopeA)
	if err != nil {
		t.Fatalf("get visible instance: %v", err)
	}
	if visible == nil || visible.Biz.ID != "doc_visible_a" || visible.CurrentNodeName != "店长初审" {
		t.Fatalf("unexpected visible instance: %+v", visible)
	}

	hidden, err := service.GetInstanceByBiz(context.Background(), "order_request", "doc_hidden_b", scopeA)
	if err != nil {
		t.Fatalf("get hidden instance: %v", err)
	}
	if hidden != nil {
		t.Fatalf("expected hidden instance to be invisible, got %+v", hidden)
	}
}

func TestWorkflowListInstanceTasksIncludesSupersededAndScopesResults(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	service := New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	).(*Service)

	inst, err := service.Start(context.Background(), "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        "doc_history_a",
		OrgNodeID: "org_store_a",
	}, map[string]any{"total_amount_cents": 500000}, "clerk_a")
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	taskRepo := repo.NewWorkflowTaskRepository(db)
	firstTasks, err := taskRepo.ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list first tasks: %v", err)
	}
	if err := service.Act(context.Background(), firstTasks[0].ID, "manager_a", workflowdomain.ActionApprove, "manager ok"); err != nil {
		t.Fatalf("approve manager task: %v", err)
	}

	bizTasks, err := taskRepo.ListByInstance(context.Background(), inst.ID)
	if err != nil {
		t.Fatalf("list biz tasks: %v", err)
	}
	productTaskID := ""
	for _, task := range bizTasks {
		if task.Node == "biz_review" && task.CandidateUserID != nil && *task.CandidateUserID == "product" {
			productTaskID = task.ID
			break
		}
	}
	if productTaskID == "" {
		t.Fatalf("missing product task: %+v", bizTasks)
	}
	if err := service.Act(context.Background(), productTaskID, "product", workflowdomain.ActionApprove, "biz ok"); err != nil {
		t.Fatalf("approve product task: %v", err)
	}

	resolver := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	scopeA, err := resolver.Resolve(context.Background(), "manager_a", "")
	if err != nil {
		t.Fatalf("resolve scope A: %v", err)
	}
	scopeB, err := resolver.Resolve(context.Background(), "manager_b", "")
	if err != nil {
		t.Fatalf("resolve scope B: %v", err)
	}

	items, err := service.ListInstanceTasks(context.Background(), "order_request", "doc_history_a", scopeA)
	if err != nil {
		t.Fatalf("list visible history: %v", err)
	}
	if len(items) < 4 {
		t.Fatalf("expected full history, got %+v", items)
	}
	var sawSuperseded bool
	for _, item := range items {
		if item.Node == "biz_review" && item.CandidateUserID == "operations" && item.Status == "superseded" {
			sawSuperseded = true
		}
	}
	if !sawSuperseded {
		t.Fatalf("expected superseded OR-join peer in history, got %+v", items)
	}

	hiddenItems, err := service.ListInstanceTasks(context.Background(), "order_request", "doc_history_a", scopeB)
	if err != nil {
		t.Fatalf("list hidden history: %v", err)
	}
	if len(hiddenItems) != 0 {
		t.Fatalf("expected hidden history to be empty, got %+v", hiddenItems)
	}
}

func TestOrderRequestRepositoryRespectsStoreScope(t *testing.T) {
	t.Parallel()

	db := openWorkflowTestDB(t)
	seedWorkflowFixtures(t, db)
	now := time.Now().UTC()
	if err := db.Create(&entities.OrderRequest{
		ID:               "or_store_a",
		No:               "OR-A",
		StoreID:          "store_a",
		OrgNodeID:        "org_store_a",
		Status:           "submitted",
		TotalAmountCents: 1000,
		CreatedBy:        "manager_a",
		CreatedAt:        now,
		UpdatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed order request A: %v", err)
	}
	if err := db.Create(&entities.OrderRequest{
		ID:               "or_store_b",
		No:               "OR-B",
		StoreID:          "store_b",
		OrgNodeID:        "org_store_b",
		Status:           "submitted",
		TotalAmountCents: 1000,
		CreatedBy:        "manager_b",
		CreatedAt:        now,
		UpdatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed order request B: %v", err)
	}

	resolver := sqliteinfra.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	scopeA, err := resolver.Resolve(context.Background(), "manager_a", "")
	if err != nil {
		t.Fatalf("resolve scope A: %v", err)
	}
	scopeB, err := resolver.Resolve(context.Background(), "manager_b", "")
	if err != nil {
		t.Fatalf("resolve scope B: %v", err)
	}

	orderRepo := repo.NewOrderRequestRepository(db)
	itemsA, err := orderRepo.List(context.Background(), scopeA, "", 100)
	if err != nil {
		t.Fatalf("list scoped A: %v", err)
	}
	if len(itemsA) != 1 || itemsA[0].ID != "or_store_a" {
		t.Fatalf("unexpected scoped A items: %+v", itemsA)
	}
	itemsB, err := orderRepo.List(context.Background(), scopeB, "", 100)
	if err != nil {
		t.Fatalf("list scoped B: %v", err)
	}
	if len(itemsB) != 1 || itemsB[0].ID != "or_store_b" {
		t.Fatalf("unexpected scoped B items: %+v", itemsB)
	}
	doc, err := orderRepo.GetByID(context.Background(), scopeB, "or_store_a")
	if err != nil {
		t.Fatalf("get scoped B on A: %v", err)
	}
	if doc != nil {
		t.Fatalf("expected store B scope to hide store A order request, got %+v", doc)
	}
}

func stringPtr(value string) *string {
	return &value
}

package wechatnotify

import (
	"context"
	"testing"
	"time"

	"cloudpsi-backend/configs"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
)

type fakeSender struct {
	enabled bool
	sent    []SubscribeMessage
}

func (s *fakeSender) Enabled() bool {
	return s.enabled
}

func (s *fakeSender) SendSubscribeMessage(_ context.Context, msg SubscribeMessage) error {
	s.sent = append(s.sent, msg)
	return nil
}

type fakeUserRepo struct {
	users map[string]*entities.User
}

type fakeIdentityRepo struct {
	byUserProvider map[string]*entities.UserIdentityBinding
}

func (r *fakeIdentityRepo) Create(context.Context, *entities.UserIdentityBinding) error {
	return nil
}

func (r *fakeIdentityRepo) GetByProviderSubject(context.Context, string, string) (*entities.UserIdentityBinding, error) {
	return nil, nil
}

func (r *fakeIdentityRepo) GetByUserProvider(_ context.Context, userID, provider string) (*entities.UserIdentityBinding, error) {
	return r.byUserProvider[userID+":"+provider], nil
}

func (r *fakeUserRepo) Create(context.Context, *entities.User) error { return nil }
func (r *fakeUserRepo) Count(context.Context) (int64, error)         { return 0, nil }
func (r *fakeUserRepo) List(context.Context, int, string) ([]entities.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) GetByID(_ context.Context, id string) (*entities.User, error) {
	return r.users[id], nil
}
func (r *fakeUserRepo) GetByEmail(context.Context, string) (*entities.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) GetByOIDCSubject(context.Context, string) (*entities.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) Update(context.Context, *entities.User) error       { return nil }
func (r *fakeUserRepo) UpdateRole(context.Context, string, string) error   { return nil }
func (r *fakeUserRepo) UpdateStatus(context.Context, string, string) error { return nil }
func (r *fakeUserRepo) UpdatePassword(context.Context, string, string) error {
	return nil
}

type fakeOrderRequestRepo struct {
	docs map[string]*entities.OrderRequest
}

func (r *fakeOrderRequestRepo) Create(context.Context, *entities.OrderRequest) error {
	return nil
}
func (r *fakeOrderRequestRepo) Update(context.Context, *entities.OrderRequest) error {
	return nil
}
func (r *fakeOrderRequestRepo) GetByID(_ context.Context, _ *authdomain.ActorScope, id string) (*entities.OrderRequest, error) {
	return r.docs[id], nil
}
func (r *fakeOrderRequestRepo) List(context.Context, *authdomain.ActorScope, string, int) ([]entities.OrderRequest, error) {
	return nil, nil
}

type fakeWorkflowTaskRepo struct {
	tasks []entities.WorkflowTask
}

func (r *fakeWorkflowTaskRepo) CreateBatch(context.Context, []entities.WorkflowTask) error {
	return nil
}
func (r *fakeWorkflowTaskRepo) Update(context.Context, *entities.WorkflowTask) error {
	return nil
}
func (r *fakeWorkflowTaskRepo) UpdateStatusesByNode(context.Context, string, string, string, string, string) error {
	return nil
}
func (r *fakeWorkflowTaskRepo) ListPendingByCandidate(context.Context, string) ([]entities.WorkflowTask, error) {
	return nil, nil
}
func (r *fakeWorkflowTaskRepo) ListByInstance(context.Context, string) ([]entities.WorkflowTask, error) {
	return r.tasks, nil
}
func (r *fakeWorkflowTaskRepo) GetByID(context.Context, string) (*entities.WorkflowTask, error) {
	return nil, nil
}

func TestNotifyWorkflowTasksSendsOnlyToWechatUsers(t *testing.T) {
	subject := "wechat:openid-manager"
	sender := &fakeSender{enabled: true}
	service := NewWithSender(
		sender,
		configs.MiniappConfig{WorkflowSubscribeTemplateID: "tpl-workflow"},
		&fakeUserRepo{users: map[string]*entities.User{
			"manager": {ID: "manager", Status: "active", Nickname: "店长", AuthProvider: "wechat", OIDCSubject: &subject},
			"web":     {ID: "web", Status: "active", Nickname: "Web", AuthProvider: "password"},
			"clerk":   {ID: "clerk", Status: "active", Nickname: "店员"},
		}},
		nil,
		&fakeOrderRequestRepo{docs: map[string]*entities.OrderRequest{
			"or-1": {ID: "or-1", No: "OR-1", CreatedBy: "clerk"},
		}},
		nil, nil, nil, nil, nil, nil,
		&fakeWorkflowTaskRepo{},
	)

	now := time.Date(2026, 6, 9, 10, 30, 0, 0, time.UTC)
	manager := "manager"
	web := "web"
	err := service.NotifyWorkflowTasks(context.Background(), &workflowdomain.Instance{
		ID:        "inst-1",
		Biz:       workflowdomain.BizRef{Type: "order_request", ID: "or-1"},
		StartedBy: "clerk",
	}, []entities.WorkflowTask{
		{ID: "task-manager", Node: "store_manager_review", CandidateUserID: &manager, CreatedAt: now},
		{ID: "task-web", Node: "store_manager_review", CandidateUserID: &web, CreatedAt: now},
	})
	if err != nil {
		t.Fatalf("notify workflow tasks: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("expected one message, got %+v", sender.sent)
	}
	msg := sender.sent[0]
	if msg.ToUser != "openid-manager" || msg.TemplateID != "tpl-workflow" {
		t.Fatalf("unexpected recipient/template: %+v", msg)
	}
	if msg.Page != "packages/workflow/detail/index?id=task-manager" {
		t.Fatalf("unexpected page %q", msg.Page)
	}
	if msg.Data["thing1"].Value != "店长审批" || msg.Data["thing2"].Value != "订货单 OR-1" || msg.Data["thing3"].Value != "店员" {
		t.Fatalf("unexpected template data: %+v", msg.Data)
	}
}

func TestNotifyWorkflowTasksUsesWechatBindingForOfficialAccount(t *testing.T) {
	sender := &fakeSender{enabled: true}
	service := NewWithSender(
		sender,
		configs.MiniappConfig{WorkflowSubscribeTemplateID: "tpl-workflow"},
		&fakeUserRepo{users: map[string]*entities.User{
			"manager": {ID: "manager", Status: "active", Nickname: "店长", AuthProvider: "local"},
			"clerk":   {ID: "clerk", Status: "active", Nickname: "店员"},
		}},
		&fakeIdentityRepo{byUserProvider: map[string]*entities.UserIdentityBinding{
			"manager:wechat": {UserID: "manager", Provider: "wechat", Subject: "openid-bound-manager"},
		}},
		&fakeOrderRequestRepo{docs: map[string]*entities.OrderRequest{
			"or-1": {ID: "or-1", No: "OR-1", CreatedBy: "clerk"},
		}},
		nil, nil, nil, nil, nil, nil,
		&fakeWorkflowTaskRepo{},
	)

	now := time.Date(2026, 6, 9, 10, 30, 0, 0, time.UTC)
	manager := "manager"
	err := service.NotifyWorkflowTasks(context.Background(), &workflowdomain.Instance{
		ID:        "inst-1",
		Biz:       workflowdomain.BizRef{Type: "order_request", ID: "or-1"},
		StartedBy: "clerk",
	}, []entities.WorkflowTask{
		{ID: "task-manager", Node: "store_manager_review", CandidateUserID: &manager, CreatedAt: now},
	})
	if err != nil {
		t.Fatalf("notify workflow tasks: %v", err)
	}
	if len(sender.sent) != 1 || sender.sent[0].ToUser != "openid-bound-manager" {
		t.Fatalf("expected bound openid recipient, got %+v", sender.sent)
	}
}

func TestNotifyDocumentRejectedSendsToDocumentCreatorWithComment(t *testing.T) {
	subject := "wechat:openid-clerk"
	sender := &fakeSender{enabled: true}
	service := NewWithSender(
		sender,
		configs.MiniappConfig{RejectedSubscribeTemplateID: "tpl-rejected"},
		&fakeUserRepo{users: map[string]*entities.User{
			"clerk":   {ID: "clerk", Status: "active", Nickname: "店员", AuthProvider: "wechat", OIDCSubject: &subject},
			"manager": {ID: "manager", Status: "active", Nickname: "店长"},
		}},
		nil,
		&fakeOrderRequestRepo{docs: map[string]*entities.OrderRequest{
			"or-1": {ID: "or-1", No: "OR-1", CreatedBy: "clerk"},
		}},
		nil, nil, nil, nil, nil, nil,
		&fakeWorkflowTaskRepo{tasks: []entities.WorkflowTask{
			{ID: "task-1", Status: "done", Action: "reject", Comment: "库存不足，请修改数量"},
		}},
	)

	finishedAt := time.Date(2026, 6, 9, 11, 0, 0, 0, time.UTC)
	err := service.NotifyDocumentRejected(context.Background(), &entities.WorkflowInstance{
		ID:         "inst-1",
		BizType:    "order_request",
		BizID:      "or-1",
		FinishedAt: &finishedAt,
	}, "manager")
	if err != nil {
		t.Fatalf("notify rejected: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("expected one message, got %+v", sender.sent)
	}
	msg := sender.sent[0]
	if msg.ToUser != "openid-clerk" || msg.TemplateID != "tpl-rejected" {
		t.Fatalf("unexpected recipient/template: %+v", msg)
	}
	if msg.Page != "packages/order/detail/index?id=or-1" {
		t.Fatalf("unexpected page %q", msg.Page)
	}
	if msg.Data["thing2"].Value != "店长" || msg.Data["thing3"].Value != "库存不足，请修改数量" {
		t.Fatalf("unexpected template data: %+v", msg.Data)
	}
}

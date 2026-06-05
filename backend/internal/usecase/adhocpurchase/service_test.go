package adhocpurchase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

type serviceFixture struct {
	*Service
	db *gorm.DB
}

func newServiceWithWorkflow(t *testing.T, inbound piService.Contract) (*serviceFixture, context.Context) {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	audit := sqlitepersist.NewGormQuerier(db)
	engine := workflow.New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	svc := New(
		audit,
		repo.NewAdHocPurchaseRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
		inbound,
	).(*Service)
	svc.WithWorkflowEngine(engine)
	return &serviceFixture{Service: svc, db: db}, context.Background()
}

func TestAdHocPurchaseCreateRequiresReason(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		Kind:      kindPurchase,
		Reason:    "   ",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "REASON_REQUIRED" {
		t.Fatalf("want REASON_REQUIRED, got %v", err)
	}
}

func TestAdHocPurchaseCreateRejectsInvalidKind(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		Kind:      "other",
		Reason:    "urgent",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "INVALID_KIND" {
		t.Fatalf("want INVALID_KIND, got %v", err)
	}
}

func TestAdHocPurchaseCreateHappyPath(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Kind:      kindPurchase,
		Reason:    "urgent replenishment",
		CreatedBy: supplychaintest.UserManagerA,
		Items: []ItemParam{
			{ProductID: supplychaintest.ProductAlphaID, Quantity: 2},
			{ProductID: supplychaintest.ProductBetaID, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.Status != statusSubmitted || doc.StoreID != supplychaintest.StoreAID || doc.Kind != kindPurchase {
		t.Fatalf("unexpected doc: %+v", doc)
	}
	if doc.TotalAmountCents != 4000 {
		t.Fatalf("want total 4000, got %d", doc.TotalAmountCents)
	}
	if !strings.HasPrefix(doc.No, "AP-") {
		t.Fatalf("doc no should start with AP-, got %q", doc.No)
	}
}

func TestAdHocPurchaseCreateResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-ad-hoc-purchase.pdf?name=adhoc.pdf"

	doc, err := svc.Create(ctx, actor, CreateParams{
		Kind:                kindPurchase,
		Reason:              "urgent replenishment",
		CreatedBy:           supplychaintest.UserManagerA,
		EvidenceAttachments: []string{" " + attachmentURL + " ", attachmentURL},
		Items: []ItemParam{
			{ProductCode: "SKU-ALPHA", Quantity: 1},
			{ProductCode: "BAR-BETA", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(doc.Items) != 2 || doc.Items[0].ProductID != supplychaintest.ProductAlphaID || doc.Items[1].ProductID != supplychaintest.ProductBetaID {
		t.Fatalf("unexpected resolved items: %+v", doc.Items)
	}
	if len(doc.EvidenceAttachments) != 1 || doc.EvidenceAttachments[0] != attachmentURL {
		t.Fatalf("unexpected evidence attachments: %+v", doc.EvidenceAttachments)
	}
}

func TestAdHocPurchaseCreateAllowsSupplyChainLead(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserSupply,
		BaseRole: "supply_chain_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		StoreID:   supplychaintest.StoreAID,
		Kind:      kindPurchase,
		Reason:    "urgent replenishment",
		CreatedBy: supplychaintest.UserSupply,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.StoreID != supplychaintest.StoreAID || doc.Kind != kindPurchase {
		t.Fatalf("unexpected doc: %+v", doc)
	}
}

func TestAdHocPurchaseCreateRejectsProductLead(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserProduct,
		BaseRole: "product_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		StoreID:   supplychaintest.StoreAID,
		Kind:      kindPurchase,
		Reason:    "urgent replenishment",
		CreatedBy: supplychaintest.UserProduct,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
}

func TestAdHocPurchaseScopeIsolation(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	now := time.Now().UTC()
	docs := []*entities.AdHocPurchase{
		{ID: "ap_a", No: "AP-A", StoreID: supplychaintest.StoreAID, OrgNodeID: supplychaintest.OrgStoreAID, Kind: kindPurchase, Status: statusSubmitted, Reason: "urgent", CreatedBy: supplychaintest.UserManagerA, CreatedAt: now, UpdatedAt: now},
		{ID: "ap_b", No: "AP-B", StoreID: supplychaintest.StoreBID, OrgNodeID: supplychaintest.OrgStoreBID, Kind: kindRegistration, Status: statusSubmitted, Reason: "register", CreatedBy: supplychaintest.UserManagerB, CreatedAt: now, UpdatedAt: now},
	}
	for _, d := range docs {
		if err := svc.db.Create(d).Error; err != nil {
			t.Fatalf("seed %s: %v", d.ID, err)
		}
	}
	actorB := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerB,
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreBID},
	}
	items, err := svc.List(ctx, actorB, "", 100)
	if err != nil {
		t.Fatalf("list B: %v", err)
	}
	if len(items) != 1 || items[0].ID != "ap_b" {
		t.Fatalf("expected only ap_b for manager_b, got %+v", items)
	}
	got, err := svc.Get(ctx, actorB, "ap_a")
	if err != nil {
		t.Fatalf("get foreign: %v", err)
	}
	if got != nil {
		t.Fatalf("manager_b should not see ap_a, got %+v", got)
	}
}

type fakeInbound struct {
	createCalled  int
	submitCalled  int
	approveCalled int
	lastLines     []piService.LineParam
	lastCreatedBy string
	lastSubmitID  string
	lastApproveID string
}

func (f *fakeInbound) CreateDraft(ctx context.Context, p piService.CreateDraftParams) (*entities.PurchaseInbound, error) {
	f.createCalled++
	f.lastLines = p.Lines
	f.lastCreatedBy = p.CreatedBy
	return &entities.PurchaseInbound{ID: "pi_doc", No: "PI-1", Status: "draft"}, nil
}

func (f *fakeInbound) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	f.submitCalled++
	f.lastSubmitID = documentID
	return &entities.PurchaseInbound{ID: documentID, No: "PI-1", Status: "submitted"}, nil
}

func (f *fakeInbound) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	f.approveCalled++
	f.lastApproveID = documentID
	return &entities.PurchaseInbound{ID: documentID, No: "PI-1", Status: "approved"}, nil
}

func (f *fakeInbound) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	return nil, errors.New("not used")
}

func (f *fakeInbound) Get(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	return nil, nil
}

func (f *fakeInbound) List(ctx context.Context, status string, limit int) ([]entities.PurchaseInbound, error) {
	return nil, nil
}

func TestAdHocPurchaseHandleWorkflowApprovedPurchaseDrivesInbound(t *testing.T) {
	inbound := &fakeInbound{}
	svc, ctx := newServiceWithWorkflow(t, inbound)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Kind:      kindPurchase,
		Reason:    "urgent replenishment",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 4}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if inbound.createCalled != 1 || inbound.submitCalled != 1 || inbound.approveCalled != 1 {
		t.Fatalf("inbound calls = create:%d submit:%d approve:%d", inbound.createCalled, inbound.submitCalled, inbound.approveCalled)
	}
	if len(inbound.lastLines) != 1 || inbound.lastLines[0].Qty != 4 || inbound.lastLines[0].UnitPriceCents != 1000 {
		t.Fatalf("unexpected inbound lines: %+v", inbound.lastLines)
	}
	got, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Status != statusApproved {
		t.Fatalf("want approved, got %+v", got)
	}
}

func TestAdHocPurchaseHandleWorkflowApprovedRegistrationIsRecordOnly(t *testing.T) {
	inbound := &fakeInbound{}
	svc, ctx := newServiceWithWorkflow(t, inbound)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Kind:      kindRegistration,
		Reason:    "register received items",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var before int64
	if err := svc.db.Model(&entities.StockMovement{}).Count(&before).Error; err != nil {
		t.Fatalf("count before: %v", err)
	}
	if err := svc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("approve: %v", err)
	}
	var after int64
	if err := svc.db.Model(&entities.StockMovement{}).Count(&after).Error; err != nil {
		t.Fatalf("count after: %v", err)
	}
	if inbound.createCalled != 0 || inbound.submitCalled != 0 || inbound.approveCalled != 0 {
		t.Fatalf("registration should not drive inbound, got create:%d submit:%d approve:%d", inbound.createCalled, inbound.submitCalled, inbound.approveCalled)
	}
	if after != before {
		t.Fatalf("registration should not write stock movement, before=%d after=%d", before, after)
	}
}

func TestAdHocPurchaseHandleWorkflowRejectedRollsBackToDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Kind:      kindPurchase,
		Reason:    "urgent replenishment",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowRejected(ctx, doc.ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("reject: %v", err)
	}
	got, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Status != statusDraft {
		t.Fatalf("want draft, got %+v", got)
	}
}

func TestAdHocPurchaseResubmitRestartsWorkflow(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	now := time.Now().UTC()
	doc := &entities.AdHocPurchase{
		ID:               "ap_draft",
		No:               "AP-DRAFT",
		StoreID:          supplychaintest.StoreAID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Kind:             kindPurchase,
		Status:           statusDraft,
		TotalAmountCents: 1000,
		Reason:           "urgent replenishment",
		CreatedBy:        supplychaintest.UserManagerA,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := svc.db.Create(doc).Error; err != nil {
		t.Fatalf("seed draft: %v", err)
	}
	out, err := svc.Resubmit(ctx, actor, doc.ID, supplychaintest.UserManagerA)
	if err != nil {
		t.Fatalf("resubmit: %v", err)
	}
	if out.Status != statusSubmitted {
		t.Fatalf("want submitted, got %q", out.Status)
	}
	instRepo := repo.NewWorkflowInstanceRepository(svc.db)
	inst, err := instRepo.GetByBiz(ctx, "ad_hoc_purchase", doc.ID)
	if err != nil {
		t.Fatalf("get inst: %v", err)
	}
	if inst == nil || inst.Status != "running" {
		t.Fatalf("expected running workflow after resubmit, got %+v", inst)
	}
}

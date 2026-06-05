package orderrequest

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
	shipService "cloudpsi-backend/internal/usecase/shipment"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

// ---- pickScopedStore: pure function, doesn't need a DB. ----

func TestPickScopedStore(t *testing.T) {
	cases := []struct {
		name      string
		actor     *authdomain.ActorScope
		requested string
		wantID    string
		wantErr   string
	}{
		{name: "nil actor without store id returns STORE_REQUIRED", wantErr: "STORE_REQUIRED"},
		{
			name:    "global mode without store id returns STORE_REQUIRED",
			actor:   &authdomain.ActorScope{Mode: authdomain.ScopeModeGlobal},
			wantErr: "STORE_REQUIRED",
		},
		{
			name:      "global mode with explicit store id is honored",
			actor:     &authdomain.ActorScope{Mode: authdomain.ScopeModeGlobal},
			requested: "store_a",
			wantID:    "store_a",
		},
		{
			name:   "org actor with single store auto-picks it",
			actor:  &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}},
			wantID: "store_a",
		},
		{
			name:    "org actor with multiple stores requires explicit selection",
			actor:   &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a", "store_b"}},
			wantErr: "STORE_REQUIRED",
		},
		{
			name:      "org actor requesting non-owned store is forbidden",
			actor:     &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}},
			requested: "store_b",
			wantErr:   "FORBIDDEN",
		},
		{
			name:      "org actor requesting owned store passes through",
			actor:     &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a", "store_b"}},
			requested: "store_b",
			wantID:    "store_b",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := pickScopedStore(tc.actor, tc.requested)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("want err %q, got %v (id=%q)", tc.wantErr, err, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.wantID {
				t.Fatalf("want id %q, got %q", tc.wantID, got)
			}
		})
	}
}

// ---- buildItems coverage ----

func newServiceForBuild(t *testing.T) *Service {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	return &Service{
		docs:     repo.NewOrderRequestRepository(db),
		stores:   repo.NewStoreRepository(db),
		products: repo.NewProductRepository(db),
	}
}

func TestBuildItemsValidation(t *testing.T) {
	svc := newServiceForBuild(t)
	ctx := context.Background()

	if _, _, err := svc.buildItems(ctx, "doc", nil); err == nil || err.Error() != "LINES_REQUIRED" {
		t.Fatalf("empty input: want LINES_REQUIRED, got %v", err)
	}
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: "  ", Quantity: 1}}); err == nil || err.Error() != "PRODUCT_REQUIRED" {
		t.Fatalf("blank product id: want PRODUCT_REQUIRED, got %v", err)
	}
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: "missing", Quantity: 1}}); err == nil || err.Error() != "PRODUCT_NOT_FOUND" {
		t.Fatalf("unknown product: want PRODUCT_NOT_FOUND, got %v", err)
	}
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 0}}); err == nil || err.Error() != "INVALID_QTY" {
		t.Fatalf("zero qty: want INVALID_QTY, got %v", err)
	}
	negative := int64(-1)
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1, UnitPriceCents: &negative}}); err == nil || err.Error() != "INVALID_UNIT_PRICE" {
		t.Fatalf("negative price: want INVALID_UNIT_PRICE, got %v", err)
	}

	customPrice := int64(1234)
	items, total, err := svc.buildItems(ctx, "doc", []ItemParam{
		{ProductID: supplychaintest.ProductAlphaID, Quantity: 2},                                // 2 * 1000 = 2000 (uses product default)
		{ProductID: supplychaintest.ProductBetaID, Quantity: 1.5, UnitPriceCents: &customPrice}, // 1.5 * 1234 = 1851 (rounded)
	})
	if err != nil {
		t.Fatalf("happy build: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("want 2 items, got %d", len(items))
	}
	const wantTotal = 2000 + 1851
	if total != wantTotal {
		t.Fatalf("want total %d, got %d", wantTotal, total)
	}
}

// ---- Service.Create end-to-end on an in-memory DB. ----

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
		repo.NewOrderRequestRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		inbound,
	).(*Service)
	shipmentSvc := shipService.New(
		audit,
		repo.NewShipmentRepository(db),
		repo.NewOrderRequestRepository(db),
		repo.NewStoreTransferRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
		inbound,
	)
	svc.WithWorkflowEngine(engine)
	svc.WithShipmentService(shipmentSvc)
	return &serviceFixture{Service: svc, db: db}, context.Background()
}

func TestCreateHappyPathStartsWorkflow(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	customPrice := int64(2500)
	doc, err := svc.Create(ctx, actor, CreateParams{
		Remark:    "test create",
		CreatedBy: supplychaintest.UserManagerA,
		Items: []ItemParam{
			{ProductID: supplychaintest.ProductAlphaID, Quantity: 3},                              // 3 * 1000 = 3000
			{ProductID: supplychaintest.ProductBetaID, Quantity: 2, UnitPriceCents: &customPrice}, // 2 * 2500 = 5000
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.Status != statusSubmitted {
		t.Fatalf("want status %q, got %q", statusSubmitted, doc.Status)
	}
	const wantTotal int64 = 3000 + 5000
	if doc.TotalAmountCents != wantTotal {
		t.Fatalf("want total %d, got %d", wantTotal, doc.TotalAmountCents)
	}
	if doc.StoreID != supplychaintest.StoreAID || doc.OrgNodeID != supplychaintest.OrgStoreAID {
		t.Fatalf("unexpected scoping: store=%q org=%q", doc.StoreID, doc.OrgNodeID)
	}
	if !strings.HasPrefix(doc.No, "OR-") {
		t.Fatalf("doc number should be prefixed with OR-, got %q", doc.No)
	}

	// workflow instance is recorded as running
	instRepo := repo.NewWorkflowInstanceRepository(svc.db)
	inst, err := instRepo.GetByBiz(ctx, "order_request", doc.ID)
	if err != nil {
		t.Fatalf("get inst: %v", err)
	}
	if inst == nil || inst.Status != "running" {
		t.Fatalf("workflow instance not running: %+v", inst)
	}
}

func TestCreateResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-order-request.pdf?name=order.pdf"

	doc, err := svc.Create(ctx, actor, CreateParams{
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

func TestCreateForbidsForeignStore(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		StoreID:   supplychaintest.StoreBID,
		CreatedBy: supplychaintest.UserManagerA,
		Items: []ItemParam{
			{ProductID: supplychaintest.ProductAlphaID, Quantity: 1},
		},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
}

func TestCreateRejectsProductLead(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserProduct,
		BaseRole: "product_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		StoreID:   supplychaintest.StoreAID,
		CreatedBy: supplychaintest.UserProduct,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
}

// ---- Resubmit guard ----

func TestResubmitRejectsNonDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("seed create: %v", err)
	}
	if _, err := svc.Resubmit(ctx, actor, doc.ID, supplychaintest.UserManagerA); err == nil || err.Error() != "INVALID_STATUS" {
		t.Fatalf("want INVALID_STATUS, got %v", err)
	}
}

func TestResubmitOnDraftStartsNewWorkflow(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	// Insert a draft order request directly so we can exercise the resubmit path.
	now := time.Now().UTC()
	doc := &entities.OrderRequest{
		ID:               "or_draft",
		No:               "OR-DRAFT",
		StoreID:          supplychaintest.StoreAID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Status:           statusDraft,
		TotalAmountCents: 1000,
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
	inst, err := instRepo.GetByBiz(ctx, "order_request", doc.ID)
	if err != nil {
		t.Fatalf("get inst: %v", err)
	}
	if inst == nil || inst.Status != "running" {
		t.Fatalf("expected running workflow after resubmit, got %+v", inst)
	}
}

// ---- HandleWorkflowApproved drives the purchase-inbound contract. ----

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

func TestHandleWorkflowApprovedFulfillsAndDrivesInbound(t *testing.T) {
	inbound := &fakeInbound{}
	svc, ctx := newServiceWithWorkflow(t, inbound)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 4}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("handle approved: %v", err)
	}
	if inbound.createCalled != 0 || inbound.submitCalled != 0 || inbound.approveCalled != 0 {
		t.Fatalf("inbound should not run before receive, got create:%d submit:%d approve:%d", inbound.createCalled, inbound.submitCalled, inbound.approveCalled)
	}
	refetched, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get after approve: %v", err)
	}
	if refetched == nil || refetched.Status != statusAllocating {
		t.Fatalf("doc not allocating after approve: %+v", refetched)
	}
	shipActor := &authdomain.ActorScope{UserID: supplychaintest.UserSupply, BaseRole: "supply_chain_lead", Mode: authdomain.ScopeModeGlobal}
	receiveActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	shipments, err := svc.shipments.List(ctx, nil, "", 10)
	if err != nil {
		t.Fatalf("list shipments: %v", err)
	}
	if len(shipments) != 1 {
		t.Fatalf("want 1 shipment, got %d", len(shipments))
	}
	if _, err := svc.shipments.Ship(ctx, shipActor, shipments[0].ID, supplychaintest.UserSupply, shipService.UpdateParams{}); err != nil {
		t.Fatalf("ship: %v", err)
	}
	if _, err := svc.shipments.Receive(ctx, receiveActor, shipments[0].ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("receive: %v", err)
	}
	if inbound.createCalled != 1 || inbound.submitCalled != 1 || inbound.approveCalled != 1 {
		t.Fatalf("inbound calls = create:%d submit:%d approve:%d", inbound.createCalled, inbound.submitCalled, inbound.approveCalled)
	}
	if len(inbound.lastLines) != 1 || inbound.lastLines[0].Qty != 4 || inbound.lastLines[0].UnitPriceCents != 1000 {
		t.Fatalf("unexpected inbound lines: %+v", inbound.lastLines)
	}
	refetched, err = svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if refetched == nil || refetched.Status != statusFulfilled {
		t.Fatalf("doc not fulfilled: %+v", refetched)
	}
}

func TestHandleWorkflowRejectedRollsBackToDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t, nil)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowRejected(ctx, doc.ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("handle rejected: %v", err)
	}
	got, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Status != statusDraft {
		t.Fatalf("want draft, got %+v", got)
	}
}

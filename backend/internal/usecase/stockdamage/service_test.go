package stockdamage

import (
	"context"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

type serviceFixture struct {
	*Service
	db *gorm.DB
}

func newServiceWithWorkflow(t *testing.T) (*serviceFixture, context.Context) {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	audit := sqlitepersist.NewGormQuerier(db)
	engine := workflow.NewService(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	svc := NewService(
		audit,
		repo.NewStockDamageRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
	).(*Service)
	svc.WithWorkflowEngine(engine)
	return &serviceFixture{Service: svc, db: db}, context.Background()
}

func TestStockDamageCreateRequiresReason(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		Reason:    "   ",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "REASON_REQUIRED" {
		t.Fatalf("want REASON_REQUIRED, got %v", err)
	}
}

func TestStockDamageCreateHappyPath(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Reason:    "broken on shelf",
		CreatedBy: supplychaintest.UserManagerA,
		Items: []ItemParam{
			{ProductID: supplychaintest.ProductAlphaID, Quantity: 2}, // 2 * 1000
			{ProductID: supplychaintest.ProductBetaID, Quantity: 1},  // 1 * 2000
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.Status != statusSubmitted || doc.StoreID != supplychaintest.StoreAID {
		t.Fatalf("unexpected doc: %+v", doc)
	}
	if doc.TotalAmountCents != 4000 {
		t.Fatalf("want total 4000, got %d", doc.TotalAmountCents)
	}
	if !strings.HasPrefix(doc.No, "DM-") {
		t.Fatalf("doc no should start with DM-, got %q", doc.No)
	}
}

func TestStockDamageCreateResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-stock-damage.pdf?name=damage.pdf"

	doc, err := svc.Create(ctx, actor, CreateParams{
		Reason:              "broken on shelf",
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

func TestStockDamageCreateRejectsSupplyChainLead(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserSupply,
		BaseRole: "supply_chain_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		StoreID:   supplychaintest.StoreAID,
		Reason:    "broken on shelf",
		CreatedBy: supplychaintest.UserSupply,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
}

func TestStockDamageScopeIsolation(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	now := time.Now().UTC()
	// Seed one damage doc per store directly to avoid running two parallel workflow Starts.
	docs := []*entities.StockDamage{
		{ID: "dm_a", No: "DM-A", StoreID: supplychaintest.StoreAID, OrgNodeID: supplychaintest.OrgStoreAID, Status: statusSubmitted, Reason: "spilled", CreatedBy: supplychaintest.UserManagerA, CreatedAt: now, UpdatedAt: now},
		{ID: "dm_b", No: "DM-B", StoreID: supplychaintest.StoreBID, OrgNodeID: supplychaintest.OrgStoreBID, Status: statusSubmitted, Reason: "spilled", CreatedBy: supplychaintest.UserManagerB, CreatedAt: now, UpdatedAt: now},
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
	if len(items) != 1 || items[0].ID != "dm_b" {
		t.Fatalf("expected only dm_b for manager_b, got %+v", items)
	}
	got, err := svc.Get(ctx, actorB, "dm_a")
	if err != nil {
		t.Fatalf("get foreign: %v", err)
	}
	if got != nil {
		t.Fatalf("manager_b should not see dm_a, got %+v", got)
	}
}

func TestStockDamageHandleWorkflowApprovedWritesNegativeMovement(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Reason:    "spilled",
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 5}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("approve: %v", err)
	}
	var movements []entities.StockMovement
	if err := svc.db.Where("doc_id = ?", doc.ID).Find(&movements).Error; err != nil {
		t.Fatalf("load movements: %v", err)
	}
	if len(movements) != 1 {
		t.Fatalf("want 1 movement, got %d", len(movements))
	}
	m := movements[0]
	if m.MovementType != "STOCK_DAMAGE" || m.QtyDelta != -5 || m.WarehouseID != supplychaintest.WarehouseAID {
		t.Fatalf("unexpected movement: %+v", m)
	}
	got, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Status != statusApproved {
		t.Fatalf("want approved, got %+v", got)
	}
}

func TestStockDamageHandleWorkflowRejectedRollsBackToDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		Reason:    "spilled",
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

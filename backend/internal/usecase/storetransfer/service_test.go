package storetransfer

import (
	"context"
	"strings"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	shipUC "cloudpsi-backend/internal/usecase/shipment"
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
		repo.NewStoreTransferRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
	).(*Service)
	shipmentSvc := shipUC.NewService(
		audit,
		repo.NewShipmentRepository(db),
		repo.NewOrderRequestRepository(db),
		repo.NewStoreTransferRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
		nil,
	)
	svc.WithWorkflowEngine(engine)
	svc.WithShipmentService(shipmentSvc)
	return &serviceFixture{Service: svc, db: db}, context.Background()
}

func TestStoreTransferCreateRejectsSameStore(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		FromStoreID: supplychaintest.StoreAID,
		ToStoreID:   supplychaintest.StoreAID,
		CreatedBy:   supplychaintest.UserManagerA,
		Items:       []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "INVALID_STORE_TRANSFER" {
		t.Fatalf("want INVALID_STORE_TRANSFER, got %v", err)
	}
}

func TestStoreTransferCreateRequiresToStore(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		FromStoreID: supplychaintest.StoreAID,
		ToStoreID:   "",
		CreatedBy:   supplychaintest.UserManagerA,
		Items:       []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "STORE_REQUIRED" {
		t.Fatalf("want STORE_REQUIRED, got %v", err)
	}
}

func TestStoreTransferCreateForbiddenForUnownedFromStore(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	_, err := svc.Create(ctx, actor, CreateParams{
		FromStoreID: supplychaintest.StoreBID,
		ToStoreID:   supplychaintest.StoreAID,
		CreatedBy:   supplychaintest.UserManagerA,
		Items:       []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("want FORBIDDEN, got %v", err)
	}
}

func TestStoreTransferCreateHappyPath(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		// FromStoreID is left blank so the single-store actor auto-resolves.
		ToStoreID: supplychaintest.StoreBID,
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 2}}, // 2 * 1000
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.FromStoreID != supplychaintest.StoreAID || doc.ToStoreID != supplychaintest.StoreBID {
		t.Fatalf("unexpected stores: %+v", doc)
	}
	if doc.Status != statusSubmitted || doc.TotalAmountCents != 2000 {
		t.Fatalf("unexpected doc state: %+v", doc)
	}
	if !strings.HasPrefix(doc.No, "TR-") {
		t.Fatalf("doc no should start with TR-, got %q", doc.No)
	}
}

func TestStoreTransferCreateResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-store-transfer.pdf?name=transfer.pdf"

	doc, err := svc.Create(ctx, actor, CreateParams{
		ToStoreID:           supplychaintest.StoreBID,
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

func TestStoreTransferCreateAllowsSupplyChainLead(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserSupply,
		BaseRole: "supply_chain_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		FromStoreID: supplychaintest.StoreAID,
		ToStoreID:   supplychaintest.StoreBID,
		CreatedBy:   supplychaintest.UserSupply,
		Items:       []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if doc.FromStoreID != supplychaintest.StoreAID || doc.ToStoreID != supplychaintest.StoreBID {
		t.Fatalf("unexpected stores: %+v", doc)
	}
}

func TestStoreTransferBuildItemsValidation(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	if _, _, err := svc.buildItems(ctx, "doc", nil); err == nil || err.Error() != "LINES_REQUIRED" {
		t.Fatalf("want LINES_REQUIRED, got %v", err)
	}
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: "", Quantity: 1}}); err == nil || err.Error() != "PRODUCT_REQUIRED" {
		t.Fatalf("want PRODUCT_REQUIRED, got %v", err)
	}
	if _, _, err := svc.buildItems(ctx, "doc", []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 0}}); err == nil || err.Error() != "INVALID_QTY" {
		t.Fatalf("want INVALID_QTY, got %v", err)
	}
}

func TestStoreTransferResubmitOnlyForDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		ToStoreID: supplychaintest.StoreBID,
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := svc.Resubmit(ctx, actor, doc.ID, supplychaintest.UserManagerA); err == nil || err.Error() != "INVALID_STATUS" {
		t.Fatalf("want INVALID_STATUS, got %v", err)
	}
}

func TestStoreTransferHandleWorkflowApprovedWritesBilateralMovements(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		ToStoreID: supplychaintest.StoreBID,
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 3}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("approve: %v", err)
	}
	got, err := svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get after approve: %v", err)
	}
	if got == nil || got.Status != statusAllocating {
		t.Fatalf("doc not allocating after approval: %+v", got)
	}
	var movements []entities.StockMovement
	if err := svc.db.Where("doc_id = ?", doc.ID).Order("movement_type asc").Find(&movements).Error; err != nil {
		t.Fatalf("load movements: %v", err)
	}
	if len(movements) != 0 {
		t.Fatalf("want 0 movements before ship, got %d", len(movements))
	}
	shipments, err := svc.shipments.List(ctx, nil, "", 10)
	if err != nil {
		t.Fatalf("list shipments: %v", err)
	}
	if len(shipments) != 1 {
		t.Fatalf("want 1 shipment, got %d", len(shipments))
	}
	shipActor := &authdomain.ActorScope{UserID: supplychaintest.UserSupply, BaseRole: "supply_chain_lead", Mode: authdomain.ScopeModeGlobal}
	if _, err := svc.shipments.Ship(ctx, shipActor, shipments[0].ID, supplychaintest.UserSupply, shipUC.UpdateParams{}); err != nil {
		t.Fatalf("ship: %v", err)
	}
	if err := svc.db.Where("doc_id = ?", doc.ID).Order("movement_type asc").Find(&movements).Error; err != nil {
		t.Fatalf("load movements after ship: %v", err)
	}
	if len(movements) != 1 || movements[0].MovementType != "STORE_TRANSFER_OUT" {
		t.Fatalf("want one OUT movement after ship, got %+v", movements)
	}
	out := movements[0]
	if out.WarehouseID != supplychaintest.WarehouseAID || out.QtyDelta != -3 {
		t.Fatalf("unexpected OUT movement: %+v", out)
	}
	receiveActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerB, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreBID}}
	if _, err := svc.shipments.Receive(ctx, receiveActor, shipments[0].ID, supplychaintest.UserManagerB); err != nil {
		t.Fatalf("receive: %v", err)
	}
	if err := svc.db.Where("doc_id = ?", doc.ID).Order("movement_type asc").Find(&movements).Error; err != nil {
		t.Fatalf("load movements after receive: %v", err)
	}
	if len(movements) != 2 {
		t.Fatalf("want 2 movements after receive, got %d", len(movements))
	}
	var in *entities.StockMovement
	for i := range movements {
		if movements[i].MovementType == "STORE_TRANSFER_IN" {
			in = &movements[i]
		}
	}
	if in == nil {
		t.Fatalf("missing IN movement: %+v", movements)
	}
	if in.WarehouseID != supplychaintest.WarehouseBID || in.QtyDelta != 3 {
		t.Fatalf("unexpected IN movement: %+v", in)
	}
	got, err = svc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Status != statusFulfilled {
		t.Fatalf("doc not fulfilled: %+v", got)
	}
}

func TestStoreTransferHandleWorkflowRejectedRollsBackToDraft(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := svc.Create(ctx, actor, CreateParams{
		ToStoreID: supplychaintest.StoreBID,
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

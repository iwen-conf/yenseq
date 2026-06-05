package shipment_test

import (
	"context"
	"errors"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	orService "cloudpsi-backend/internal/usecase/orderrequest"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	stService "cloudpsi-backend/internal/usecase/storetransfer"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	wfService "cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

type fakeInbound struct {
	createCalled  int
	submitCalled  int
	approveCalled int
}

func (f *fakeInbound) CreateDraft(ctx context.Context, p piService.CreateDraftParams) (*entities.PurchaseInbound, error) {
	f.createCalled++
	return &entities.PurchaseInbound{ID: "pi_doc", No: "PI-1", Status: "draft"}, nil
}

func (f *fakeInbound) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	f.submitCalled++
	return &entities.PurchaseInbound{ID: documentID, No: "PI-1", Status: "submitted"}, nil
}

func (f *fakeInbound) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	f.approveCalled++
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

func newServices(t *testing.T, inbound piService.Contract) (*gorm.DB, *shipService.Service, *orService.Service, *stService.Service, context.Context) {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	audit := sqlitepersist.NewGormQuerier(db)
	engine := wfService.New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	shipmentSvc := shipService.New(
		audit,
		repo.NewShipmentRepository(db),
		repo.NewOrderRequestRepository(db),
		repo.NewStoreTransferRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
		inbound,
	).(*shipService.Service)
	orderSvc := orService.New(
		audit,
		repo.NewOrderRequestRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		inbound,
	).(*orService.Service)
	orderSvc.WithWorkflowEngine(engine)
	orderSvc.WithShipmentService(shipmentSvc)
	transferSvc := stService.New(
		audit,
		repo.NewStoreTransferRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
	).(*stService.Service)
	transferSvc.WithWorkflowEngine(engine)
	transferSvc.WithShipmentService(shipmentSvc)
	return db, shipmentSvc, orderSvc, transferSvc, context.Background()
}

func TestPrepareOrderRequestApprovalIsIdempotent(t *testing.T) {
	inbound := &fakeInbound{}
	_, shipmentSvc, orderSvc, _, ctx := newServices(t, inbound)
	actor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := orderSvc.Create(ctx, actor, orService.CreateParams{
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []orService.ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("create order request: %v", err)
	}
	if err := orderSvc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("first approve: %v", err)
	}
	if err := orderSvc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("second approve: %v", err)
	}
	shipments, err := shipmentSvc.List(ctx, nil, "", 10)
	if err != nil {
		t.Fatalf("list shipments: %v", err)
	}
	if len(shipments) != 1 {
		t.Fatalf("want 1 shipment, got %d", len(shipments))
	}
	if inbound.createCalled != 0 || inbound.submitCalled != 0 || inbound.approveCalled != 0 {
		t.Fatalf("inbound should not run during approval, got create:%d submit:%d approve:%d", inbound.createCalled, inbound.submitCalled, inbound.approveCalled)
	}
	got, err := orderSvc.Get(ctx, nil, doc.ID)
	if err != nil {
		t.Fatalf("get doc: %v", err)
	}
	if got == nil || got.Status != "allocating" {
		t.Fatalf("expected allocating doc after approval, got %+v", got)
	}
}

func TestShipAndReceiveGuardsScopeAndSplitsMovements(t *testing.T) {
	db, shipmentSvc, _, transferSvc, ctx := newServices(t, nil)
	createActor := &authdomain.ActorScope{
		UserID:   supplychaintest.UserManagerA,
		BaseRole: "store_manager",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{supplychaintest.StoreAID},
	}
	doc, err := transferSvc.Create(ctx, createActor, stService.CreateParams{
		ToStoreID: supplychaintest.StoreBID,
		CreatedBy: supplychaintest.UserManagerA,
		Items:     []stService.ItemParam{{ProductID: supplychaintest.ProductAlphaID, Quantity: 3}},
	})
	if err != nil {
		t.Fatalf("create transfer: %v", err)
	}
	if err := transferSvc.HandleWorkflowApproved(ctx, doc.ID, supplychaintest.UserSupply); err != nil {
		t.Fatalf("approve transfer: %v", err)
	}
	shipments, err := shipmentSvc.List(ctx, nil, "", 10)
	if err != nil {
		t.Fatalf("list shipments: %v", err)
	}
	if len(shipments) != 1 {
		t.Fatalf("want 1 shipment, got %d", len(shipments))
	}
	shipLead := &authdomain.ActorScope{UserID: supplychaintest.UserSupply, BaseRole: "supply_chain_lead", Mode: authdomain.ScopeModeGlobal}
	foreignStore := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	targetStore := &authdomain.ActorScope{UserID: supplychaintest.UserManagerB, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreBID}}

	if _, err := shipmentSvc.Receive(ctx, targetStore, shipments[0].ID, supplychaintest.UserManagerB); err == nil || err.Error() != "INVALID_STATUS" {
		t.Fatalf("receive before ship: want INVALID_STATUS, got %v", err)
	}
	if _, err := shipmentSvc.Ship(ctx, foreignStore, shipments[0].ID, supplychaintest.UserManagerA, shipService.UpdateParams{}); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("ship by non supply-chain lead: want FORBIDDEN, got %v", err)
	}
	if _, err := shipmentSvc.Ship(ctx, shipLead, shipments[0].ID, supplychaintest.UserSupply, shipService.UpdateParams{}); err != nil {
		t.Fatalf("ship: %v", err)
	}
	if _, err := shipmentSvc.Ship(ctx, shipLead, shipments[0].ID, supplychaintest.UserSupply, shipService.UpdateParams{}); err == nil || err.Error() != "INVALID_STATUS" {
		t.Fatalf("repeat ship: want INVALID_STATUS, got %v", err)
	}
	if _, err := shipmentSvc.Receive(ctx, foreignStore, shipments[0].ID, supplychaintest.UserManagerA); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("receive by wrong store actor: want FORBIDDEN, got %v", err)
	}
	receiptURL := "/api/v1/settlements/attachments/voucher-receipt.pdf?name=receipt.pdf"
	received, err := shipmentSvc.Receive(ctx, targetStore, shipments[0].ID, supplychaintest.UserManagerB, shipService.ReceiveParams{
		ReceiptAttachments: []string{" " + receiptURL + " ", receiptURL},
	})
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if len(received.ReceiptAttachments) != 1 || received.ReceiptAttachments[0] != receiptURL {
		t.Fatalf("unexpected receipt attachments: %+v", received.ReceiptAttachments)
	}
	if _, err := shipmentSvc.Receive(ctx, targetStore, shipments[0].ID, supplychaintest.UserManagerB); err == nil || err.Error() != "INVALID_STATUS" {
		t.Fatalf("repeat receive: want INVALID_STATUS, got %v", err)
	}

	var movements []entities.StockMovement
	if err := db.Where("doc_id = ?", doc.ID).Order("movement_type asc").Find(&movements).Error; err != nil {
		t.Fatalf("query movements: %v", err)
	}
	if len(movements) != 2 {
		t.Fatalf("want 2 movements, got %d", len(movements))
	}
	if movements[0].MovementType != "STORE_TRANSFER_IN" || movements[1].MovementType != "STORE_TRANSFER_OUT" {
		t.Fatalf("unexpected movement types: %+v", movements)
	}
}

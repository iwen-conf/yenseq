package stockadjust

import (
	"context"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/shared"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"gorm.io/gorm"
)

func stockAdjustActorCtx(role string, actor *authdomain.ActorScope) context.Context {
	ctx := shared.WithActorRole(context.Background(), role)
	return shared.WithActorScope(ctx, actor)
}

func newStockAdjustTestService(db *gorm.DB) Contract {
	return NewService(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewStockAdjustRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestCreateDraftUsesScopedStoreWarehouse(t *testing.T) {
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	service := newStockAdjustTestService(db)
	actor := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerA,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreAID},
		WarehouseIDs: []string{supplychaintest.WarehouseAID},
	}

	doc, err := service.CreateDraft(stockAdjustActorCtx("store_manager", actor), CreateDraftParams{
		CreatedBy: supplychaintest.UserManagerA,
		Reason:    "initial correction",
		Lines:     []LineParam{{ProductName: "Alpha", QtyDelta: 3}},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if doc.WarehouseID != supplychaintest.WarehouseAID {
		t.Fatalf("expected warehouse %q, got %q", supplychaintest.WarehouseAID, doc.WarehouseID)
	}
}

func TestCreateDraftResolvesProductCodeAndPersistsEvidence(t *testing.T) {
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	service := newStockAdjustTestService(db)
	actor := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerA,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreAID},
		WarehouseIDs: []string{supplychaintest.WarehouseAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-stock-adjust.pdf?name=adjust.pdf"

	doc, err := service.CreateDraft(stockAdjustActorCtx("store_manager", actor), CreateDraftParams{
		CreatedBy:           supplychaintest.UserManagerA,
		Reason:              "inventory correction",
		EvidenceAttachments: []string{" " + attachmentURL + " ", attachmentURL},
		Lines: []LineParam{
			{ProductCode: "SKU-ALPHA", QtyDelta: 3},
			{ProductCode: "BAR-BETA", QtyDelta: -1},
		},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if len(doc.Lines) != 2 || doc.Lines[0].ProductID != supplychaintest.ProductAlphaID || doc.Lines[1].ProductID != supplychaintest.ProductBetaID {
		t.Fatalf("unexpected resolved lines: %+v", doc.Lines)
	}
	if len(doc.EvidenceAttachments) != 1 || doc.EvidenceAttachments[0] != attachmentURL {
		t.Fatalf("unexpected evidence attachments: %+v", doc.EvidenceAttachments)
	}
}

func TestStoreManagerCannotApproveForeignStoreWarehouse(t *testing.T) {
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	service := newStockAdjustTestService(db)
	managerA := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerA,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreAID},
		WarehouseIDs: []string{supplychaintest.WarehouseAID},
	}
	managerB := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerB,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreBID},
		WarehouseIDs: []string{supplychaintest.WarehouseBID},
	}

	doc, err := service.CreateDraft(stockAdjustActorCtx("store_manager", managerA), CreateDraftParams{
		CreatedBy: supplychaintest.UserManagerA,
		Reason:    "initial correction",
		Lines:     []LineParam{{ProductName: "Alpha", QtyDelta: 3}},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := service.Submit(stockAdjustActorCtx("store_manager", managerA), doc.ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.Approve(stockAdjustActorCtx("store_manager", managerB), doc.ID, supplychaintest.UserManagerB, "store_manager"); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

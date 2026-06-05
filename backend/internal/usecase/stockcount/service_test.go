package stockcount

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

func stockCountActorCtx(role string, actor *authdomain.ActorScope) context.Context {
	ctx := shared.WithActorRole(context.Background(), role)
	return shared.WithActorScope(ctx, actor)
}

func newStockCountTestService(db *gorm.DB) Contract {
	return NewService(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewStockCountRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func TestCreateDraftUsesScopedStoreWarehouse(t *testing.T) {
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	service := newStockCountTestService(db)
	actor := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerA,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreAID},
		WarehouseIDs: []string{supplychaintest.WarehouseAID},
	}

	doc, err := service.CreateDraft(stockCountActorCtx("store_manager", actor), CreateDraftParams{
		CreatedBy: supplychaintest.UserManagerA,
		Lines:     []LineParam{{ProductName: "Alpha", CountQty: 3}},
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
	service := newStockCountTestService(db)
	actor := &authdomain.ActorScope{
		UserID:       supplychaintest.UserManagerA,
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		StoreIDs:     []string{supplychaintest.StoreAID},
		WarehouseIDs: []string{supplychaintest.WarehouseAID},
	}
	attachmentURL := "/api/v1/settlements/attachments/voucher-stock-count.pdf?name=count.pdf"

	doc, err := service.CreateDraft(stockCountActorCtx("store_manager", actor), CreateDraftParams{
		CreatedBy:           supplychaintest.UserManagerA,
		EvidenceAttachments: []string{" " + attachmentURL + " ", attachmentURL},
		Lines: []LineParam{
			{ProductCode: "SKU-ALPHA", CountQty: 3},
			{ProductCode: "BAR-BETA", CountQty: 5},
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
	service := newStockCountTestService(db)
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

	doc, err := service.CreateDraft(stockCountActorCtx("store_manager", managerA), CreateDraftParams{
		CreatedBy: supplychaintest.UserManagerA,
		Lines:     []LineParam{{ProductName: "Alpha", CountQty: 3}},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := service.Submit(stockCountActorCtx("store_manager", managerA), doc.ID, supplychaintest.UserManagerA); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.Approve(stockCountActorCtx("store_manager", managerB), doc.ID, supplychaintest.UserManagerB, "store_manager"); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

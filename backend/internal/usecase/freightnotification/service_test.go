package freightnotification

import (
	"context"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"gorm.io/gorm"
)

func newFreightServiceForTest(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	return NewService(
		sqlitepersist.NewGormQuerier(db),
		repo.NewFreightRecordRepository(db),
		repo.NewNotificationStateRepository(db),
		repo.NewUserRepository(db),
		repo.NewOrderRequestRepository(db),
		repo.NewStoreTransferRepository(db),
		repo.NewStockDamageRepository(db),
		repo.NewAssetClaimRepository(db),
		repo.NewAssetRepairRepository(db),
		repo.NewAssetScrapRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		nil,
		time.Hour,
	).(*Service), db
}

func seedFreightPurchaseInbound(t *testing.T, db *gorm.DB, id, orgNodeID, warehouseID string) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&entities.PurchaseInbound{
		ID:            id,
		No:            id,
		Status:        "COMPLETED",
		SupplierID:    "supplier-" + id,
		SupplierName:  "supplier-" + id,
		OrgNodeID:     &orgNodeID,
		WarehouseID:   warehouseID,
		WarehouseName: warehouseID,
		OccurredAt:    now,
		DueAt:         now,
		CreatedBy:     "seed",
		CreatedAt:     now,
	}).Error; err != nil {
		t.Fatalf("seed purchase inbound: %v", err)
	}
}

func TestFreightWriteRoleAndScope(t *testing.T) {
	service, db := newFreightServiceForTest(t)
	seedFreightPurchaseInbound(t, db, "pi_a", supplychaintest.OrgStoreAID, supplychaintest.WarehouseAID)
	seedFreightPurchaseInbound(t, db, "pi_b", supplychaintest.OrgStoreBID, supplychaintest.WarehouseBID)

	productLead := &authdomain.ActorScope{
		UserID:   supplychaintest.UserProduct,
		BaseRole: "product_lead",
		Mode:     authdomain.ScopeModeGlobal,
	}
	if _, err := service.CreateFreightRecord(context.Background(), productLead, supplychaintest.UserProduct, CreateFreightRecordParams{
		BizType:     "PurchaseInbound",
		BizID:       "pi_a",
		AmountCents: 100,
	}); err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected product lead FORBIDDEN, got %v", err)
	}

	managerA := &authdomain.ActorScope{
		UserID:     supplychaintest.UserManagerA,
		BaseRole:   "store_manager",
		Mode:       authdomain.ScopeModeOrg,
		StoreIDs:   []string{supplychaintest.StoreAID},
		OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
	}
	if _, err := service.CreateFreightRecord(context.Background(), managerA, supplychaintest.UserManagerA, CreateFreightRecordParams{
		BizType:     "PurchaseInbound",
		BizID:       "pi_a",
		AmountCents: 100,
	}); err != nil {
		t.Fatalf("manager create own-store freight: %v", err)
	}
	if _, err := service.CreateFreightRecord(context.Background(), managerA, supplychaintest.UserManagerA, CreateFreightRecordParams{
		BizType:     "PurchaseInbound",
		BizID:       "pi_b",
		AmountCents: 100,
	}); err == nil || err.Error() != "NOT_FOUND" {
		t.Fatalf("expected foreign-store NOT_FOUND, got %v", err)
	}
}

package settlement

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func TestRegisterReceiptRejectsByDynamicPermission(t *testing.T) {
	t.Parallel()

	db := openSettlementServiceTestDB(t)
	service := newSettlementTestService(db)

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Admin.ManageSettlement = false
	settings.UpdatedAt = time.Now().UTC()
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if err := db.Create(&entities.SystemSetting{
		Key:       shared.AdminConsoleSettingKey,
		ValueJSON: string(raw),
		UpdatedBy: "owner-1",
		UpdatedAt: settings.UpdatedAt,
	}).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	if err := shared.CreateLedgerIfAbsent(context.Background(), sqlite.NewGormQuerier(db), shared.CreateLedgerParams{
		Direction:        shared.SettlementDirectionReceivable,
		CounterpartyType: shared.SettlementCounterpartyCustomer,
		CounterpartyID:   "customer-1",
		CounterpartyName: "零售客户",
		SourceDocType:    "SalesOutbound",
		SourceDocID:      "so-1",
		SourceDocNo:      "SO-001",
		AmountDueCents:   1200,
		DueAt:            time.Now().UTC().AddDate(0, 0, 7),
		OccurredAt:       time.Now().UTC(),
		CreatedBy:        "owner-1",
	}); err != nil {
		t.Fatalf("seed ledger: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", "so-1").Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}

	_, err = service.RegisterReceipt(context.Background(), RegisterTxParams{
		LedgerID:       ledger.ID,
		AmountCents:    500,
		Remark:         "测试收款",
		CreatedBy:      "admin-1",
		ActorRole:      "admin",
		IdempotencyKey: "receipt-rbac-1",
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

func newSettlementTestService(db *gorm.DB) Contract {
	return NewService(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSettlementRepository(db),
	)
}

func openSettlementServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

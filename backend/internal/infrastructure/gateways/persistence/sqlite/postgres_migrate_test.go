package sqlite

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestPostgresSupplyChainMigration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("POSTGRES_DSN is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db handle: %v", err)
	}
	defer sqlDB.Close()

	ctx := context.Background()
	if err := InitSchema(db.WithContext(ctx)); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	parentID := "org_company"
	inst := &entities.WorkflowInstance{
		ID:                 "wf_pg_test",
		DefinitionID:       "wf_def_pg_test",
		DefinitionCode:     "order_request",
		DefinitionVersion:  1,
		DefinitionSnapshot: entities.JSONValue{"code": "order_request", "version": 1},
		BizType:            "order_request",
		BizID:              "or_pg_test",
		BizOrgNodeID:       "org_store_a",
		CurrentNode:        "store_manager_review",
		Status:             "running",
		ContextJSON:        entities.JSONValue{"total_amount_cents": 12345},
		StartedBy:          "store_clerk_a",
		StartedAt:          now,
	}
	order := &entities.OrderRequest{
		ID:               "or_pg_test",
		No:               "OR-PG-TEST",
		StoreID:          "store_a",
		OrgNodeID:        "org_store_a",
		Status:           "submitted",
		TotalAmountCents: 12345,
		Remark:           "postgres migration smoke",
		CreatedBy:        "store_clerk_a",
		CreatedAt:        now,
		UpdatedAt:        now,
		Items: []entities.OrderRequestItem{
			{
				ID:             "ori_pg_test",
				RequestID:      "or_pg_test",
				ProductID:      "prod_supply_cola",
				Quantity:       1.25,
				UnitPriceCents: int64Ptr(320),
				Remark:         "line",
			},
		},
	}
	node := &entities.OrgNode{
		ID:        "org_store_a",
		ParentID:  &parentID,
		Kind:      "store",
		Code:      "store-a",
		Name:      "Store A",
		Path:      "/company/store-a",
		Depth:     1,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, stmt := range []string{
			`DELETE FROM workflow_instances WHERE id = 'wf_pg_test'`,
			`DELETE FROM order_request_items WHERE request_id = 'or_pg_test'`,
			`DELETE FROM order_requests WHERE id = 'or_pg_test'`,
			`DELETE FROM org_nodes WHERE id = 'org_store_a'`,
		} {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(node).Error; err != nil {
			return err
		}
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		if err := tx.Create(inst).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed postgres entities: %v", err)
	}

	var gotInst entities.WorkflowInstance
	if err := db.WithContext(ctx).First(&gotInst, "id = ?", inst.ID).Error; err != nil {
		t.Fatalf("reload workflow instance: %v", err)
	}
	if gotInst.StartedAt.UTC().Format(time.RFC3339Nano) != now.Format(time.RFC3339Nano) {
		t.Fatalf("started_at roundtrip mismatch: got %s want %s", gotInst.StartedAt.UTC().Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	}
	if gotInst.ContextJSON["total_amount_cents"] == nil {
		t.Fatalf("context_json roundtrip failed: %+v", gotInst.ContextJSON)
	}

	assertColumnType(t, db, "workflow_instances", "definition_snapshot", "jsonb")
	assertColumnType(t, db, "workflow_instances", "context_json", "jsonb")
	assertColumnType(t, db, "workflow_instances", "started_at", "timestamp with time zone")
	assertColumnType(t, db, "workflow_instances", "finished_at", "timestamp with time zone")
	assertColumnType(t, db, "order_requests", "created_at", "timestamp with time zone")
	assertColumnType(t, db, "order_requests", "updated_at", "timestamp with time zone")
	assertColumnType(t, db, "org_nodes", "created_at", "timestamp with time zone")
	assertColumnType(t, db, "org_nodes", "updated_at", "timestamp with time zone")
	assertNumericType(t, db, "order_request_items", "quantity", 18, 4)
}

func assertColumnType(t *testing.T, db *gorm.DB, tableName, columnName, want string) {
	t.Helper()

	var got string
	err := db.Raw(`
		SELECT data_type
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = ?
		  AND column_name = ?
	`, tableName, columnName).Scan(&got).Error
	if err != nil {
		t.Fatalf("lookup %s.%s type: %v", tableName, columnName, err)
	}
	if got != want {
		t.Fatalf("%s.%s type = %q, want %q", tableName, columnName, got, want)
	}
}

func assertNumericType(t *testing.T, db *gorm.DB, tableName, columnName string, wantPrecision, wantScale int) {
	t.Helper()

	var got struct {
		DataType         string
		NumericPrecision int
		NumericScale     int
	}
	err := db.Raw(`
		SELECT data_type, numeric_precision, numeric_scale
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = ?
		  AND column_name = ?
	`, tableName, columnName).Scan(&got).Error
	if err != nil {
		t.Fatalf("lookup %s.%s numeric type: %v", tableName, columnName, err)
	}
	if got.DataType != "numeric" || got.NumericPrecision != wantPrecision || got.NumericScale != wantScale {
		t.Fatalf("%s.%s type = %s(%d,%d), want numeric(%d,%d)", tableName, columnName, got.DataType, got.NumericPrecision, got.NumericScale, wantPrecision, wantScale)
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

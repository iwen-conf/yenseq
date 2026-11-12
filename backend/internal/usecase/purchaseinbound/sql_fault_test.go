package purchaseinbound

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func installPurchaseFault(t *testing.T, db *gorm.DB, boundary string) func() {
	t.Helper()
	if err := db.Exec("CREATE TRIGGER purchase_fault " + boundary + " BEGIN SELECT RAISE(ABORT, 'purchase fault'); END").Error; err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := db.Exec("DROP TRIGGER purchase_fault").Error; err != nil {
			t.Fatal(err)
		}
	}
}

func assertPurchaseTriggerError(t *testing.T, err error) {
	t.Helper()
	var constraint interface{ Code() int }
	// SQLITE_CONSTRAINT_TRIGGER (1811) distinguishes our SQL failure from setup/permission errors.
	if !errors.As(err, &constraint) || constraint.Code() != 1811 {
		t.Errorf("expected injected SQLite trigger failure, got %v", err)
	}
}

func assertPurchaseActionRecords(t *testing.T, db *gorm.DB, docID, action string, expected int64) {
	t.Helper()
	recordAction := action
	if action == "submit" {
		recordAction = "submitted"
	}
	for _, query := range []*gorm.DB{
		db.Model(&entities.PurchaseInboundActionIdempotency{}).Where("document_id=? AND action=?", docID, recordAction),
		db.Model(&entities.AuditLog{}).Where("doc_id=? AND action=?", docID, "purchase_inbound."+map[string]string{"submit": "submitted", "approve": "approved", "cancel": "canceled"}[action]),
	} {
		var count int64
		if err := query.Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != expected {
			t.Errorf("%s action/audit records: want %d got %d", action, expected, count)
		}
	}
}

func TestPurchaseApproveSQLFaultsRollbackAndRetry(t *testing.T) {
	for name, boundary := range map[string]string{
		"before_stock":   "BEFORE INSERT ON stock_movements WHEN NEW.doc_type='PurchaseInbound'",
		"before_payable": "BEFORE INSERT ON settlement_ledgers WHEN NEW.source_doc_type='PurchaseInbound'",
		"after_payable":  "AFTER INSERT ON settlement_ledgers WHEN NEW.source_doc_type='PurchaseInbound'",
		"before_audit":   "BEFORE INSERT ON audit_logs WHEN NEW.action='purchase_inbound.approved'",
	} {
		t.Run(name, func(t *testing.T) {
			db, ctx, service, doc := purchasePostingFixture(t)
			if _, err := service.Submit(ctx, doc.ID, "owner_a"); err != nil {
				t.Fatal(err)
			}
			recoverDB := installPurchaseFault(t, db, boundary)
			ctx = shared.WithIdempotencyKey(ctx, "approval-sql-fault")
			_, err := service.Approve(ctx, doc.ID, "owner_a", "owner")
			assertPurchaseTriggerError(t, err)
			assertPurchasePosting(t, db, doc.ID, shared.DocStatusPendingReview, 10, 0, 0)
			assertPurchaseActionRecords(t, db, doc.ID, "approve", 0)
			var persisted entities.PurchaseInbound
			if err := db.First(&persisted, "id=?", doc.ID).Error; err != nil {
				t.Fatal(err)
			}
			if persisted.ApprovedBy != "" || !persisted.ApprovedAt.IsZero() || !persisted.CompletedAt.IsZero() {
				t.Fatal("failed approval left approval metadata")
			}
			recoverDB()
			for i := 0; i < 2; i++ {
				replayed, err := service.Approve(ctx, doc.ID, "owner_a", "owner")
				if err != nil {
					t.Fatalf("recovered approval/replay: %v", err)
				}
				if replayed.ID != doc.ID || replayed.No != doc.No {
					t.Fatal("recovery returned a different purchase")
				}
			}
			assertPurchasePosting(t, db, doc.ID, shared.DocStatusCompleted, 15, 1, 5000)
			assertPurchaseActionRecords(t, db, doc.ID, "approve", 1)
		})
	}
}

func TestPurchaseTransitionAuditFaultsRollbackAndRetry(t *testing.T) {
	for _, scenario := range []struct {
		name, action string
		pending      bool
	}{
		{name: "submit_draft", action: "submit"},
		{name: "cancel_draft", action: "cancel"},
		{name: "cancel_pending", action: "cancel", pending: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			db, ctx, service, doc := purchasePostingFixture(t)
			action := scenario.action
			initialStatus := shared.DocStatusDraft
			if scenario.pending {
				if _, err := service.Submit(ctx, doc.ID, "owner_a"); err != nil {
					t.Fatal(err)
				}
				initialStatus = shared.DocStatusPendingReview
			}
			ctx = shared.WithIdempotencyKey(ctx, action+"-audit-fault")
			audit := map[string]string{"submit": "submitted", "cancel": "canceled"}[action]
			recoverDB := installPurchaseFault(t, db, fmt.Sprintf("BEFORE INSERT ON audit_logs WHEN NEW.action='purchase_inbound.%s'", audit))
			invoke := func() (*entities.PurchaseInbound, error) {
				if action == "submit" {
					return service.Submit(ctx, doc.ID, "owner_a")
				}
				return service.Cancel(ctx, doc.ID, "owner_a", "owner")
			}
			_, err := invoke()
			assertPurchaseTriggerError(t, err)
			assertPurchasePosting(t, db, doc.ID, initialStatus, 10, 0, 0)
			assertPurchaseActionRecords(t, db, doc.ID, action, 0)
			recoverDB()
			for i := 0; i < 2; i++ {
				replayed, err := invoke()
				if err != nil || replayed.ID != doc.ID {
					t.Fatalf("recovery/replay: doc=%+v err=%v", replayed, err)
				}
			}
			status := shared.DocStatusPendingReview
			if action == "cancel" {
				status = shared.DocStatusCanceled
			}
			assertPurchasePosting(t, db, doc.ID, status, 10, 0, 0)
			assertPurchaseActionRecords(t, db, doc.ID, action, 1)
		})
	}
}

func TestPurchaseCreateAuditFaultRollsBackAndRetry(t *testing.T) {
	db := openPurchaseTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	service := newPurchaseInboundTestService(db)
	payload := CreateDraftParams{CreatedBy: "owner_a", IdempotencyKey: "create-audit-fault", SupplierName: "fault supplier", Lines: []LineParam{{ProductName: "fault SKU", Qty: 5, UnitPriceCents: 1000}}}
	recoverDB := installPurchaseFault(t, db, "BEFORE INSERT ON audit_logs WHEN NEW.action='purchase_inbound.created'")
	_, err = service.CreateDraft(context.Background(), payload)
	assertPurchaseTriggerError(t, err)
	for _, table := range []string{"purchase_inbounds", "purchase_inbound_lines", "suppliers", "products", "stock_movements", "settlement_ledgers", "audit_logs"} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("failed create left %d rows in %s", count, table)
		}
	}
	recoverDB()
	first, err := service.CreateDraft(context.Background(), payload)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateDraft(context.Background(), payload)
	if err != nil || first.ID != second.ID || first.No != second.No {
		t.Fatalf("recovered create did not replay original: first=%+v second=%+v err=%v", first, second, err)
	}
	for _, table := range []string{"purchase_inbounds", "purchase_inbound_lines", "suppliers", "products", "audit_logs"} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("recovered create: want 1 row in %s got %d", table, count)
		}
	}
}

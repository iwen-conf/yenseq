package shared

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

func openSettlementTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func createTestLedger(t *testing.T, db *gorm.DB, amount int64) *entities.SettlementLedger {
	t.Helper()

	err := CreateLedgerIfAbsent(context.Background(), sqlite.NewGormQuerier(db), CreateLedgerParams{
		Direction:        SettlementDirectionReceivable,
		CounterpartyType: SettlementCounterpartyCustomer,
		CounterpartyID:   "customer-1",
		CounterpartyName: "张三商贸",
		SourceDocType:    "SalesOutbound",
		SourceDocID:      "doc-1",
		SourceDocNo:      "SO-001",
		AmountDueCents:   amount,
		DueAt:            time.Now().UTC().AddDate(0, 0, 15),
		OccurredAt:       time.Now().UTC(),
		CreatedBy:        "admin",
	})
	if err != nil {
		t.Fatalf("create ledger: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", "doc-1").Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	if ledger.DueAt.IsZero() {
		t.Fatalf("expected due_at to be populated")
	}
	return &ledger
}

func TestApplyTransactionIsIdempotent(t *testing.T) {
	t.Parallel()

	db := openSettlementTestDB(t)
	ledger := createTestLedger(t, db, 10000)

	firstLedger, firstTx, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    3000,
		Remark:         "first receipt",
		Attachments:    []string{"回单A", "https://example.com/receipt-a"},
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-001",
	})
	if err != nil {
		t.Fatalf("first apply: %v", err)
	}
	secondLedger, secondTx, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    3000,
		Remark:         "first receipt",
		Attachments:    []string{"回单A", "https://example.com/receipt-a"},
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-001",
	})
	if err != nil {
		t.Fatalf("second apply: %v", err)
	}

	if firstTx.ID != secondTx.ID {
		t.Fatalf("expected idempotent transaction reuse, got %q vs %q", firstTx.ID, secondTx.ID)
	}
	if firstLedger.AmountOutstandingCents != 7000 || secondLedger.AmountOutstandingCents != 7000 {
		t.Fatalf("expected outstanding 7000, got %d and %d", firstLedger.AmountOutstandingCents, secondLedger.AmountOutstandingCents)
	}
	if len(firstTx.Attachments) != 2 || firstTx.Attachments[0] != "回单A" {
		t.Fatalf("expected attachments to persist, got %+v", firstTx.Attachments)
	}

	var count int64
	if err := db.Model(&entities.SettlementTransaction{}).Count(&count).Error; err != nil {
		t.Fatalf("count transactions: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 transaction, got %d", count)
	}
}

func TestApplyTransactionRejectsIdempotencyReuseWithDifferentPayload(t *testing.T) {
	t.Parallel()

	db := openSettlementTestDB(t)
	ledger := createTestLedger(t, db, 10000)

	if _, _, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    3000,
		Remark:         "first receipt",
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-002",
	}); err != nil {
		t.Fatalf("seed apply: %v", err)
	}

	_, _, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    2500,
		Remark:         "changed amount",
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-002",
	})
	if err == nil || err.Error() != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("expected IDEMPOTENCY_KEY_REUSED, got %v", err)
	}
}

func TestApplyTransactionRejectsIdempotencyReuseWithDifferentAttachments(t *testing.T) {
	t.Parallel()

	db := openSettlementTestDB(t)
	ledger := createTestLedger(t, db, 10000)

	if _, _, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    3000,
		Remark:         "first receipt",
		Attachments:    []string{"回单A"},
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-004",
	}); err != nil {
		t.Fatalf("seed apply: %v", err)
	}

	_, _, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    3000,
		Remark:         "first receipt",
		Attachments:    []string{"回单B"},
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-004",
	})
	if err == nil || err.Error() != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("expected IDEMPOTENCY_KEY_REUSED, got %v", err)
	}
}

func TestApplyTransactionRejectsOverSettlement(t *testing.T) {
	t.Parallel()

	db := openSettlementTestDB(t)
	ledger := createTestLedger(t, db, 10000)

	_, _, err := ApplyTransaction(context.Background(), sqlite.NewGormQuerier(db), ApplyTransactionParams{
		LedgerID:       ledger.ID,
		Direction:      SettlementTxDirectionReceipt,
		AmountCents:    12000,
		Remark:         "too much",
		CreatedBy:      "admin",
		IdempotencyKey: "receipt-003",
	})
	if err == nil || err.Error() != "OVER_SETTLEMENT" {
		t.Fatalf("expected OVER_SETTLEMENT, got %v", err)
	}
}

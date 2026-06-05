package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/interface/restful/livesync"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func seedSettlementLedgerForController(t *testing.T, db *gorm.DB) string {
	t.Helper()

	err := shared.CreateLedgerIfAbsent(context.Background(), sqlitepersist.NewGormQuerier(db), shared.CreateLedgerParams{
		Direction:        shared.SettlementDirectionReceivable,
		CounterpartyType: shared.SettlementCounterpartyCustomer,
		CounterpartyID:   "customer-1",
		CounterpartyName: "零售客户",
		SourceDocType:    "SalesOutbound",
		SourceDocID:      "so-1",
		SourceDocNo:      "SO-001",
		AmountDueCents:   2400,
		DueAt:            time.Now().UTC().AddDate(0, 0, 7),
		OccurredAt:       time.Now().UTC(),
		CreatedBy:        "owner-1",
	})
	if err != nil {
		t.Fatalf("seed ledger: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", "so-1").Error; err != nil {
		t.Fatalf("load ledger: %v", err)
	}
	return ledger.ID
}

func TestRegisterReceiptAcceptsAttachments(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementController(db)
	ctrl.liveSyncHub = livesync.NewHub()
	events, unsubscribe := ctrl.liveSyncHub.Subscribe(context.Background())
	defer unsubscribe()
	ledgerID := seedSettlementLedgerForController(t, db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
		c.Next()
	})
	router.POST("/settlements/receivables/:id/receipts", ctrl.RegisterReceipt)

	req := httptest.NewRequest(
		http.MethodPost,
		"/settlements/receivables/"+ledgerID+"/receipts",
		bytes.NewBufferString(`{"amount_cents":1000,"remark":"首笔收款","attachments":["回单A"," https://example.com/r1 "]}`),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "receipt-with-attachments")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload responses.Response[struct {
		Ledger      *entities.SettlementLedger      `json:"ledger"`
		Transaction *entities.SettlementTransaction `json:"transaction"`
	}]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Transaction.Attachments) != 2 {
		t.Fatalf("expected 2 attachments, got %+v", payload.Data.Transaction.Attachments)
	}
	expectLiveSyncEvent(t, events, []string{scopeSettlement, scopeDashboard, scopeAudit})
	if payload.Data.Transaction.Attachments[1] != "https://example.com/r1" {
		t.Fatalf("expected trimmed attachment, got %+v", payload.Data.Transaction.Attachments)
	}

	var log entities.AuditLog
	if err := db.First(&log, "action = ?", "settlement.receipt_registered").Error; err != nil {
		t.Fatalf("query audit log: %v", err)
	}
	if !bytes.Contains([]byte(log.DetailJSON), []byte(`"attachment_count":2`)) {
		t.Fatalf("expected attachment count in audit detail, got %s", log.DetailJSON)
	}
}

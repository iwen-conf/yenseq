package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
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

func seedScopedPayableLedgerForController(t *testing.T, db *gorm.DB, docID, docNo, warehouseID, supplierID, supplierName string, amountCents int64) string {
	t.Helper()

	now := time.Now().UTC()
	if err := db.Create(&entities.PurchaseInbound{
		ID:               docID,
		No:               docNo,
		Status:           shared.DocStatusCompleted,
		SupplierID:       supplierID,
		SupplierName:     supplierName,
		WarehouseID:      warehouseID,
		WarehouseName:    warehouseID,
		AmountTotalCents: amountCents,
		DueAt:            now.AddDate(0, 0, 7),
		OccurredAt:       now,
		CreatedBy:        "owner-1",
		CreatedAt:        now,
		ApprovedBy:       "owner-1",
		ApprovedAt:       now,
		CompletedAt:      now,
	}).Error; err != nil {
		t.Fatalf("seed purchase source doc: %v", err)
	}

	err := shared.CreateLedgerIfAbsent(context.Background(), sqlitepersist.NewGormQuerier(db), shared.CreateLedgerParams{
		Direction:        shared.SettlementDirectionPayable,
		CounterpartyType: shared.SettlementCounterpartySupplier,
		CounterpartyID:   supplierID,
		CounterpartyName: supplierName,
		SourceDocType:    "PurchaseInbound",
		SourceDocID:      docID,
		SourceDocNo:      docNo,
		AmountDueCents:   amountCents,
		DueAt:            now.AddDate(0, 0, 7),
		OccurredAt:       now,
		CreatedBy:        "owner-1",
	})
	if err != nil {
		t.Fatalf("seed scoped payable ledger: %v", err)
	}

	var ledger entities.SettlementLedger
	if err := db.First(&ledger, "source_doc_id = ?", docID).Error; err != nil {
		t.Fatalf("load scoped ledger: %v", err)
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
		setControllerAuthContext(c, "owner-1", "owner")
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

func TestSettlementListsRespectActorWarehouseScope(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementController(db)
	seedScopedPayableLedgerForController(t, db, "pi-scope-a", "PI-SCOPE-A", "wh_a", "supplier-a", "门店A供应商", 1200)
	seedScopedPayableLedgerForController(t, db, "pi-scope-b", "PI-SCOPE-B", "wh_b", "supplier-b", "门店B供应商", 3400)

	scopedActor := &authdomain.ActorScope{
		UserID:       "store-manager-a",
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		WarehouseIDs: []string{"wh_a"},
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "store-manager-a", "store_manager")
		c.Set(authdomain.CtxKeyActorScope, scopedActor)
		c.Next()
	})
	router.GET("/settlements/payables", ctrl.ListPayables)
	router.GET("/settlements/reconciliations/suppliers", ctrl.ListSupplierReconciliation)

	payablesReq := httptest.NewRequest(http.MethodGet, "/settlements/payables", nil)
	payablesResp := httptest.NewRecorder()
	router.ServeHTTP(payablesResp, payablesReq)
	if payablesResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from payables, got %d, body=%s", payablesResp.Code, payablesResp.Body.String())
	}
	var payablesPayload responses.Response[struct {
		Items []entities.SettlementLedger `json:"items"`
	}]
	if err := json.Unmarshal(payablesResp.Body.Bytes(), &payablesPayload); err != nil {
		t.Fatalf("decode payables response: %v", err)
	}
	if len(payablesPayload.Data.Items) != 1 || payablesPayload.Data.Items[0].SourceDocNo != "PI-SCOPE-A" {
		t.Fatalf("expected only warehouse A payable ledger, got %+v", payablesPayload.Data.Items)
	}

	summaryReq := httptest.NewRequest(http.MethodGet, "/settlements/reconciliations/suppliers", nil)
	summaryResp := httptest.NewRecorder()
	router.ServeHTTP(summaryResp, summaryReq)
	if summaryResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from supplier reconciliation, got %d, body=%s", summaryResp.Code, summaryResp.Body.String())
	}
	var summaryPayload responses.Response[struct {
		Items []struct {
			CounterpartyName string `json:"counterparty_name"`
			PayableDueCents  int64  `json:"payable_due_cents"`
		} `json:"items"`
	}]
	if err := json.Unmarshal(summaryResp.Body.Bytes(), &summaryPayload); err != nil {
		t.Fatalf("decode summary response: %v", err)
	}
	if len(summaryPayload.Data.Items) != 1 ||
		summaryPayload.Data.Items[0].CounterpartyName != "门店A供应商" ||
		summaryPayload.Data.Items[0].PayableDueCents != 1200 {
		t.Fatalf("expected only warehouse A supplier summary, got %+v", summaryPayload.Data.Items)
	}
}

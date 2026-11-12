package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	fixture "cloudpsi-backend/internal/usecase/supplychaintest"
	"github.com/gin-gonic/gin"
)

func TestCreatePurchaseInboundHTTPReplaysByIdempotencyKey(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	fixture.Seed(t, db)
	ctrl := &Controllers{
		purchaseInboundService: piService.New(
			sqlite.NewGormQuerier(db),
			sqlite.NewGormTxManager(db),
			repo.NewPurchaseInboundRepository(db),
			repo.NewStockMovementRepository(db),
		),
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, fixture.UserOwnerID, "owner")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID: fixture.UserOwnerID, BaseRole: "owner", Mode: authdomain.ScopeModeOrg,
			StoreIDs: []string{fixture.StoreAID}, WarehouseIDs: []string{fixture.WarehouseAID},
		})
		c.Next()
	})
	router.POST("/purchase-inbounds", ctrl.CreatePurchaseInbound)
	body := []byte(`{"supplier_name":"HTTP幂等供应商","lines":[{"product_code":"SKU-ALPHA","qty":2,"unit_price_cents":1000}]}`)
	missingKeyReq := httptest.NewRequest(http.MethodPost, "/purchase-inbounds", bytes.NewReader(body))
	missingKeyReq.Header.Set("Content-Type", "application/json")
	missingKeyResp := httptest.NewRecorder()
	router.ServeHTTP(missingKeyResp, missingKeyReq)
	if missingKeyResp.Code != http.StatusBadRequest {
		t.Fatalf("missing key status: want %d got %d", http.StatusBadRequest, missingKeyResp.Code)
	}
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/purchase-inbounds", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "http-purchase-create-1")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		if resp.Code != http.StatusCreated {
			t.Fatalf("request %d status: want %d got %d body=%s", i+1, http.StatusCreated, resp.Code, resp.Body.String())
		}
	}
	var count int64
	if err := db.Model(&entities.PurchaseInbound{}).Where("created_by = ? AND idempotency_key = ?", fixture.UserOwnerID, "http-purchase-create-1").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one HTTP-created purchase, got %d", count)
	}
}

func TestApprovePurchaseInboundHTTPReplaysActionResponse(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	fixture.Seed(t, db)
	ctrl := &Controllers{
		purchaseInboundService: piService.New(
			sqlite.NewGormQuerier(db),
			sqlite.NewGormTxManager(db),
			repo.NewPurchaseInboundRepository(db),
			repo.NewStockMovementRepository(db),
		),
	}
	scope := &authdomain.ActorScope{
		UserID: fixture.UserOwnerID, BaseRole: "owner", Mode: authdomain.ScopeModeOrg,
		StoreIDs: []string{fixture.StoreAID}, WarehouseIDs: []string{fixture.WarehouseAID},
	}
	serviceCtx := shared.WithActorScope(shared.WithActorRole(context.Background(), "owner"), scope)
	doc, err := ctrl.purchaseInboundService.CreateDraft(serviceCtx, piService.CreateDraftParams{
		CreatedBy: fixture.UserOwnerID, SupplierName: "动作幂等供应商",
		Lines: []piService.LineParam{{ProductCode: "SKU-ALPHA", Qty: 2, UnitPriceCents: 1000}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := ctrl.purchaseInboundService.Submit(serviceCtx, doc.ID, fixture.UserOwnerID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, fixture.UserOwnerID, "owner")
		c.Set(authdomain.CtxKeyActorScope, scope)
		c.Next()
	})
	router.POST("/purchase-inbounds/:id/approve", ctrl.ApprovePurchaseInbound)
	var firstData json.RawMessage
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/purchase-inbounds/"+doc.ID+"/approve", nil)
		req.Header.Set("Idempotency-Key", "http-purchase-approve-1")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("request %d status: want %d got %d body=%s", i+1, http.StatusOK, resp.Code, resp.Body.String())
		}
		var envelope struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode response %d: %v", i+1, err)
		}
		if i == 0 {
			firstData = append(json.RawMessage(nil), envelope.Data...)
		} else if !bytes.Equal(firstData, envelope.Data) {
			t.Fatalf("replayed response data differs: first=%s second=%s", firstData, envelope.Data)
		}
	}
	var movementCount int64
	if err := db.Model(&entities.StockMovement{}).Where("doc_id = ?", doc.ID).Count(&movementCount).Error; err != nil {
		t.Fatalf("count movements: %v", err)
	}
	if movementCount != 1 {
		t.Fatalf("expected one movement after replay, got %d", movementCount)
	}
	var ledgerCount int64
	if err := db.Model(&entities.SettlementLedger{}).Where("source_doc_id = ?", doc.ID).Count(&ledgerCount).Error; err != nil {
		t.Fatalf("count ledgers: %v", err)
	}
	if ledgerCount != 1 {
		t.Fatalf("expected one payable ledger after replay, got %d", ledgerCount)
	}
}

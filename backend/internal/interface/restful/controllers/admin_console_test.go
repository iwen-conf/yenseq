package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interface/restful/livesync"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func TestGetAdminConsoleSettingsReturnsDefaults(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "seller-1")
		c.Set("user_role", "seller")
		c.Next()
	})
	router.GET("/admin-console", ctrl.GetAdminConsoleSettings)

	req := httptest.NewRequest(http.MethodGet, "/admin-console", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"manage_users":true`)) {
		t.Fatalf("expected default owner/admin permissions, body=%s", resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"settlement_overdue_enabled":true`)) {
		t.Fatalf("expected default alert policy, body=%s", resp.Body.String())
	}
}

func TestDashboardAlertsRespectAdminConsolePolicies(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	ctrl.liveSyncHub = livesync.NewHub()
	events, unsubscribe := ctrl.liveSyncHub.Subscribe(context.Background())
	defer unsubscribe()

	productRepo := repo.NewProductRepository(db)
	if err := productRepo.Create(context.Background(), &entities.Product{
		ID:                "product-low-stock",
		Status:            "active",
		Name:              "低库存可乐",
		LowStockThreshold: 10,
		TaxMode:           "EXCLUSIVE",
	}); err != nil {
		t.Fatalf("create product: %v", err)
	}

	purchaseSvc := newDocumentExportPurchaseInboundService(db)
	pendingDoc, err := purchaseSvc.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "待审核供应商",
		Lines: []piService.LineParam{
			{ProductName: "待审核货品", Qty: 1, UnitPriceCents: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pending purchase: %v", err)
	}
	if _, err := purchaseSvc.Submit(context.Background(), pendingDoc.ID, "owner-1"); err != nil {
		t.Fatalf("submit pending purchase: %v", err)
	}

	if err := shared.CreateLedgerIfAbsent(context.Background(), sqlitepersist.NewGormQuerier(db), shared.CreateLedgerParams{
		Direction:        shared.SettlementDirectionReceivable,
		CounterpartyType: shared.SettlementCounterpartyCustomer,
		CounterpartyID:   "customer-old",
		CounterpartyName: "超期客户",
		SourceDocType:    "SalesOutbound",
		SourceDocID:      "so-old",
		SourceDocNo:      "SO-OLD",
		AmountDueCents:   1200,
		DueAt:            time.Now().UTC().AddDate(0, 0, -8),
		OccurredAt:       time.Now().UTC().AddDate(0, 0, -10),
		CreatedBy:        "owner-1",
	}); err != nil {
		t.Fatalf("seed old overdue ledger: %v", err)
	}
	if err := shared.CreateLedgerIfAbsent(context.Background(), sqlitepersist.NewGormQuerier(db), shared.CreateLedgerParams{
		Direction:        shared.SettlementDirectionReceivable,
		CounterpartyType: shared.SettlementCounterpartyCustomer,
		CounterpartyID:   "customer-new",
		CounterpartyName: "宽限客户",
		SourceDocType:    "SalesOutbound",
		SourceDocID:      "so-new",
		SourceDocNo:      "SO-NEW",
		AmountDueCents:   800,
		DueAt:            time.Now().UTC().AddDate(0, 0, -2),
		OccurredAt:       time.Now().UTC().AddDate(0, 0, -3),
		CreatedBy:        "owner-1",
	}); err != nil {
		t.Fatalf("seed new overdue ledger: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
		c.Next()
	})
	router.PATCH("/admin-console", ctrl.UpdateAdminConsoleSettings)
	router.GET("/dashboard/alerts", ctrl.GetDashboardAlerts)

	body := `{
		"permissions": {
			"owner": {"review_documents": true, "manage_master_data": true, "export_reports": true, "view_settlement": true, "manage_settlement": true, "view_audit": true, "manage_users": true},
			"admin": {"review_documents": true, "manage_master_data": true, "export_reports": true, "view_settlement": true, "manage_settlement": true, "view_audit": true, "manage_users": true},
			"buyer": {"review_documents": false, "manage_master_data": true, "export_reports": false, "view_settlement": false, "manage_settlement": false, "view_audit": false, "manage_users": false},
			"seller": {"review_documents": false, "manage_master_data": true, "export_reports": false, "view_settlement": false, "manage_settlement": false, "view_audit": false, "manage_users": false},
			"warehouse_clerk": {"review_documents": false, "manage_master_data": false, "export_reports": false, "view_settlement": false, "manage_settlement": false, "view_audit": false, "manage_users": false},
			"auditor": {"review_documents": false, "manage_master_data": false, "export_reports": true, "view_settlement": true, "manage_settlement": false, "view_audit": true, "manage_users": false}
		},
		"alerts": {
			"low_stock_enabled": false,
			"pending_review_enabled": false,
			"settlement_overdue_enabled": true,
			"settlement_overdue_grace_days": 5
		}
	}`
	updateReq := httptest.NewRequest(http.MethodPatch, "/admin-console", strings.NewReader(body))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", updateResp.Code, updateResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeConsole, scopeDashboard})

	alertReq := httptest.NewRequest(http.MethodGet, "/dashboard/alerts?limit=10", nil)
	alertResp := httptest.NewRecorder()
	router.ServeHTTP(alertResp, alertReq)
	if alertResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", alertResp.Code, alertResp.Body.String())
	}

	var payload struct {
		Data struct {
			Items []dashboardAlert `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(alertResp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode alerts response: %v", err)
	}
	if len(payload.Data.Items) != 1 {
		t.Fatalf("expected only one alert, got %+v", payload.Data.Items)
	}
	if payload.Data.Items[0].Type != "SETTLEMENT_OVERDUE" || payload.Data.Items[0].EntityID == "" {
		t.Fatalf("unexpected alerts: %+v", payload.Data.Items)
	}
	if payload.Data.Items[0].Title != "SO-OLD 已逾期" {
		t.Fatalf("expected only old overdue alert, got %+v", payload.Data.Items[0])
	}
}

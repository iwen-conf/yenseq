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
		setControllerAuthContext(c, "seller-1", "seller")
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

func TestAISettingsCanBeSavedAndLoaded(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.GET("/admin-console/ai-settings", ctrl.GetAISettings)
	router.PATCH("/admin-console/ai-settings", ctrl.UpdateAISettings)

	getReq := httptest.NewRequest(http.MethodGet, "/admin-console/ai-settings", nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", getResp.Code, getResp.Body.String())
	}
	if !bytes.Contains(getResp.Body.Bytes(), []byte(`"protocol":"chat"`)) {
		t.Fatalf("expected default chat protocol, body=%s", getResp.Body.String())
	}

	updateReq := httptest.NewRequest(
		http.MethodPatch,
		"/admin-console/ai-settings",
		strings.NewReader(`{"protocol":"response","base_url":"https://llm.example.com/v1","model":"gpt-test"}`),
	)
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without api key, got %d, body=%s", updateResp.Code, updateResp.Body.String())
	}
	if !bytes.Contains(updateResp.Body.Bytes(), []byte(`AI_API_KEY_REQUIRED`)) {
		t.Fatalf("expected api key validation error, body=%s", updateResp.Body.String())
	}

	updateReq = httptest.NewRequest(
		http.MethodPatch,
		"/admin-console/ai-settings",
		strings.NewReader(`{"protocol":"response","base_url":"https://llm.example.com/v1","api_key":"sk-test","model":"gpt-test"}`),
	)
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp = httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", updateResp.Code, updateResp.Body.String())
	}
	if !bytes.Contains(updateResp.Body.Bytes(), []byte(`"base_url":"https://llm.example.com/v1"`)) ||
		!bytes.Contains(updateResp.Body.Bytes(), []byte(`"api_key":"sk-test"`)) ||
		!bytes.Contains(updateResp.Body.Bytes(), []byte(`"model":"gpt-test"`)) {
		t.Fatalf("expected saved ai settings, body=%s", updateResp.Body.String())
	}
}

func TestOnePassKeySettingsCanBeSavedAndLoaded(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.GET("/admin-console/onepasskey-settings", ctrl.GetOnePassKeySettings)
	router.PATCH("/admin-console/onepasskey-settings", ctrl.UpdateOnePassKeySettings)

	getReq := httptest.NewRequest(http.MethodGet, "/admin-console/onepasskey-settings", nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", getResp.Code, getResp.Body.String())
	}
	if !bytes.Contains(getResp.Body.Bytes(), []byte(`"user_id":"X-HC-User-ID"`)) ||
		!bytes.Contains(getResp.Body.Bytes(), []byte(`"subject_prefix":"onepasskey:"`)) {
		t.Fatalf("expected default onepasskey settings, body=%s", getResp.Body.String())
	}

	updateReq := httptest.NewRequest(
		http.MethodPatch,
		"/admin-console/onepasskey-settings",
		strings.NewReader(`{
			"enabled": false,
			"headers": {"user_id":"X-Test-User","user_role":"X-Test-Role","device_id":"X-Test-Device"},
			"role_mapping": {"admin":"operations_lead","normal":"store_clerk","first_user":"admin"},
			"subject_prefix":"opk:",
			"email_domain":"opk.local"
		}`),
	)
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", updateResp.Code, updateResp.Body.String())
	}
	if !bytes.Contains(updateResp.Body.Bytes(), []byte(`"enabled":false`)) ||
		!bytes.Contains(updateResp.Body.Bytes(), []byte(`"user_id":"X-Test-User"`)) ||
		!bytes.Contains(updateResp.Body.Bytes(), []byte(`"admin":"operations_lead"`)) {
		t.Fatalf("expected saved onepasskey settings, body=%s", updateResp.Body.String())
	}
}

func TestListAIModelsUsesSubmittedBaseURL(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	modelServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Fatalf("unexpected model path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-model-list" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"z-model"},{"id":"a-model"}]}`))
	}))
	defer modelServer.Close()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.POST("/admin-console/ai-settings/models", ctrl.ListAIModels)

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin-console/ai-settings/models",
		strings.NewReader(`{"protocol":"chat","base_url":"`+modelServer.URL+`/v1","api_key":"sk-model-list"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"id":"a-model"`)) ||
		!bytes.Contains(resp.Body.Bytes(), []byte(`"id":"z-model"`)) {
		t.Fatalf("expected model ids, body=%s", resp.Body.String())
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
		setControllerAuthContext(c, "owner-1", "owner")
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

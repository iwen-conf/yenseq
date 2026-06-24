package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func seedScopedSalesOutbound(t *testing.T, db *gorm.DB, id, no, warehouseID string) {
	t.Helper()

	now := time.Now().UTC()
	if err := db.Create(&entities.SalesOutbound{
		ID:               id,
		No:               no,
		Status:           shared.DocStatusDraft,
		CustomerID:       "customer-" + id,
		CustomerName:     "客户 " + no,
		WarehouseID:      warehouseID,
		WarehouseName:    warehouseID,
		AmountTotalCents: 1000,
		DueAt:            now.AddDate(0, 0, 7),
		OccurredAt:       now,
		CreatedBy:        "owner-1",
		CreatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed sales outbound: %v", err)
	}
}

func TestSalesOutboundsRespectActorWarehouseScope(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := &Controllers{salesOutboundService: newDocumentExportSalesOutboundService(db)}
	seedScopedSalesOutbound(t, db, "so-scope-a", "SO-SCOPE-A", "wh_a")
	seedScopedSalesOutbound(t, db, "so-scope-b", "SO-SCOPE-B", "wh_b")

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
	router.GET("/sales-outbounds", ctrl.ListSalesOutbounds)
	router.GET("/sales-outbounds/:id", ctrl.GetSalesOutbound)
	router.GET("/sales-outbounds/:id/export", ctrl.ExportSalesOutbound)

	listReq := httptest.NewRequest(http.MethodGet, "/sales-outbounds", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from list, got %d, body=%s", listResp.Code, listResp.Body.String())
	}
	var listPayload responses.Response[struct {
		Items []entities.SalesOutbound `json:"items"`
	}]
	if err := json.Unmarshal(listResp.Body.Bytes(), &listPayload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listPayload.Data.Items) != 1 || listPayload.Data.Items[0].No != "SO-SCOPE-A" {
		t.Fatalf("expected only warehouse A sales outbound, got %+v", listPayload.Data.Items)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/sales-outbounds/so-scope-b", nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusNotFound {
		t.Fatalf("expected scoped warehouse B document to be hidden, got %d, body=%s", getResp.Code, getResp.Body.String())
	}

	exportReq := httptest.NewRequest(http.MethodGet, "/sales-outbounds/so-scope-b/export", nil)
	exportResp := httptest.NewRecorder()
	router.ServeHTTP(exportResp, exportReq)
	if exportResp.Code != http.StatusNotFound {
		t.Fatalf("expected scoped warehouse B export to be hidden, got %d, body=%s", exportResp.Code, exportResp.Body.String())
	}
}

func TestWarehousesRespectActorWarehouseScope(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	now := time.Now().UTC()
	if err := db.Create(&entities.Warehouse{
		ID:        "wh_scope_a",
		Status:    "active",
		Name:      "仓库 A",
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed warehouse A: %v", err)
	}
	if err := db.Create(&entities.Warehouse{
		ID:        "wh_scope_b",
		Status:    "active",
		Name:      "仓库 B",
		CreatedAt: now.Add(time.Second),
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed warehouse B: %v", err)
	}
	ctrl := &Controllers{
		inventoryService: inventoryService.New(
			sqlitepersist.NewGormQuerier(db),
			repo.NewWarehouseRepository(db),
			repo.NewStockMovementRepository(db),
		),
	}
	scopedActor := &authdomain.ActorScope{
		UserID:       "store-manager-a",
		BaseRole:     "store_manager",
		Mode:         authdomain.ScopeModeOrg,
		WarehouseIDs: []string{"wh_scope_a"},
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "store-manager-a", "store_manager")
		c.Set(authdomain.CtxKeyActorScope, scopedActor)
		c.Next()
	})
	router.GET("/warehouses", ctrl.ListWarehouses)

	req := httptest.NewRequest(http.MethodGet, "/warehouses", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 from warehouses, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[struct {
		Items []entities.Warehouse `json:"items"`
	}]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode warehouses response: %v", err)
	}
	if len(payload.Data.Items) != 1 || payload.Data.Items[0].ID != "wh_scope_a" {
		t.Fatalf("expected only scoped warehouse A, got %+v", payload.Data.Items)
	}
}

func TestWarehouseCRUDAndReferenceGuard(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "owner-1",
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.POST("/warehouses", ctrl.CreateWarehouse)
	router.PATCH("/warehouses/:id", ctrl.UpdateWarehouse)
	router.DELETE("/warehouses/:id", ctrl.DeleteWarehouse)

	createReq := httptest.NewRequest(http.MethodPost, "/warehouses", bytes.NewBufferString(`{"name":"新增仓库","remark":"临时周转","status":"active"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 from create warehouse, got %d body=%s", createResp.Code, createResp.Body.String())
	}
	var createPayload responses.Response[entities.Warehouse]
	if err := json.Unmarshal(createResp.Body.Bytes(), &createPayload); err != nil {
		t.Fatalf("decode create warehouse response: %v", err)
	}
	if createPayload.Data.ID == "" || createPayload.Data.Name != "新增仓库" {
		t.Fatalf("unexpected created warehouse: %+v", createPayload.Data)
	}

	updateReq := httptest.NewRequest(http.MethodPatch, "/warehouses/"+createPayload.Data.ID, bytes.NewBufferString(`{"name":"更新仓库","remark":"正式使用","status":"inactive"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from update warehouse, got %d body=%s", updateResp.Code, updateResp.Body.String())
	}
	var updatePayload responses.Response[entities.Warehouse]
	if err := json.Unmarshal(updateResp.Body.Bytes(), &updatePayload); err != nil {
		t.Fatalf("decode update warehouse response: %v", err)
	}
	if updatePayload.Data.Name != "更新仓库" || updatePayload.Data.Status != "inactive" {
		t.Fatalf("unexpected updated warehouse: %+v", updatePayload.Data)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/warehouses/"+createPayload.Data.ID, nil)
	deleteResp := httptest.NewRecorder()
	router.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from delete warehouse, got %d body=%s", deleteResp.Code, deleteResp.Body.String())
	}

	now := time.Now().UTC()
	if err := db.Create(&entities.Warehouse{
		ID:        "wh_ref_guard",
		Status:    "active",
		Name:      "引用保护仓",
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed referenced warehouse: %v", err)
	}
	seedScopedSalesOutbound(t, db, "so-warehouse-ref", "SO-WH-REF", "wh_ref_guard")
	deleteRefReq := httptest.NewRequest(http.MethodDelete, "/warehouses/wh_ref_guard", nil)
	deleteRefResp := httptest.NewRecorder()
	router.ServeHTTP(deleteRefResp, deleteRefReq)
	if deleteRefResp.Code != http.StatusConflict {
		t.Fatalf("expected 409 when warehouse has references, got %d body=%s", deleteRefResp.Code, deleteRefResp.Body.String())
	}
}

func TestDashboardOverviewRespectsActorWarehouseScope(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	now := time.Now().UTC()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed dashboard scope data: %v", err)
		}
	}

	mustCreate(&entities.SalesOutbound{
		ID:               "so-dashboard-a",
		No:               "SO-DASHBOARD-A",
		Status:           shared.DocStatusCompleted,
		CustomerName:     "客户 A",
		WarehouseID:      "wh_dashboard_a",
		WarehouseName:    "仓库 A",
		AmountTotalCents: 2000,
		OccurredAt:       now,
		CreatedBy:        "manager-a",
		CreatedAt:        now,
		CompletedAt:      now,
	})
	mustCreate(&entities.SalesOutboundLine{
		ID:                   "sol-dashboard-a",
		SalesOutboundID:      "so-dashboard-a",
		ProductID:            "product-dashboard-a",
		ProductName:          "商品 A",
		Qty:                  2,
		UnitPriceCents:       1000,
		LineSubtotalCents:    2000,
		LineTotalCents:       2000,
		LineCostCents:        800,
		LineGrossProfitCents: 1200,
		CreatedAt:            now,
	})
	mustCreate(&entities.SalesOutbound{
		ID:               "so-dashboard-b",
		No:               "SO-DASHBOARD-B",
		Status:           shared.DocStatusCompleted,
		CustomerName:     "客户 B",
		WarehouseID:      "wh_dashboard_b",
		WarehouseName:    "仓库 B",
		AmountTotalCents: 9000,
		OccurredAt:       now.Add(time.Minute),
		CreatedBy:        "manager-b",
		CreatedAt:        now,
		CompletedAt:      now,
	})
	mustCreate(&entities.SalesOutboundLine{
		ID:                   "sol-dashboard-b",
		SalesOutboundID:      "so-dashboard-b",
		ProductID:            "product-dashboard-b",
		ProductName:          "商品 B",
		Qty:                  3,
		UnitPriceCents:       3000,
		LineSubtotalCents:    9000,
		LineTotalCents:       9000,
		LineCostCents:        3000,
		LineGrossProfitCents: 6000,
		CreatedAt:            now,
	})

	ctrl := newDataController(db)
	scopedActor := &authdomain.ActorScope{
		UserID:       "warehouse-manager-a",
		BaseRole:     "warehouse_clerk",
		Mode:         authdomain.ScopeModeOrg,
		WarehouseIDs: []string{"wh_dashboard_a"},
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "warehouse-manager-a", "warehouse_clerk")
		c.Set(authdomain.CtxKeyActorScope, scopedActor)
		c.Next()
	})
	router.GET("/dashboard/overview", ctrl.GetDashboardOverview)

	req := httptest.NewRequest(http.MethodGet, "/dashboard/overview", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 from dashboard overview, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[struct {
		Metrics         dashboardMetrics          `json:"metrics"`
		RecentDocuments []dashboardRecentDocument `json:"recent_documents"`
	}]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode dashboard overview response: %v", err)
	}
	if payload.Data.Metrics.SalesAmount30dCents != 2000 || payload.Data.Metrics.GrossProfit30dCents != 1200 {
		t.Fatalf("expected only warehouse A metrics, got %+v", payload.Data.Metrics)
	}
	if len(payload.Data.RecentDocuments) != 1 || payload.Data.RecentDocuments[0].DocNo != "SO-DASHBOARD-A" {
		t.Fatalf("expected only warehouse A recent document, got %+v", payload.Data.RecentDocuments)
	}
}

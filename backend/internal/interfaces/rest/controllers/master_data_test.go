package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/persistence/sqlite/repository"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func openControllerTestDB(t *testing.T) *gorm.DB {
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

func newDataController(db *gorm.DB) *Controllers {
	return &Controllers{
		db: db,
		repos: Repos{
			Warehouses:     repo.NewWarehouseRepository(db),
			Products:       repo.NewProductRepository(db),
			Suppliers:      repo.NewSupplierRepository(db),
			Customers:      repo.NewCustomerRepository(db),
			StockMovements: repo.NewStockMovementRepository(db),
		},
	}
}

func TestCreateAndUpdateProduct(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/products", ctrl.CreateProduct)
	router.PATCH("/products/:id", ctrl.UpdateProduct)
	router.GET("/products", ctrl.ListProducts)

	createBody := `{"name":"经典可乐","sku_code":"COLA-001","default_purchase_price_cents":320,"default_sale_price_cents":450,"low_stock_threshold":8}`
	createReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)

	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", createResp.Code, createResp.Body.String())
	}

	var created struct {
		Data entities.Product `json:"data"`
	}
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Data.Name != "经典可乐" || created.Data.LowStockThreshold != 8 {
		t.Fatalf("unexpected created product: %+v", created.Data)
	}

	updateBody := `{"name":"经典可乐升级款","sku_code":"COLA-001","default_purchase_price_cents":360,"default_sale_price_cents":520,"low_stock_threshold":12}`
	updateReq := httptest.NewRequest(http.MethodPatch, "/products/"+created.Data.ID, bytes.NewBufferString(updateBody))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)

	if updateResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", updateResp.Code, updateResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/products", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from list, got %d, body=%s", listResp.Code, listResp.Body.String())
	}
	if !bytes.Contains(listResp.Body.Bytes(), []byte("经典可乐升级款")) {
		t.Fatalf("list response missing updated product: %s", listResp.Body.String())
	}
}

func TestDashboardOverviewAndAlerts(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	productRepo := repo.NewProductRepository(db)
	if err := productRepo.Create(context.Background(), &entities.Product{
		ID:                "product-cola",
		Status:            "active",
		Name:              "预警可乐",
		LowStockThreshold: 10,
		TaxMode:           "EXCLUSIVE",
	}); err != nil {
		t.Fatalf("create product: %v", err)
	}

	purchaseSvc := piUC.NewService(db)
	salesSvc := soUC.NewService(db)

	purchaseDoc, err := purchaseSvc.CreateDraft(context.Background(), piUC.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "杭州供应商",
		Lines: []piUC.LineParam{
			{ProductName: "预警可乐", Qty: 5, UnitPriceCents: 320},
		},
	})
	if err != nil {
		t.Fatalf("create purchase draft: %v", err)
	}
	if _, err := purchaseSvc.Submit(context.Background(), purchaseDoc.ID, "owner-1"); err != nil {
		t.Fatalf("submit purchase: %v", err)
	}
	if _, err := purchaseSvc.Approve(context.Background(), purchaseDoc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve purchase: %v", err)
	}

	salesDoc, err := salesSvc.CreateDraft(context.Background(), soUC.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "杭州客户",
		Lines: []soUC.LineParam{
			{ProductName: "预警可乐", Qty: 2, UnitPriceCents: 500},
		},
	})
	if err != nil {
		t.Fatalf("create sales draft: %v", err)
	}
	if _, err := salesSvc.Submit(context.Background(), salesDoc.ID, "owner-1"); err != nil {
		t.Fatalf("submit sales: %v", err)
	}
	if _, err := salesSvc.Approve(context.Background(), salesDoc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve sales: %v", err)
	}

	pendingDoc, err := purchaseSvc.CreateDraft(context.Background(), piUC.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "待审核供应商",
		Lines: []piUC.LineParam{
			{ProductName: "待审核货品", Qty: 1, UnitPriceCents: 100},
		},
	})
	if err != nil {
		t.Fatalf("create pending purchase draft: %v", err)
	}
	if _, err := purchaseSvc.Submit(context.Background(), pendingDoc.ID, "owner-1"); err != nil {
		t.Fatalf("submit pending purchase: %v", err)
	}

	router := gin.New()
	router.GET("/dashboard/overview", ctrl.GetDashboardOverview)
	router.GET("/dashboard/alerts", ctrl.GetDashboardAlerts)

	overviewReq := httptest.NewRequest(http.MethodGet, "/dashboard/overview", nil)
	overviewResp := httptest.NewRecorder()
	router.ServeHTTP(overviewResp, overviewReq)
	if overviewResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", overviewResp.Code, overviewResp.Body.String())
	}
	if !bytes.Contains(overviewResp.Body.Bytes(), []byte(`"pending_review_count":1`)) {
		t.Fatalf("overview missing pending review metric: %s", overviewResp.Body.String())
	}
	if !bytes.Contains(overviewResp.Body.Bytes(), []byte(`"sales_amount_30d_cents":1000`)) {
		t.Fatalf("overview missing sales amount metric: %s", overviewResp.Body.String())
	}
	if !bytes.Contains(overviewResp.Body.Bytes(), []byte(`"gross_profit_30d_cents":360`)) {
		t.Fatalf("overview missing gross profit metric: %s", overviewResp.Body.String())
	}

	alertReq := httptest.NewRequest(http.MethodGet, "/dashboard/alerts", nil)
	alertResp := httptest.NewRecorder()
	router.ServeHTTP(alertResp, alertReq)
	if alertResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", alertResp.Code, alertResp.Body.String())
	}
	if !bytes.Contains(alertResp.Body.Bytes(), []byte("LOW_STOCK")) || !bytes.Contains(alertResp.Body.Bytes(), []byte("PENDING_REVIEW")) {
		t.Fatalf("alerts response missing expected alerts: %s", alertResp.Body.String())
	}
}

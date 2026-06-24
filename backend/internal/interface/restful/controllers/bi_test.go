package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func seedBIFacts(t *testing.T, db *gorm.DB) {
	t.Helper()

	now := time.Date(2026, 5, 29, 12, 0, 0, 0, time.UTC)
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed bi fact: %v", err)
		}
	}

	categoryParent := (*string)(nil)
	mustCreate(&entities.ProductCategory{
		ID:        "cat_drink",
		ParentID:  categoryParent,
		Code:      "drink",
		Name:      "饮料",
		Path:      "/drink",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	})

	if err := db.Model(&entities.Product{}).Where("id = ?", supplychaintest.ProductAlphaID).Updates(map[string]any{
		"category_id":   "cat_drink",
		"category_name": "饮料",
		"updated_at":    now,
	}).Error; err != nil {
		t.Fatalf("update product alpha category: %v", err)
	}
	if err := db.Model(&entities.Product{}).Where("id = ?", supplychaintest.ProductBetaID).Updates(map[string]any{
		"category_id":   "cat_drink",
		"category_name": "饮料",
		"updated_at":    now,
	}).Error; err != nil {
		t.Fatalf("update product beta category: %v", err)
	}

	for _, wh := range []entities.Warehouse{
		{ID: supplychaintest.WarehouseAID, Status: "active", Name: "Store A WH", CreatedAt: now, UpdatedAt: now},
		{ID: supplychaintest.WarehouseBID, Status: "active", Name: "Store B WH", CreatedAt: now, UpdatedAt: now},
	} {
		item := wh
		mustCreate(&item)
	}

	storeAID := supplychaintest.StoreAID
	storeBID := supplychaintest.StoreBID
	orgStoreAID := supplychaintest.OrgStoreAID
	orgStoreBID := supplychaintest.OrgStoreBID

	mustCreate(&entities.SalesOutbound{
		ID:                 "so_a",
		No:                 "SO-A",
		Status:             "COMPLETED",
		CustomerID:         "customer_a",
		CustomerName:       "客户A",
		StoreID:            &storeAID,
		OrgNodeID:          &orgStoreAID,
		WarehouseID:        supplychaintest.WarehouseAID,
		WarehouseName:      "Store A WH",
		AmountExclTaxCents: 3000,
		AmountTotalCents:   3000,
		OccurredAt:         now.Add(-48 * time.Hour),
		CreatedBy:          supplychaintest.UserManagerA,
		CreatedAt:          now,
		CompletedAt:        now,
	})
	mustCreate(&entities.SalesOutboundLine{
		ID:                "sol_a",
		SalesOutboundID:   "so_a",
		ProductID:         supplychaintest.ProductAlphaID,
		ProductName:       "Alpha",
		Qty:               2,
		UnitPriceCents:    1500,
		LineSubtotalCents: 3000,
		LineTotalCents:    3000,
		CreatedAt:         now,
	})
	mustCreate(&entities.SalesOutbound{
		ID:                 "so_b",
		No:                 "SO-B",
		Status:             "COMPLETED",
		CustomerID:         "customer_b",
		CustomerName:       "客户B",
		StoreID:            &storeBID,
		OrgNodeID:          &orgStoreBID,
		WarehouseID:        supplychaintest.WarehouseBID,
		WarehouseName:      "Store B WH",
		AmountExclTaxCents: 6000,
		AmountTotalCents:   6000,
		OccurredAt:         now.Add(-24 * time.Hour),
		CreatedBy:          supplychaintest.UserManagerB,
		CreatedAt:          now,
		CompletedAt:        now,
	})
	mustCreate(&entities.SalesOutboundLine{
		ID:                "sol_b",
		SalesOutboundID:   "so_b",
		ProductID:         supplychaintest.ProductBetaID,
		ProductName:       "Beta",
		Qty:               3,
		UnitPriceCents:    2000,
		LineSubtotalCents: 6000,
		LineTotalCents:    6000,
		CreatedAt:         now,
	})

	mustCreate(&entities.PurchaseInbound{
		ID:                 "pi_a",
		No:                 "PI-A",
		Status:             "COMPLETED",
		SupplierID:         "supplier_a",
		SupplierName:       "供应商A",
		StoreID:            &storeAID,
		OrgNodeID:          &orgStoreAID,
		WarehouseID:        supplychaintest.WarehouseAID,
		WarehouseName:      "Store A WH",
		AmountExclTaxCents: 2000,
		AmountTotalCents:   2000,
		OccurredAt:         now.Add(-72 * time.Hour),
		CreatedBy:          supplychaintest.UserManagerA,
		CreatedAt:          now,
		CompletedAt:        now,
	})
	mustCreate(&entities.PurchaseInboundLine{
		ID:                "pil_a",
		PurchaseInboundID: "pi_a",
		ProductID:         supplychaintest.ProductAlphaID,
		ProductName:       "Alpha",
		Qty:               2,
		UnitPriceCents:    1000,
		LineSubtotalCents: 2000,
		LineTotalCents:    2000,
		CreatedAt:         now,
	})
	mustCreate(&entities.PurchaseInbound{
		ID:                 "pi_b",
		No:                 "PI-B",
		Status:             "COMPLETED",
		SupplierID:         "supplier_b",
		SupplierName:       "供应商B",
		StoreID:            &storeBID,
		OrgNodeID:          &orgStoreBID,
		WarehouseID:        supplychaintest.WarehouseBID,
		WarehouseName:      "Store B WH",
		AmountExclTaxCents: 4000,
		AmountTotalCents:   4000,
		OccurredAt:         now.Add(-24 * time.Hour),
		CreatedBy:          supplychaintest.UserManagerB,
		CreatedAt:          now,
		CompletedAt:        now,
	})
	mustCreate(&entities.PurchaseInboundLine{
		ID:                "pil_b",
		PurchaseInboundID: "pi_b",
		ProductID:         supplychaintest.ProductBetaID,
		ProductName:       "Beta",
		Qty:               2,
		UnitPriceCents:    2000,
		LineSubtotalCents: 4000,
		LineTotalCents:    4000,
		CreatedAt:         now,
	})

	mustCreate(&entities.StockMovement{
		ID:            "sm_a",
		MovementType:  "INBOUND_PURCHASE",
		StoreID:       &storeAID,
		OrgNodeID:     &orgStoreAID,
		WarehouseID:   supplychaintest.WarehouseAID,
		ProductID:     supplychaintest.ProductAlphaID,
		QtyDelta:      5,
		UnitCostCents: 1000,
		DocType:       "PurchaseInbound",
		DocID:         "pi_a",
		DocNo:         "PI-A",
		OccurredAt:    now.Add(-72 * time.Hour),
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     now,
	})
	mustCreate(&entities.StockMovement{
		ID:            "sm_b",
		MovementType:  "INBOUND_PURCHASE",
		StoreID:       &storeBID,
		OrgNodeID:     &orgStoreBID,
		WarehouseID:   supplychaintest.WarehouseBID,
		ProductID:     supplychaintest.ProductBetaID,
		QtyDelta:      7,
		UnitCostCents: 2000,
		DocType:       "PurchaseInbound",
		DocID:         "pi_b",
		DocNo:         "PI-B",
		OccurredAt:    now.Add(-24 * time.Hour),
		CreatedBy:     supplychaintest.UserManagerB,
		CreatedAt:     now,
	})
}

func TestBISalesStoreScopeIsolation(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_sales_scope")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerA,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreAID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.GET("/bi/sales", ctrl.GetBISales)

	req := httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=store&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 1 {
		t.Fatalf("expected 1 series row, got %+v", payload.Data.Series)
	}
	if payload.Data.Series[0].Key != supplychaintest.StoreAID || payload.Data.Series[0].ValueCents != 3000 {
		t.Fatalf("unexpected store scoped sales: %+v", payload.Data.Series[0])
	}
}

func TestBISalesWarehouseOnlyScopeIsolation(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_sales_warehouse_scope")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:       "warehouse-manager-a",
			BaseRole:     "warehouse_clerk",
			Mode:         authdomain.ScopeModeOrg,
			WarehouseIDs: []string{supplychaintest.WarehouseAID},
		})
		c.Next()
	})
	router.GET("/bi/sales", ctrl.GetBISales)

	req := httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=store&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 1 {
		t.Fatalf("expected 1 warehouse-scoped series row, got %+v", payload.Data.Series)
	}
	if payload.Data.Series[0].Key != supplychaintest.StoreAID || payload.Data.Series[0].ValueCents != 3000 {
		t.Fatalf("unexpected warehouse scoped sales: %+v", payload.Data.Series[0])
	}
}

func TestBISalesGlobalActorSeesAllStores(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_sales_global")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserOwnerID,
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.GET("/bi/sales", ctrl.GetBISales)

	req := httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=store&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 2 {
		t.Fatalf("expected 2 store rows, got %+v", payload.Data.Series)
	}
	if payload.Data.Series[0].ValueCents+payload.Data.Series[1].ValueCents != 9000 {
		t.Fatalf("unexpected summed sales value: %+v", payload.Data.Series)
	}
}

func TestBISalesTimeBucketMonth(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_sales_time")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserOwnerID,
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.GET("/bi/sales", ctrl.GetBISales)

	req := httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=time&bucket=month&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 1 {
		t.Fatalf("expected 1 monthly bucket, got %+v", payload.Data.Series)
	}
	if payload.Data.Series[0].ValueCents != 9000 || payload.Data.Series[0].Bucket == nil {
		t.Fatalf("unexpected monthly bucket: %+v", payload.Data.Series[0])
	}
}

func TestBIPurchaseSupplierDimension(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_purchase_supplier")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserOwnerID,
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.GET("/bi/purchase", ctrl.GetBIPurchase)

	req := httptest.NewRequest(http.MethodGet, "/bi/purchase?group_by=supplier&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 2 {
		t.Fatalf("expected 2 supplier rows, got %+v", payload.Data.Series)
	}
}

func TestBIInventoryCategoryDimensionScoped(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_inventory_category")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerB,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreBID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreBID},
		})
		c.Next()
	})
	router.GET("/bi/inventory", ctrl.GetBIInventory)

	req := httptest.NewRequest(http.MethodGet, "/bi/inventory?group_by=category&from=2026-05-01&to=2026-06-01", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data biSeriesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Data.Series) != 1 {
		t.Fatalf("expected 1 category row, got %+v", payload.Data.Series)
	}
	if payload.Data.Series[0].Qty != 7 || payload.Data.Series[0].Label != "饮料" {
		t.Fatalf("unexpected scoped inventory category row: %+v", payload.Data.Series[0])
	}
}

func TestBIRejectsUnsupportedDimensionAndBucket(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := supplychaintest.OpenDB(t, "bi_invalid")
	supplychaintest.Seed(t, db)
	seedBIFacts(t, db)
	ctrl := newDataController(db)

	router := gin.New()
	router.GET("/bi/sales", ctrl.GetBISales)

	req := httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=warehouse", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported dimension, got %d body=%s", resp.Code, resp.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/bi/sales?group_by=time&bucket=quarter", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported bucket, got %d body=%s", resp.Code, resp.Body.String())
	}
}

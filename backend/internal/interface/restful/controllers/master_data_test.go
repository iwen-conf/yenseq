package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	biService "cloudpsi-backend/internal/usecase/bi"
	dashboardService "cloudpsi-backend/internal/usecase/dashboard"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	orgmanagementService "cloudpsi-backend/internal/usecase/orgmanagement"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	"cloudpsi-backend/internal/usecase/shared"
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
	adminConsoleService := adminconsoleService.New(sqlite.NewGormQuerier(db))
	if srv, ok := adminConsoleService.(*adminconsoleService.Service); ok {
		srv.WithAIModelLister(adminconsoleService.AIModelListerFunc(func(ctx context.Context, settings shared.AISettings) ([]string, error) {
			return llmclient.ListModels(ctx, llmclient.Config{
				Provider: settings.Protocol,
				Endpoint: settings.BaseURL,
				Model:    settings.Model,
				APIKey:   settings.APIKey,
			}, nil)
		}))
	}
	warehouses := repo.NewWarehouseRepository(db)
	stockMovements := repo.NewStockMovementRepository(db)
	productCategories := repo.NewProductCategoryRepository(db)
	products := repo.NewProductRepository(db)
	suppliers := repo.NewSupplierRepository(db)
	supplierProducts := repo.NewSupplierProductRepository(db)
	customers := repo.NewCustomerRepository(db)
	return &Controllers{
		adminConsoleService: adminConsoleService,
		dashboardService:    dashboardService.New(sqlite.NewGormQuerier(db), adminConsoleService),
		biService:           biService.New(sqlite.NewGormQuerier(db)),
		inventoryService:    inventoryService.New(sqlite.NewGormQuerier(db), warehouses, stockMovements),
		masterDataService:   masterdataService.New(products, productCategories, suppliers, supplierProducts, customers),
		orgManagementService: orgmanagementService.New(
			sqlite.NewGormQuerier(db),
			sqlite.NewGormTxManager(db),
		),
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

func TestDeleteProductRejectsBusinessReferences(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/products", ctrl.CreateProduct)
	router.DELETE("/products/:id", ctrl.DeleteProduct)
	router.POST("/suppliers", ctrl.CreateSupplier)
	router.POST("/suppliers/:id/products", ctrl.SaveSupplierProduct)

	unusedResp := httptest.NewRecorder()
	unusedReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"可删除商品","sku_code":"DEL-001"}`))
	unusedReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(unusedResp, unusedReq)
	if unusedResp.Code != http.StatusCreated {
		t.Fatalf("create unused product: status=%d body=%s", unusedResp.Code, unusedResp.Body.String())
	}
	var unused struct {
		Data entities.Product `json:"data"`
	}
	if err := json.Unmarshal(unusedResp.Body.Bytes(), &unused); err != nil {
		t.Fatalf("decode unused product: %v", err)
	}
	deleteUnusedReq := httptest.NewRequest(http.MethodDelete, "/products/"+unused.Data.ID, nil)
	deleteUnusedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteUnusedResp, deleteUnusedReq)
	if deleteUnusedResp.Code != http.StatusOK {
		t.Fatalf("delete unused product: status=%d body=%s", deleteUnusedResp.Code, deleteUnusedResp.Body.String())
	}

	productResp := httptest.NewRecorder()
	productReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"协议商品","sku_code":"LOCK-001"}`))
	productReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(productResp, productReq)
	if productResp.Code != http.StatusCreated {
		t.Fatalf("create referenced product: status=%d body=%s", productResp.Code, productResp.Body.String())
	}
	var product struct {
		Data entities.Product `json:"data"`
	}
	if err := json.Unmarshal(productResp.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode product: %v", err)
	}

	supplierResp := httptest.NewRecorder()
	supplierReq := httptest.NewRequest(http.MethodPost, "/suppliers", bytes.NewBufferString(`{"name":"协议供应商"}`))
	supplierReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(supplierResp, supplierReq)
	if supplierResp.Code != http.StatusCreated {
		t.Fatalf("create supplier: status=%d body=%s", supplierResp.Code, supplierResp.Body.String())
	}
	var supplier struct {
		Data entities.Supplier `json:"data"`
	}
	if err := json.Unmarshal(supplierResp.Body.Bytes(), &supplier); err != nil {
		t.Fatalf("decode supplier: %v", err)
	}

	relationBody := fmt.Sprintf(`{"product_id":%q,"price_cents":500,"status":"active"}`, product.Data.ID)
	relationReq := httptest.NewRequest(http.MethodPost, "/suppliers/"+supplier.Data.ID+"/products", bytes.NewBufferString(relationBody))
	relationReq.Header.Set("Content-Type", "application/json")
	relationResp := httptest.NewRecorder()
	router.ServeHTTP(relationResp, relationReq)
	if relationResp.Code != http.StatusOK {
		t.Fatalf("create supplier product: status=%d body=%s", relationResp.Code, relationResp.Body.String())
	}

	deleteReferencedReq := httptest.NewRequest(http.MethodDelete, "/products/"+product.Data.ID, nil)
	deleteReferencedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteReferencedResp, deleteReferencedReq)
	if deleteReferencedResp.Code != http.StatusConflict {
		t.Fatalf("expected conflict for referenced product, got %d body=%s", deleteReferencedResp.Code, deleteReferencedResp.Body.String())
	}
}

func TestDeleteSupplierRejectsBusinessReferences(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/suppliers", ctrl.CreateSupplier)
	router.DELETE("/suppliers/:id", ctrl.DeleteSupplier)

	unusedReq := httptest.NewRequest(http.MethodPost, "/suppliers", bytes.NewBufferString(`{"name":"可删除供应商"}`))
	unusedReq.Header.Set("Content-Type", "application/json")
	unusedResp := httptest.NewRecorder()
	router.ServeHTTP(unusedResp, unusedReq)
	if unusedResp.Code != http.StatusCreated {
		t.Fatalf("create unused supplier: status=%d body=%s", unusedResp.Code, unusedResp.Body.String())
	}
	var unused struct {
		Data entities.Supplier `json:"data"`
	}
	if err := json.Unmarshal(unusedResp.Body.Bytes(), &unused); err != nil {
		t.Fatalf("decode unused supplier: %v", err)
	}
	deleteUnusedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteUnusedResp, httptest.NewRequest(http.MethodDelete, "/suppliers/"+unused.Data.ID, nil))
	if deleteUnusedResp.Code != http.StatusOK {
		t.Fatalf("delete unused supplier: status=%d body=%s", deleteUnusedResp.Code, deleteUnusedResp.Body.String())
	}

	referencedReq := httptest.NewRequest(http.MethodPost, "/suppliers", bytes.NewBufferString(`{"name":"已引用供应商"}`))
	referencedReq.Header.Set("Content-Type", "application/json")
	referencedResp := httptest.NewRecorder()
	router.ServeHTTP(referencedResp, referencedReq)
	if referencedResp.Code != http.StatusCreated {
		t.Fatalf("create referenced supplier: status=%d body=%s", referencedResp.Code, referencedResp.Body.String())
	}
	var referenced struct {
		Data entities.Supplier `json:"data"`
	}
	if err := json.Unmarshal(referencedResp.Body.Bytes(), &referenced); err != nil {
		t.Fatalf("decode referenced supplier: %v", err)
	}
	now := time.Now().UTC()
	if err := db.Create(&entities.PurchaseInbound{
		ID:               "pi_supplier_ref",
		No:               "PI-SUP-REF",
		Status:           shared.DocStatusDraft,
		SupplierID:       referenced.Data.ID,
		SupplierName:     referenced.Data.Name,
		WarehouseID:      "wh_ref",
		WarehouseName:    "引用仓",
		AmountTotalCents: 100,
		DueAt:            now,
		OccurredAt:       now,
		CreatedBy:        "owner-1",
		CreatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed supplier reference: %v", err)
	}
	deleteReferencedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteReferencedResp, httptest.NewRequest(http.MethodDelete, "/suppliers/"+referenced.Data.ID, nil))
	if deleteReferencedResp.Code != http.StatusConflict {
		t.Fatalf("expected supplier conflict, got %d body=%s", deleteReferencedResp.Code, deleteReferencedResp.Body.String())
	}
}

func TestDeleteCustomerRejectsBusinessReferences(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/customers", ctrl.CreateCustomer)
	router.DELETE("/customers/:id", ctrl.DeleteCustomer)

	unusedReq := httptest.NewRequest(http.MethodPost, "/customers", bytes.NewBufferString(`{"name":"可删除客户"}`))
	unusedReq.Header.Set("Content-Type", "application/json")
	unusedResp := httptest.NewRecorder()
	router.ServeHTTP(unusedResp, unusedReq)
	if unusedResp.Code != http.StatusCreated {
		t.Fatalf("create unused customer: status=%d body=%s", unusedResp.Code, unusedResp.Body.String())
	}
	var unused struct {
		Data entities.Customer `json:"data"`
	}
	if err := json.Unmarshal(unusedResp.Body.Bytes(), &unused); err != nil {
		t.Fatalf("decode unused customer: %v", err)
	}
	deleteUnusedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteUnusedResp, httptest.NewRequest(http.MethodDelete, "/customers/"+unused.Data.ID, nil))
	if deleteUnusedResp.Code != http.StatusOK {
		t.Fatalf("delete unused customer: status=%d body=%s", deleteUnusedResp.Code, deleteUnusedResp.Body.String())
	}

	referencedReq := httptest.NewRequest(http.MethodPost, "/customers", bytes.NewBufferString(`{"name":"已引用客户"}`))
	referencedReq.Header.Set("Content-Type", "application/json")
	referencedResp := httptest.NewRecorder()
	router.ServeHTTP(referencedResp, referencedReq)
	if referencedResp.Code != http.StatusCreated {
		t.Fatalf("create referenced customer: status=%d body=%s", referencedResp.Code, referencedResp.Body.String())
	}
	var referenced struct {
		Data entities.Customer `json:"data"`
	}
	if err := json.Unmarshal(referencedResp.Body.Bytes(), &referenced); err != nil {
		t.Fatalf("decode referenced customer: %v", err)
	}
	now := time.Now().UTC()
	if err := db.Create(&entities.SalesOutbound{
		ID:               "so_customer_ref",
		No:               "SO-CUS-REF",
		Status:           shared.DocStatusDraft,
		CustomerID:       referenced.Data.ID,
		CustomerName:     referenced.Data.Name,
		WarehouseID:      "wh_ref",
		WarehouseName:    "引用仓",
		AmountTotalCents: 100,
		DueAt:            now,
		OccurredAt:       now,
		CreatedBy:        "owner-1",
		CreatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed customer reference: %v", err)
	}
	deleteReferencedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteReferencedResp, httptest.NewRequest(http.MethodDelete, "/customers/"+referenced.Data.ID, nil))
	if deleteReferencedResp.Code != http.StatusConflict {
		t.Fatalf("expected customer conflict, got %d body=%s", deleteReferencedResp.Code, deleteReferencedResp.Body.String())
	}
}

func TestStoreCRUDAndReferenceGuard(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	seedStoreOrgBase(t, db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "owner-1",
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.POST("/stores", ctrl.CreateStore)
	router.GET("/stores", ctrl.ListStores)
	router.PATCH("/stores/:id", ctrl.UpdateStore)
	router.DELETE("/stores/:id", ctrl.DeleteStore)

	createBody := `{"code":"S001","name":"一号门店","parent_org_node_id":"org_company","warehouse_id":"wh_store_a","contact":"张三","address":"一号街"}`
	createReq := httptest.NewRequest(http.MethodPost, "/stores", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create store: status=%d body=%s", createResp.Code, createResp.Body.String())
	}
	var created struct {
		Data struct {
			ID          string `json:"id"`
			OrgNodeID   string `json:"org_node_id"`
			WarehouseID string `json:"warehouse_id"`
			Code        string `json:"code"`
			Name        string `json:"name"`
			Contact     string `json:"contact"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created store: %v", err)
	}
	if created.Data.ID == "" || created.Data.OrgNodeID == "" || created.Data.Code != "S001" || created.Data.WarehouseID != "wh_store_a" {
		t.Fatalf("unexpected created store: %+v", created.Data)
	}

	updateBody := `{"code":"S001A","name":"一号门店升级","parent_org_node_id":"org_company","warehouse_id":"wh_store_b","contact":"李四","address":"二号街","status":"inactive"}`
	updateReq := httptest.NewRequest(http.MethodPatch, "/stores/"+created.Data.ID, bytes.NewBufferString(updateBody))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("update store: status=%d body=%s", updateResp.Code, updateResp.Body.String())
	}
	if !bytes.Contains(updateResp.Body.Bytes(), []byte(`"code":"S001A"`)) || !bytes.Contains(updateResp.Body.Bytes(), []byte(`"warehouse_id":"wh_store_b"`)) {
		t.Fatalf("update response missing changed fields: %s", updateResp.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/stores/"+created.Data.ID, nil)
	deleteResp := httptest.NewRecorder()
	router.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("delete unused store: status=%d body=%s", deleteResp.Code, deleteResp.Body.String())
	}

	referencedBody := `{"code":"S002","name":"二号门店","parent_org_node_id":"org_company","warehouse_id":"wh_store_a"}`
	referencedReq := httptest.NewRequest(http.MethodPost, "/stores", bytes.NewBufferString(referencedBody))
	referencedReq.Header.Set("Content-Type", "application/json")
	referencedResp := httptest.NewRecorder()
	router.ServeHTTP(referencedResp, referencedReq)
	if referencedResp.Code != http.StatusCreated {
		t.Fatalf("create referenced store: status=%d body=%s", referencedResp.Code, referencedResp.Body.String())
	}
	var referenced struct {
		Data struct {
			ID        string `json:"id"`
			OrgNodeID string `json:"org_node_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(referencedResp.Body.Bytes(), &referenced); err != nil {
		t.Fatalf("decode referenced store: %v", err)
	}
	if err := db.Create(&entities.UserStoreMembership{
		ID:        "membership_store_ref",
		UserID:    "manager-1",
		OrgNodeID: referenced.Data.OrgNodeID,
		Role:      "store_manager",
		IsPrimary: true,
		CreatedAt: time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("seed store reference: %v", err)
	}
	deleteReferencedReq := httptest.NewRequest(http.MethodDelete, "/stores/"+referenced.Data.ID, nil)
	deleteReferencedResp := httptest.NewRecorder()
	router.ServeHTTP(deleteReferencedResp, deleteReferencedReq)
	if deleteReferencedResp.Code != http.StatusConflict {
		t.Fatalf("expected conflict for referenced store, got %d body=%s", deleteReferencedResp.Code, deleteReferencedResp.Body.String())
	}
}

func TestListStoresRespectsActorStoreScope(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	seedStoreOrgBase(t, db)
	seedStoreNode(t, db, "store_a", "org_store_a", "wh_store_a", "SA", "A门店")
	seedStoreNode(t, db, "store_b", "org_store_b", "wh_store_b", "SB", "B门店")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "manager-a",
			BaseRole: "store_manager",
			Mode:     authdomain.ScopeModeOrg,
			StoreIDs: []string{"store_a"},
		})
		c.Next()
	})
	router.GET("/stores", ctrl.ListStores)
	router.GET("/stores/:id", ctrl.GetStore)

	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, httptest.NewRequest(http.MethodGet, "/stores", nil))
	if listResp.Code != http.StatusOK {
		t.Fatalf("list stores: status=%d body=%s", listResp.Code, listResp.Body.String())
	}
	if !bytes.Contains(listResp.Body.Bytes(), []byte(`"id":"store_a"`)) {
		t.Fatalf("list response missing scoped store: %s", listResp.Body.String())
	}
	if bytes.Contains(listResp.Body.Bytes(), []byte(`"id":"store_b"`)) {
		t.Fatalf("list response leaked foreign store: %s", listResp.Body.String())
	}

	getForeignResp := httptest.NewRecorder()
	router.ServeHTTP(getForeignResp, httptest.NewRequest(http.MethodGet, "/stores/store_b", nil))
	if getForeignResp.Code != http.StatusNotFound {
		t.Fatalf("expected hidden foreign store to return 404, got %d body=%s", getForeignResp.Code, getForeignResp.Body.String())
	}
}

func seedStoreOrgBase(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&entities.OrgNode{
		ID:        "org_company",
		Kind:      "company",
		Code:      "COMP",
		Name:      "测试公司",
		Path:      "/COMP",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed company org: %v", err)
	}
	for _, wh := range []entities.Warehouse{
		{ID: "wh_store_a", Status: "active", Name: "A门店仓", CreatedAt: now, UpdatedAt: now},
		{ID: "wh_store_b", Status: "active", Name: "B门店仓", CreatedAt: now, UpdatedAt: now},
	} {
		if err := db.Create(&wh).Error; err != nil {
			t.Fatalf("seed warehouse %s: %v", wh.ID, err)
		}
	}
}

func seedStoreNode(t *testing.T, db *gorm.DB, storeID, orgNodeID, warehouseID, code, name string) {
	t.Helper()
	now := time.Now().UTC()
	parentID := "org_company"
	if err := db.Create(&entities.OrgNode{
		ID:        orgNodeID,
		ParentID:  &parentID,
		Kind:      "store",
		Code:      code,
		Name:      name,
		Path:      "/COMP/" + code,
		Depth:     1,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("seed org node %s: %v", orgNodeID, err)
	}
	if err := db.Create(&entities.Store{
		ID:          storeID,
		OrgNodeID:   orgNodeID,
		WarehouseID: warehouseID,
		Contact:     name,
		Address:     name + "地址",
		Timezone:    "Asia/Shanghai",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}).Error; err != nil {
		t.Fatalf("seed store %s: %v", storeID, err)
	}
}

func TestSupplierProductAgreementQuote(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/products", ctrl.CreateProduct)
	router.POST("/suppliers", ctrl.CreateSupplier)
	router.POST("/suppliers/:id/products", ctrl.SaveSupplierProduct)
	router.GET("/suppliers/:id/products", ctrl.ListSupplierProducts)
	router.GET("/suppliers/:id/products/quote", ctrl.GetSupplierProductQuote)

	productResp := httptest.NewRecorder()
	productReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"协议可乐","sku_code":"AG-COLA","default_purchase_price_cents":500,"default_tax_rate_bps":600}`))
	productReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(productResp, productReq)
	if productResp.Code != http.StatusCreated {
		t.Fatalf("create product: status=%d body=%s", productResp.Code, productResp.Body.String())
	}
	var productCreated struct {
		Data entities.Product `json:"data"`
	}
	if err := json.Unmarshal(productResp.Body.Bytes(), &productCreated); err != nil {
		t.Fatalf("decode product: %v", err)
	}

	supplierResp := httptest.NewRecorder()
	supplierReq := httptest.NewRequest(http.MethodPost, "/suppliers", bytes.NewBufferString(`{"name":"协议供应商","payment_term_days":7}`))
	supplierReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(supplierResp, supplierReq)
	if supplierResp.Code != http.StatusCreated {
		t.Fatalf("create supplier: status=%d body=%s", supplierResp.Code, supplierResp.Body.String())
	}
	var supplierCreated struct {
		Data entities.Supplier `json:"data"`
	}
	if err := json.Unmarshal(supplierResp.Body.Bytes(), &supplierCreated); err != nil {
		t.Fatalf("decode supplier: %v", err)
	}

	saveBody := fmt.Sprintf(`{"product_id":%q,"supplier_sku":"S-COLA","price_cents":420,"tax_rate_bps":600,"min_order_qty":12,"lead_days":2,"is_primary":true,"status":"active"}`, productCreated.Data.ID)
	saveResp := httptest.NewRecorder()
	saveReq := httptest.NewRequest(http.MethodPost, "/suppliers/"+supplierCreated.Data.ID+"/products", bytes.NewBufferString(saveBody))
	saveReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(saveResp, saveReq)
	if saveResp.Code != http.StatusOK {
		t.Fatalf("save supplier product: status=%d body=%s", saveResp.Code, saveResp.Body.String())
	}

	listResp := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/suppliers/"+supplierCreated.Data.ID+"/products", nil)
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK || !bytes.Contains(listResp.Body.Bytes(), []byte("S-COLA")) {
		t.Fatalf("list supplier products: status=%d body=%s", listResp.Code, listResp.Body.String())
	}

	quoteResp := httptest.NewRecorder()
	quoteReq := httptest.NewRequest(http.MethodGet, "/suppliers/"+supplierCreated.Data.ID+"/products/quote?product_id="+productCreated.Data.ID, nil)
	router.ServeHTTP(quoteResp, quoteReq)
	if quoteResp.Code != http.StatusOK {
		t.Fatalf("quote supplier product: status=%d body=%s", quoteResp.Code, quoteResp.Body.String())
	}
	if !bytes.Contains(quoteResp.Body.Bytes(), []byte(`"price_cents":420`)) {
		t.Fatalf("quote response missing agreement price: %s", quoteResp.Body.String())
	}
}

func TestCreateProductAutoGeneratesSKUFromCategory(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/product-categories", ctrl.CreateProductCategory)
	router.POST("/product-categories/:id/peek-next", ctrl.PeekNextProductCategorySKU)
	router.POST("/products", ctrl.CreateProduct)

	createCategoryBody := `{"name":"饮料","code":"DRINK","coding_prefix":"DR","sku_padding":5,"sku_separator":"-"}`
	createCategoryReq := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(createCategoryBody))
	createCategoryReq.Header.Set("Content-Type", "application/json")
	createCategoryResp := httptest.NewRecorder()
	router.ServeHTTP(createCategoryResp, createCategoryReq)
	if createCategoryResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", createCategoryResp.Code, createCategoryResp.Body.String())
	}

	var createdCategory struct {
		Data entities.ProductCategory `json:"data"`
	}
	if err := json.Unmarshal(createCategoryResp.Body.Bytes(), &createdCategory); err != nil {
		t.Fatalf("decode category create response: %v", err)
	}

	peekReq := httptest.NewRequest(http.MethodPost, "/product-categories/"+createdCategory.Data.ID+"/peek-next", nil)
	peekResp := httptest.NewRecorder()
	router.ServeHTTP(peekResp, peekReq)
	if peekResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", peekResp.Code, peekResp.Body.String())
	}
	if !bytes.Contains(peekResp.Body.Bytes(), []byte(`"next_sku_code":"DR-00001"`)) {
		t.Fatalf("unexpected peek response: %s", peekResp.Body.String())
	}

	createProductBody := fmt.Sprintf(`{"name":"自动编码可乐","category_id":"%s","default_purchase_price_cents":320,"default_sale_price_cents":450,"low_stock_threshold":8}`, createdCategory.Data.ID)
	createReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(createProductBody))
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
	if created.Data.SKUCode != "DR-00001" {
		t.Fatalf("unexpected generated sku: %+v", created.Data)
	}
	if created.Data.CategoryID == nil || *created.Data.CategoryID != createdCategory.Data.ID {
		t.Fatalf("unexpected category binding: %+v", created.Data)
	}
	if created.Data.CategoryName != "饮料" {
		t.Fatalf("unexpected category name: %+v", created.Data)
	}
}

func TestCreateProductCategoryBuildsNestedPathAndDepth(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/product-categories", ctrl.CreateProductCategory)

	rootReq := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"饮料","code":"DRINK","coding_prefix":"DR"}`))
	rootReq.Header.Set("Content-Type", "application/json")
	rootResp := httptest.NewRecorder()
	router.ServeHTTP(rootResp, rootReq)
	if rootResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rootResp.Code, rootResp.Body.String())
	}

	var root struct {
		Data entities.ProductCategory `json:"data"`
	}
	if err := json.Unmarshal(rootResp.Body.Bytes(), &root); err != nil {
		t.Fatalf("decode root category: %v", err)
	}

	childBody := fmt.Sprintf(`{"parent_id":"%s","name":"碳酸","code":"SODA","coding_prefix":"SD"}`, root.Data.ID)
	childReq := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(childBody))
	childReq.Header.Set("Content-Type", "application/json")
	childResp := httptest.NewRecorder()
	router.ServeHTTP(childResp, childReq)
	if childResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", childResp.Code, childResp.Body.String())
	}

	var child struct {
		Data entities.ProductCategory `json:"data"`
	}
	if err := json.Unmarshal(childResp.Body.Bytes(), &child); err != nil {
		t.Fatalf("decode child category: %v", err)
	}
	if child.Data.Path != "/DRINK/SODA" || child.Data.Depth != 1 {
		t.Fatalf("unexpected nested category: %+v", child.Data)
	}
}

func TestCreateProductAutoGeneratesSequentialSKUsConcurrently(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/product-categories", ctrl.CreateProductCategory)
	router.POST("/products", ctrl.CreateProduct)

	createCategoryReq := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"饮料","code":"DRINK","coding_prefix":"DR","sku_padding":4,"sku_separator":"-"}`))
	createCategoryReq.Header.Set("Content-Type", "application/json")
	createCategoryResp := httptest.NewRecorder()
	router.ServeHTTP(createCategoryResp, createCategoryReq)
	if createCategoryResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", createCategoryResp.Code, createCategoryResp.Body.String())
	}

	var createdCategory struct {
		Data entities.ProductCategory `json:"data"`
	}
	if err := json.Unmarshal(createCategoryResp.Body.Bytes(), &createdCategory); err != nil {
		t.Fatalf("decode category: %v", err)
	}

	const total = 5
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := make([]string, 0, total)
	errs := make([]string, 0)

	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			body := fmt.Sprintf(`{"name":"自动编码商品-%d","category_id":"%s","default_purchase_price_cents":100,"default_sale_price_cents":150,"low_stock_threshold":1}`, idx, createdCategory.Data.ID)
			req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)
			if resp.Code != http.StatusCreated {
				mu.Lock()
				errs = append(errs, resp.Body.String())
				mu.Unlock()
				return
			}

			var payload struct {
				Data entities.Product `json:"data"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
				mu.Lock()
				errs = append(errs, err.Error())
				mu.Unlock()
				return
			}

			mu.Lock()
			codes = append(codes, payload.Data.SKUCode)
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	if len(errs) > 0 {
		t.Fatalf("unexpected concurrent create errors: %+v", errs)
	}
	if len(codes) != total {
		t.Fatalf("expected %d codes, got %d", total, len(codes))
	}
	sort.Strings(codes)
	expected := []string{"DR-0001", "DR-0002", "DR-0003", "DR-0004", "DR-0005"}
	for i, code := range expected {
		if codes[i] != code {
			t.Fatalf("unexpected concurrent sku codes: got %+v want %+v", codes, expected)
		}
	}
}

func TestDeleteProductCategoryConflictsWhenInUse(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)
	router := gin.New()
	router.POST("/product-categories", ctrl.CreateProductCategory)
	router.POST("/products", ctrl.CreateProduct)
	router.DELETE("/product-categories/:id", ctrl.DeleteProductCategory)

	createCategoryReq := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"饮料","code":"DRINK","coding_prefix":"DR"}`))
	createCategoryReq.Header.Set("Content-Type", "application/json")
	createCategoryResp := httptest.NewRecorder()
	router.ServeHTTP(createCategoryResp, createCategoryReq)
	if createCategoryResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", createCategoryResp.Code, createCategoryResp.Body.String())
	}

	var createdCategory struct {
		Data entities.ProductCategory `json:"data"`
	}
	if err := json.Unmarshal(createCategoryResp.Body.Bytes(), &createdCategory); err != nil {
		t.Fatalf("decode category: %v", err)
	}

	createProductBody := fmt.Sprintf(`{"name":"已有引用商品","category_id":"%s","default_purchase_price_cents":320,"default_sale_price_cents":450,"low_stock_threshold":8}`, createdCategory.Data.ID)
	createReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(createProductBody))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", createResp.Code, createResp.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/product-categories/"+createdCategory.Data.ID, nil)
	deleteResp := httptest.NewRecorder()
	router.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", deleteResp.Code, deleteResp.Body.String())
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

	purchaseSvc := newDocumentExportPurchaseInboundService(db)
	salesSvc := newDocumentExportSalesOutboundService(db)

	purchaseDoc, err := purchaseSvc.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "杭州供应商",
		Lines: []piService.LineParam{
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

	salesDoc, err := salesSvc.CreateDraft(context.Background(), soService.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "杭州客户",
		Lines: []soService.LineParam{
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

	pendingDoc, err := purchaseSvc.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "待审核供应商",
		Lines: []piService.LineParam{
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

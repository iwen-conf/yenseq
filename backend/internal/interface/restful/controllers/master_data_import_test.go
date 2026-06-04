package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"github.com/gin-gonic/gin"
)

func TestImportProductsCSV(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	productRepo := repo.NewProductRepository(db)
	if err := productRepo.Create(context.Background(), &entities.Product{
		ID:                        "product-old",
		Status:                    "active",
		Name:                      "经典可乐",
		SKUCode:                   "COLA-001",
		UnitName:                  "瓶",
		DefaultPurchasePriceCents: 300,
		DefaultSalePriceCents:     450,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		LowStockThreshold:         5,
	}); err != nil {
		t.Fatalf("seed product: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "products.csv")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	csvContent := "商品名称,SKU,分类,单位,默认采购价,默认销售价,默认税率,低库存阈值,状态\n经典可乐,COLA-001,饮料,瓶,3.2,5.8,13,9,active\n燕麦奶,OAT-001,饮料,盒,5.6,8.8,13,4,active\n坏数据,BAD-001,饮料,盒,abc,8.8,13,4,active\n"
	if _, err := part.Write([]byte(csvContent)); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/products/import", ctrl.ImportProducts)

	req := httptest.NewRequest(http.MethodPost, "/products/import", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data struct {
			CreatedCount int `json:"created_count"`
			UpdatedCount int `json:"updated_count"`
			FailedCount  int `json:"failed_count"`
			SkippedCount int `json:"skipped_count"`
			TotalRows    int `json:"total_rows"`
			Items        []struct {
				RowNo   int    `json:"row_no"`
				Action  string `json:"action"`
				Name    string `json:"name"`
				Message string `json:"message"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.CreatedCount != 1 || payload.Data.UpdatedCount != 1 || payload.Data.FailedCount != 1 || payload.Data.TotalRows != 3 {
		t.Fatalf("unexpected import summary: %+v", payload.Data)
	}
	if len(payload.Data.Items) != 3 {
		t.Fatalf("unexpected import detail items: %+v", payload.Data.Items)
	}
	if payload.Data.Items[0].RowNo != 2 || payload.Data.Items[1].RowNo != 3 || payload.Data.Items[2].RowNo != 4 {
		t.Fatalf("unexpected import detail items: %+v", payload.Data.Items)
	}
	if payload.Data.Items[2].Action != "FAILED" {
		t.Fatalf("expected failed import item, got %+v", payload.Data.Items[2])
	}

	updated, err := productRepo.GetBySKUCode(context.Background(), "COLA-001")
	if err != nil || updated == nil {
		t.Fatalf("load updated product: %v", err)
	}
	if updated.DefaultPurchasePriceCents != 320 || updated.LowStockThreshold != 9 {
		t.Fatalf("unexpected updated product: %+v", updated)
	}

	created, err := productRepo.GetBySKUCode(context.Background(), "OAT-001")
	if err != nil || created == nil {
		t.Fatalf("load created product: %v", err)
	}
	if created.Name != "燕麦奶" || created.UnitName != "盒" {
		t.Fatalf("unexpected created product: %+v", created)
	}
}

func TestImportProductsRepairCSVWithMetadataRow(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "cloudpsi-products-import-failures.csv")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	csvContent := "\uFEFF\"# cloudpsi-repair-template\",\"kind=products\",\"generated_at=2026-03-23T00:00:00Z\"\n\"商品名称\",\"SKU\",\"分类\",\"单位\",\"默认采购价\",\"默认销售价\",\"默认税率\",\"低库存阈值\",\"状态\",\"错误说明\"\n\"修复燕麦奶\",\"FIX-001\",\"饮料\",\"盒\",\"5.2\",\"8.8\",\"13\",\"4\",\"active\",\"默认采购价格式错误\"\n"
	if _, err := part.Write([]byte(csvContent)); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/products/import", ctrl.ImportProducts)

	req := httptest.NewRequest(http.MethodPost, "/products/import", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"created_count":1`)) {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestImportSuppliersCSV(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	supplierRepo := repo.NewSupplierRepository(db)
	if err := supplierRepo.Create(context.Background(), &entities.Supplier{
		ID:              "supplier-old",
		Status:          "active",
		Name:            "杭州供应商",
		ContactName:     "老王",
		Phone:           "111",
		PaymentTermDays: 15,
	}); err != nil {
		t.Fatalf("seed supplier: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "suppliers.csv")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	csvContent := "名称,联系人,电话,邮箱,地址,税号,账期,状态\n杭州供应商,新联系人,222,aa@example.com,杭州,TAX-1,30,active\n宁波供应商,小陈,333,bb@example.com,宁波,TAX-2,20,active\n"
	if _, err := part.Write([]byte(csvContent)); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/suppliers/import", ctrl.ImportSuppliers)

	req := httptest.NewRequest(http.MethodPost, "/suppliers/import", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	updated, err := supplierRepo.GetByName(context.Background(), "杭州供应商")
	if err != nil || updated == nil {
		t.Fatalf("load updated supplier: %v", err)
	}
	if updated.ContactName != "新联系人" || updated.PaymentTermDays != 30 {
		t.Fatalf("unexpected updated supplier: %+v", updated)
	}

	created, err := supplierRepo.GetByName(context.Background(), "宁波供应商")
	if err != nil || created == nil {
		t.Fatalf("load created supplier: %v", err)
	}
	if created.Phone != "333" {
		t.Fatalf("unexpected created supplier: %+v", created)
	}
}

func TestImportCustomersCSV(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	customerRepo := repo.NewCustomerRepository(db)
	if err := customerRepo.Create(context.Background(), &entities.Customer{
		ID:              "customer-old",
		Status:          "active",
		Name:            "零售客户",
		ContactName:     "小李",
		Phone:           "666",
		PaymentTermDays: 7,
	}); err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "customers.csv")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	csvContent := "名称,联系人,电话,邮箱,地址,税号,账期,状态\n零售客户,新客户经理,777,cc@example.com,上海,TAX-C1,12,active\n重点客户,小周,888,dd@example.com,苏州,TAX-C2,45,active\n"
	if _, err := part.Write([]byte(csvContent)); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/customers/import", ctrl.ImportCustomers)

	req := httptest.NewRequest(http.MethodPost, "/customers/import", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	updated, err := customerRepo.GetByName(context.Background(), "零售客户")
	if err != nil || updated == nil {
		t.Fatalf("load updated customer: %v", err)
	}
	if updated.ContactName != "新客户经理" || updated.PaymentTermDays != 12 {
		t.Fatalf("unexpected updated customer: %+v", updated)
	}

	created, err := customerRepo.GetByName(context.Background(), "重点客户")
	if err != nil || created == nil {
		t.Fatalf("load created customer: %v", err)
	}
	if created.Phone != "888" {
		t.Fatalf("unexpected created customer: %+v", created)
	}
}

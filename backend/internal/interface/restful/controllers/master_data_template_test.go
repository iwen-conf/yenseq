package controllers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func TestDownloadProductImportTemplate(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	router := gin.New()
	router.GET("/products/import-template", ctrl.DownloadProductImportTemplate)

	req := httptest.NewRequest(http.MethodGet, "/products/import-template", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-products-import-template-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("商品模板", "A1"); title != "CloudPSI 商品导入模板" {
		t.Fatalf("unexpected title: %s", title)
	}
	if header, _ := workbook.GetCellValue("商品模板", "A4"); header != "商品名称" {
		t.Fatalf("unexpected header: %s", header)
	}
	if sample, _ := workbook.GetCellValue("商品模板", "A5"); sample != "经典可乐" {
		t.Fatalf("unexpected sample: %s", sample)
	}
}

func TestDownloadSupplierImportTemplate(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	router := gin.New()
	router.GET("/suppliers/import-template", ctrl.DownloadSupplierImportTemplate)

	req := httptest.NewRequest(http.MethodGet, "/suppliers/import-template", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("供应商模板", "A1"); title != "CloudPSI 供应商导入模板" {
		t.Fatalf("unexpected title: %s", title)
	}
	if sample, _ := workbook.GetCellValue("供应商模板", "A5"); sample != "杭州供应商" {
		t.Fatalf("unexpected sample: %s", sample)
	}
}

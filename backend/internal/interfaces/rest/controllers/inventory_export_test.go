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

func TestExportInventorySummaryWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	approvePurchaseForExport(t, db, "库存供应商", "库存可乐", 10, 320)
	approveSaleForExport(t, db, "库存客户", "库存可乐", 4, 680)

	router := gin.New()
	router.GET("/inventory/export", ctrl.ExportInventorySummary)

	req := httptest.NewRequest(http.MethodGet, "/inventory/export?keyword=库存可乐", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-inventory-summary-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("库存汇总", "A1"); title != "CloudPSI 库存汇总导出" {
		t.Fatalf("unexpected title: %s", title)
	}
	if keyword, _ := workbook.GetCellValue("库存汇总", "B4"); keyword != "库存可乐" {
		t.Fatalf("unexpected keyword: %s", keyword)
	}
	if productName, _ := workbook.GetCellValue("库存汇总", "C7"); productName != "库存可乐" {
		t.Fatalf("unexpected product name: %s", productName)
	}
	if onHandQty, _ := workbook.GetCellValue("库存汇总", "D7"); onHandQty != "6" {
		t.Fatalf("unexpected on hand qty: %s", onHandQty)
	}
}

func TestExportStockMovementWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	approvePurchaseForExport(t, db, "流水供应商", "流水可乐", 8, 320)
	approveSaleForExport(t, db, "流水客户", "流水可乐", 3, 680)

	router := gin.New()
	router.GET("/stock-movements/export", ctrl.ExportStockMovements)

	req := httptest.NewRequest(http.MethodGet, "/stock-movements/export?limit=50", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-stock-movements-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("库存流水", "A1"); title != "CloudPSI 库存流水导出" {
		t.Fatalf("unexpected title: %s", title)
	}
	rows, err := workbook.GetRows("库存流水")
	if err != nil {
		t.Fatalf("get rows: %v", err)
	}
	text := strings.Join(flattenRows(rows), "\n")
	if !strings.Contains(text, "采购入库") || !strings.Contains(text, "销售出库") {
		t.Fatalf("movement workbook missing expected labels: %s", text)
	}
	if !strings.Contains(text, "流水可乐") {
		t.Fatalf("movement workbook missing product name: %s", text)
	}
}

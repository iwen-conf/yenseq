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

func TestExportDashboardOperationsReportWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDataController(db)

	approvePurchaseForExport(t, db, "报表供应商", "报表可乐", 10, 320)
	approveSaleForExport(t, db, "报表客户", "报表可乐", 4, 680)

	router := gin.New()
	router.GET("/dashboard/reports/operations/export", ctrl.ExportDashboardOperationsReport)

	req := httptest.NewRequest(http.MethodGet, "/dashboard/reports/operations/export?days=30", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, operationsReportContentType) {
		t.Fatalf("unexpected content type: %s", got)
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-dashboard-operations-report-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("经营概览", "A1"); title != "CloudPSI 经营报表" {
		t.Fatalf("unexpected title: %s", title)
	}
	if window, _ := workbook.GetCellValue("经营概览", "B3"); window != "近 30 天" {
		t.Fatalf("unexpected window: %s", window)
	}
	if purchaseLabel, _ := workbook.GetCellValue("经营概览", "A10"); purchaseLabel != "近30天净采购" {
		t.Fatalf("unexpected purchase label: %s", purchaseLabel)
	}
	if purchaseAmount, _ := workbook.GetCellValue("经营概览", "B10"); purchaseAmount != "¥32.00" {
		t.Fatalf("unexpected purchase amount: %s", purchaseAmount)
	}
	if salesAmount, _ := workbook.GetCellValue("经营概览", "B11"); salesAmount != "¥27.20" {
		t.Fatalf("unexpected sales amount: %s", salesAmount)
	}

	if trendDate, _ := workbook.GetCellValue("趋势明细", "A31"); trendDate == "" {
		t.Fatalf("expected a populated trend row near export window end")
	}
	if hotProduct, _ := workbook.GetCellValue("热销商品", "A2"); hotProduct != "报表可乐" {
		t.Fatalf("unexpected hot product: %s", hotProduct)
	}
	if recentText, _ := workbook.GetCellValue("最近单据", "B2"); !strings.HasPrefix(recentText, "SO-") {
		t.Fatalf("unexpected recent document cell: %s", recentText)
	}
}

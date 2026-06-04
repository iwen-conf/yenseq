package controllers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	prUC "cloudpsi-backend/internal/usecase/purchasereturn"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	srUC "cloudpsi-backend/internal/usecase/salesreturn"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func newDocumentExportController(db *gorm.DB) *Controllers {
	return &Controllers{
		piService: piUC.NewService(db),
		prService: prUC.NewService(db),
		soService: soUC.NewService(db),
		srService: srUC.NewService(db),
		scService: scUC.NewService(db),
		saService: saUC.NewService(db),
	}
}

func approveCountForExport(t *testing.T, db *gorm.DB, productName string, countQty int64) string {
	t.Helper()

	service := scUC.NewService(db)
	doc, err := service.CreateDraft(context.Background(), scUC.CreateDraftParams{
		CreatedBy: "owner-1",
		Remark:    "盘点导出",
		Lines: []scUC.LineParam{
			{ProductName: productName, CountQty: countQty},
		},
	})
	if err != nil {
		t.Fatalf("create count draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit count draft: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve count draft: %v", err)
	}
	return doc.ID
}

func TestExportPurchaseInboundWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDocumentExportController(db)

	purchaseDocID := approvePurchaseForExport(t, db, "导出供应商甲", "导出可乐甲", 6, 320)

	router := gin.New()
	router.GET("/purchase-inbounds/:id/export", ctrl.ExportPurchaseInbound)

	req := httptest.NewRequest(http.MethodGet, "/purchase-inbounds/"+purchaseDocID+"/export", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-purchase-inbound-PI-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("单据概览", "A1"); title != "CloudPSI 采购入库单导出" {
		t.Fatalf("unexpected title: %s", title)
	}
	if supplier, _ := workbook.GetCellValue("单据概览", "B6"); supplier != "导出供应商甲" {
		t.Fatalf("unexpected supplier: %s", supplier)
	}
	if productName, _ := workbook.GetCellValue("明细行", "A2"); productName != "导出可乐甲" {
		t.Fatalf("unexpected line product: %s", productName)
	}
}

func TestExportStockCountWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newDocumentExportController(db)

	countDocID := approveCountForExport(t, db, "盘点导出可乐", 9)

	router := gin.New()
	router.GET("/stock-counts/:id/export", ctrl.ExportStockCount)

	req := httptest.NewRequest(http.MethodGet, "/stock-counts/"+countDocID+"/export", nil)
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

	if title, _ := workbook.GetCellValue("单据概览", "A1"); title != "CloudPSI 盘点单导出" {
		t.Fatalf("unexpected title: %s", title)
	}
	if productName, _ := workbook.GetCellValue("明细行", "A2"); productName != "盘点导出可乐" {
		t.Fatalf("unexpected line product: %s", productName)
	}
	if qty, _ := workbook.GetCellValue("明细行", "B2"); qty != "9" {
		t.Fatalf("unexpected line qty: %s", qty)
	}
}

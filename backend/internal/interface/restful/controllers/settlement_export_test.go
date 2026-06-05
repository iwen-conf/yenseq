package controllers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func newSettlementController(db *gorm.DB) *Controllers {
	return &Controllers{
		settlementService: newDocumentExportSettlementService(db),
	}
}

func approvePurchaseForExport(t *testing.T, db *gorm.DB, supplierName, productName string, qty int64, unitPrice int64) string {
	t.Helper()

	service := newDocumentExportPurchaseInboundService(db)
	doc, err := service.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: supplierName,
		Lines: []piService.LineParam{
			{ProductName: productName, Qty: qty, UnitPriceCents: unitPrice},
		},
	})
	if err != nil {
		t.Fatalf("create purchase draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit purchase draft: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve purchase draft: %v", err)
	}
	return doc.ID
}

func approveSaleForExport(t *testing.T, db *gorm.DB, customerName, productName string, qty int64, unitPrice int64) string {
	t.Helper()

	service := newDocumentExportSalesOutboundService(db)
	doc, err := service.CreateDraft(context.Background(), soService.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: customerName,
		Lines: []soService.LineParam{
			{ProductName: productName, Qty: qty, UnitPriceCents: unitPrice},
		},
	})
	if err != nil {
		t.Fatalf("create sales draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit sales draft: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve sales draft: %v", err)
	}
	return doc.ID
}

func approveSalesReturnForExport(t *testing.T, db *gorm.DB, sourceDocID string) {
	t.Helper()

	service := newDocumentExportSalesReturnService(db)
	doc, err := service.CreateDraft(context.Background(), srService.CreateDraftParams{
		CreatedBy:   "owner-1",
		SourceDocID: sourceDocID,
	})
	if err != nil {
		t.Fatalf("create sales return draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit sales return draft: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve sales return draft: %v", err)
	}
}

func approvePurchaseReturnForExport(t *testing.T, db *gorm.DB, sourceDocID string) {
	t.Helper()

	service := newDocumentExportPurchaseReturnService(db)
	doc, err := service.CreateDraft(context.Background(), prService.CreateDraftParams{
		CreatedBy:   "owner-1",
		SourceDocID: sourceDocID,
	})
	if err != nil {
		t.Fatalf("create purchase return draft: %v", err)
	}
	if _, err := service.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit purchase return draft: %v", err)
	}
	if _, err := service.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve purchase return draft: %v", err)
	}
}

func TestExportCustomerReconciliationWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementController(db)

	approvePurchaseForExport(t, db, "杭州供应商", "可乐导出", 8, 320)
	salesDocID := approveSaleForExport(t, db, "零售客户甲", "可乐导出", 4, 680)
	approveSalesReturnForExport(t, db, salesDocID)

	router := gin.New()
	router.GET("/settlements/reconciliations/customers/export", ctrl.ExportCustomerReconciliation)

	req := httptest.NewRequest(http.MethodGet, "/settlements/reconciliations/customers/export?keyword=零售客户甲", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, reconciliationWorkbookContentType) {
		t.Fatalf("unexpected content type: %s", got)
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-customers-reconciliation-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("汇总", "A1"); title != "CloudPSI 客户对账单" {
		t.Fatalf("unexpected summary title: %s", title)
	}
	if keyword, _ := workbook.GetCellValue("汇总", "B3"); keyword != "零售客户甲" {
		t.Fatalf("unexpected export keyword: %s", keyword)
	}
	if counterparty, _ := workbook.GetCellValue("汇总", "A6"); counterparty != "零售客户甲" {
		t.Fatalf("unexpected summary counterparty: %s", counterparty)
	}
	if receivable, _ := workbook.GetCellValue("汇总", "C6"); receivable != "¥27.20" {
		t.Fatalf("unexpected receivable outstanding: %s", receivable)
	}
	if payable, _ := workbook.GetCellValue("汇总", "D6"); payable != "¥27.20" {
		t.Fatalf("unexpected payable outstanding: %s", payable)
	}

	detailRows, err := workbook.GetRows("单据明细")
	if err != nil {
		t.Fatalf("read detail rows: %v", err)
	}
	detailText := strings.Join(flattenRows(detailRows), "\n")
	if !strings.Contains(detailText, "销售出库") || !strings.Contains(detailText, "销售退货") {
		t.Fatalf("detail sheet missing expected document types: %s", detailText)
	}
}

func TestExportSupplierReconciliationWorkbook(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementController(db)

	purchaseDocID := approvePurchaseForExport(t, db, "杭州供应商乙", "雪碧导出", 6, 350)
	approvePurchaseReturnForExport(t, db, purchaseDocID)

	router := gin.New()
	router.GET("/settlements/reconciliations/suppliers/export", ctrl.ExportSupplierReconciliation)

	req := httptest.NewRequest(http.MethodGet, "/settlements/reconciliations/suppliers/export?keyword=杭州供应商乙", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-suppliers-reconciliation-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(resp.Body.Bytes()))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}
	defer func() { _ = workbook.Close() }()

	if title, _ := workbook.GetCellValue("汇总", "A1"); title != "CloudPSI 供应商对账单" {
		t.Fatalf("unexpected summary title: %s", title)
	}
	if counterparty, _ := workbook.GetCellValue("汇总", "A6"); counterparty != "杭州供应商乙" {
		t.Fatalf("unexpected summary counterparty: %s", counterparty)
	}
}

func flattenRows(rows [][]string) []string {
	items := make([]string, 0, len(rows)*4)
	for _, row := range rows {
		items = append(items, row...)
	}
	return items
}

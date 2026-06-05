package controllers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	setService "cloudpsi-backend/internal/usecase/settlement"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func newDocumentExportController(db *gorm.DB) *Controllers {
	return &Controllers{
		purchaseInboundService: newDocumentExportPurchaseInboundService(db),
		purchaseReturnService:  newDocumentExportPurchaseReturnService(db),
		salesOutboundService:   newDocumentExportSalesOutboundService(db),
		salesReturnService:     newDocumentExportSalesReturnService(db),
		stockCountService:      newDocumentExportStockCountService(db),
		stockAdjustService:     newDocumentExportStockAdjustService(db),
	}
}

func newDocumentExportSettlementService(db *gorm.DB) setService.Contract {
	return setService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewSettlementRepository(db),
	)
}

func newDocumentExportSalesReturnService(db *gorm.DB) srService.Contract {
	return srService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewSalesReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newDocumentExportSalesOutboundService(db *gorm.DB) soService.Contract {
	return soService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newDocumentExportPurchaseReturnService(db *gorm.DB) prService.Contract {
	return prService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewPurchaseReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newDocumentExportPurchaseInboundService(db *gorm.DB) piService.Contract {
	return piService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newDocumentExportStockCountService(db *gorm.DB) scService.Contract {
	return scService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewStockCountRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newDocumentExportStockAdjustService(db *gorm.DB) saService.Contract {
	return saService.New(
		sqlitepersist.NewGormQuerier(db),
		sqlitepersist.NewGormTxManager(db),
		repo.NewStockAdjustRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func approveCountForExport(t *testing.T, db *gorm.DB, productName string, countQty int64) string {
	t.Helper()

	service := newDocumentExportStockCountService(db)
	doc, err := service.CreateDraft(context.Background(), scService.CreateDraftParams{
		CreatedBy: "owner-1",
		Remark:    "盘点导出",
		Lines: []scService.LineParam{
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

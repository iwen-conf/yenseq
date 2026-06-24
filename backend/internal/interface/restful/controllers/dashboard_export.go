package controllers

import (
	"fmt"
	"net/http"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

const operationsReportContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (c *Controllers) ExportDashboardOperationsReport(ctx *gin.Context) {
	days := parsePositiveInt(ctx.Query("days"), 30, 90)
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))

	metrics, err := c.loadDashboardMetricsContext(requestCtx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	trends, err := c.loadDashboardTrendsContext(requestCtx, days)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	hotProducts, err := c.loadDashboardHotProductsContext(requestCtx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	recentDocuments, err := c.loadDashboardRecentDocumentsContext(requestCtx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	alerts, err := c.loadDashboardAlertsContext(requestCtx, 20)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	workbook, filename, err := buildDashboardOperationsWorkbook(days, metrics, trends, hotProducts, recentDocuments, alerts, time.Now())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	ctx.Header("Content-Type", operationsReportContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.Data(http.StatusOK, operationsReportContentType, workbook)
}

func buildDashboardOperationsWorkbook(
	days int,
	metrics *dashboardMetrics,
	trends []dashboardTrendPoint,
	hotProducts []dashboardHotProduct,
	recentDocuments []dashboardRecentDocument,
	alerts []dashboardAlert,
	now time.Time,
) ([]byte, string, error) {
	workbook := excelize.NewFile()
	summarySheet := "经营概览"
	trendSheet := "趋势明细"
	hotSheet := "热销商品"
	recentSheet := "最近单据"
	alertSheet := "预警待办"

	workbook.SetSheetName(workbook.GetSheetName(0), summarySheet)
	workbook.NewSheet(trendSheet)
	workbook.NewSheet(hotSheet)
	workbook.NewSheet(recentSheet)
	workbook.NewSheet(alertSheet)

	titleStyle, err := workbook.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 15},
	})
	if err != nil {
		return nil, "", err
	}
	headerStyle, err := workbook.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, "", err
	}
	bodyStyle, err := workbook.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	if err != nil {
		return nil, "", err
	}

	if err := workbook.MergeCell(summarySheet, "A1", "C1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(summarySheet, "A1", "CloudPSI 经营报表")
	workbook.SetCellStyle(summarySheet, "A1", "A1", titleStyle)
	workbook.SetCellValue(summarySheet, "A2", "导出时间")
	workbook.SetCellValue(summarySheet, "B2", now.In(time.Local).Format("2006-01-02 15:04:05"))
	workbook.SetCellValue(summarySheet, "A3", "统计窗口")
	workbook.SetCellValue(summarySheet, "B3", fmt.Sprintf("近 %d 天", days))

	summaryHeaders := []any{"指标", "值", "说明"}
	if err := fillRow(workbook, summarySheet, 5, summaryHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(summarySheet, "A5", "C5", headerStyle)
	workbook.SetColWidth(summarySheet, "A", "A", 22)
	workbook.SetColWidth(summarySheet, "B", "B", 18)
	workbook.SetColWidth(summarySheet, "C", "C", 34)

	summaryRows := []struct {
		label string
		value any
		copy  string
	}{
		{"待审核单据", metrics.PendingReviewCount, "当前仍处于待审核状态的单据数量"},
		{"已完成单据", metrics.CompletedDocumentCount, "当前已落账完成的单据总数"},
		{"库存商品数", metrics.InventorySKUCount, "仍有库存余额的 SKU 数量"},
		{"库存总量", metrics.InventoryQtyTotal, "所有商品当前账面库存数量合计"},
		{"近30天净采购", moneyYuan(metrics.PurchaseAmount30dCents), "采购入库减采购退货后的净采购金额"},
		{"近30天净销售", moneyYuan(metrics.SalesAmount30dCents), "销售出库减销售退货后的净销售金额"},
		{"近30天毛利", moneyYuan(metrics.GrossProfit30dCents), "销售毛利减销售退货冲回后的毛利"},
		{"应收未结", moneyYuan(metrics.ReceivableOutstandingCents), "所有客户应收未结金额"},
		{"应付未结", moneyYuan(metrics.PayableOutstandingCents), "所有供应商应付未结金额"},
		{"低库存预警数", metrics.LowStockCount, "触发低库存阈值的商品数量"},
	}
	for idx, item := range summaryRows {
		row := 6 + idx
		if err := fillRow(workbook, summarySheet, row, []any{item.label, item.value, item.copy}); err != nil {
			return nil, "", err
		}
	}
	workbook.SetCellStyle(summarySheet, "A6", fmt.Sprintf("C%d", len(summaryRows)+5), bodyStyle)

	trendHeaders := []any{"日期", "净采购金额", "净销售金额", "毛利", "采购单数", "销售单数"}
	if err := fillRow(workbook, trendSheet, 1, trendHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(trendSheet, "A1", "F1", headerStyle)
	workbook.SetColWidth(trendSheet, "A", "A", 14)
	workbook.SetColWidth(trendSheet, "B", "F", 16)
	if len(trends) == 0 {
		workbook.SetCellValue(trendSheet, "A2", "暂无趋势数据")
		if err := workbook.MergeCell(trendSheet, "A2", "F2"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(trendSheet, "A2", "F2", bodyStyle)
	} else {
		for idx, item := range trends {
			row := 2 + idx
			if err := fillRow(workbook, trendSheet, row, []any{
				item.Date,
				moneyYuan(item.PurchaseAmountCents),
				moneyYuan(item.SalesAmountCents),
				moneyYuan(item.GrossProfitCents),
				item.PurchaseDocCount,
				item.SalesDocCount,
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(trendSheet, "A2", fmt.Sprintf("F%d", len(trends)+1), bodyStyle)
	}

	hotHeaders := []any{"商品", "净销量", "净销售额", "毛利"}
	if err := fillRow(workbook, hotSheet, 1, hotHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(hotSheet, "A1", "D1", headerStyle)
	workbook.SetColWidth(hotSheet, "A", "A", 24)
	workbook.SetColWidth(hotSheet, "B", "D", 16)
	if len(hotProducts) == 0 {
		workbook.SetCellValue(hotSheet, "A2", "暂无热销商品数据")
		if err := workbook.MergeCell(hotSheet, "A2", "D2"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(hotSheet, "A2", "D2", bodyStyle)
	} else {
		for idx, item := range hotProducts {
			row := 2 + idx
			if err := fillRow(workbook, hotSheet, row, []any{
				item.ProductName,
				item.SoldQty,
				moneyYuan(item.SalesAmountCents),
				moneyYuan(item.GrossProfitCents),
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(hotSheet, "A2", fmt.Sprintf("D%d", len(hotProducts)+1), bodyStyle)
	}

	recentHeaders := []any{"单据类型", "单据编号", "状态", "往来对象", "业务日期"}
	if err := fillRow(workbook, recentSheet, 1, recentHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(recentSheet, "A1", "E1", headerStyle)
	workbook.SetColWidth(recentSheet, "A", "D", 18)
	workbook.SetColWidth(recentSheet, "E", "E", 20)
	if len(recentDocuments) == 0 {
		workbook.SetCellValue(recentSheet, "A2", "暂无最近单据")
		if err := workbook.MergeCell(recentSheet, "A2", "E2"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(recentSheet, "A2", "E2", bodyStyle)
	} else {
		for idx, item := range recentDocuments {
			row := 2 + idx
			if err := fillRow(workbook, recentSheet, row, []any{
				dashboardDocTypeLabel(item.DocType),
				item.DocNo,
				dashboardStatusLabel(item.Status),
				item.CounterpartyName,
				formatExcelTime(item.OccurredAt),
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(recentSheet, "A2", fmt.Sprintf("E%d", len(recentDocuments)+1), bodyStyle)
	}

	alertHeaders := []any{"类型", "标题", "说明", "时间"}
	if err := fillRow(workbook, alertSheet, 1, alertHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(alertSheet, "A1", "D1", headerStyle)
	workbook.SetColWidth(alertSheet, "A", "A", 18)
	workbook.SetColWidth(alertSheet, "B", "B", 24)
	workbook.SetColWidth(alertSheet, "C", "C", 42)
	workbook.SetColWidth(alertSheet, "D", "D", 20)
	if len(alerts) == 0 {
		workbook.SetCellValue(alertSheet, "A2", "暂无预警或待办")
		if err := workbook.MergeCell(alertSheet, "A2", "D2"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(alertSheet, "A2", "D2", bodyStyle)
	} else {
		for idx, item := range alerts {
			row := 2 + idx
			if err := fillRow(workbook, alertSheet, row, []any{
				item.Type,
				item.Title,
				item.Message,
				formatExcelTime(item.OccurredAt),
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(alertSheet, "A2", fmt.Sprintf("D%d", len(alerts)+1), bodyStyle)
	}

	workbook.SetActiveSheet(0)
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("cloudpsi-dashboard-operations-report-%s.xlsx", now.UTC().Format("20060102-150405"))
	return buffer.Bytes(), filename, nil
}

func dashboardDocTypeLabel(docType string) string {
	switch docType {
	case "purchase_inbound":
		return "采购入库"
	case "purchase_return":
		return "采购退货"
	case "sales_outbound":
		return "销售出库"
	case "sales_return":
		return "销售退货"
	case "stock_count":
		return "盘点"
	case "stock_adjust":
		return "调整"
	default:
		return docType
	}
}

func dashboardStatusLabel(status string) string {
	switch status {
	case "DRAFT":
		return "草稿"
	case "PENDING_REVIEW":
		return "待审核"
	case "COMPLETED":
		return "已完成"
	case "CANCELED":
		return "已作废"
	default:
		return status
	}
}

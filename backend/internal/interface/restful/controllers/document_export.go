package controllers

import (
	"fmt"
	"net/http"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

type exportMetaItem struct {
	Label string
	Value string
}

type exportLineItem struct {
	ProductName string
	Qty         string
	UnitPrice   string
	Note        string
}

func (c *Controllers) ExportPurchaseInbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.purchaseInboundService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.Qty),
			UnitPrice:   moneyYuan(line.UnitPriceCents),
			Note:        fmt.Sprintf("税率 %s · 税额 %s · 小计 %s", formatTaxBps(int64(line.TaxRateBps)), moneyYuan(line.LineTaxCents), moneyYuan(line.LineTotalCents)),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"采购入库单",
		"purchase-inbound",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "供应商", Value: doc.SupplierName},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "到期时间", Value: formatExcelTime(doc.DueAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		fmt.Sprintf("未税 %s · 税额 %s · 含税合计 %s", moneyYuan(doc.AmountExclTaxCents), moneyYuan(doc.AmountTaxCents), moneyYuan(doc.AmountTotalCents)),
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) ExportPurchaseReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.purchaseReturnService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.Qty),
			UnitPrice:   moneyYuan(line.UnitPriceCents),
			Note:        fmt.Sprintf("原单行 %s · 税率 %s · 小计 %s", line.SourceLineID, formatTaxBps(int64(line.TaxRateBps)), moneyYuan(line.LineTotalCents)),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"采购退货单",
		"purchase-return",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "供应商", Value: doc.SupplierName},
			{Label: "原单号", Value: doc.SourceDocNo},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		fmt.Sprintf("未税 %s · 税额 %s · 合计 %s", moneyYuan(doc.AmountExclTaxCents), moneyYuan(doc.AmountTaxCents), moneyYuan(doc.AmountTotalCents)),
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) ExportSalesOutbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.Qty),
			UnitPrice:   moneyYuan(line.UnitPriceCents),
			Note:        fmt.Sprintf("成本 %s · 毛利 %s · 小计 %s", moneyYuan(line.LineCostCents), moneyYuan(line.LineGrossProfitCents), moneyYuan(line.LineTotalCents)),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"销售出库单",
		"sales-outbound",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "客户", Value: doc.CustomerName},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "到期时间", Value: formatExcelTime(doc.DueAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		fmt.Sprintf("未税 %s · 税额 %s · 含税合计 %s", moneyYuan(doc.AmountExclTaxCents), moneyYuan(doc.AmountTaxCents), moneyYuan(doc.AmountTotalCents)),
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) ExportSalesReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.Qty),
			UnitPrice:   moneyYuan(line.UnitPriceCents),
			Note:        fmt.Sprintf("原单行 %s · 回补成本 %s · 小计 %s", line.SourceLineID, moneyYuan(line.LineCostCents), moneyYuan(line.LineTotalCents)),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"销售退货单",
		"sales-return",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "客户", Value: doc.CustomerName},
			{Label: "原单号", Value: doc.SourceDocNo},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		fmt.Sprintf("未税 %s · 税额 %s · 合计 %s", moneyYuan(doc.AmountExclTaxCents), moneyYuan(doc.AmountTaxCents), moneyYuan(doc.AmountTotalCents)),
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) ExportStockCount(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.stockCountService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.CountQty),
			UnitPrice:   "-",
			Note:        fmt.Sprintf("账面 %d · 差异 %d", line.SnapshotQty, line.DifferenceQty),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"盘点单",
		"stock-count",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		"",
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) ExportStockAdjust(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	lines := make([]exportLineItem, 0, len(doc.Lines))
	for _, line := range doc.Lines {
		lines = append(lines, exportLineItem{
			ProductName: line.ProductName,
			Qty:         fmt.Sprintf("%d", line.QtyDelta),
			UnitPrice:   "-",
			Note:        emptyDash(doc.Reason),
		})
	}
	workbook, filename, err := buildDocumentWorkbook(
		"调整单",
		"stock-adjust",
		doc.No,
		[]exportMetaItem{
			{Label: "状态", Value: dashboardStatusLabel(doc.Status)},
			{Label: "仓库", Value: doc.WarehouseName},
			{Label: "调整原因", Value: doc.Reason},
			{Label: "业务日期", Value: formatExcelTime(doc.OccurredAt)},
			{Label: "备注", Value: emptyDash(doc.Remark)},
		},
		lines,
		"",
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func buildDocumentWorkbook(
	title string,
	filePrefix string,
	docNo string,
	meta []exportMetaItem,
	lines []exportLineItem,
	footer string,
	now time.Time,
) ([]byte, string, error) {
	workbook, err := newWorkbookWithSheet("单据概览")
	if err != nil {
		return nil, "", err
	}
	workbook.NewSheet("明细行")
	titleStyle, headerStyle, bodyStyle, err := newWorkbookStyles(workbook)
	if err != nil {
		return nil, "", err
	}

	summarySheet := "单据概览"
	if err := workbook.MergeCell(summarySheet, "A1", "B1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(summarySheet, "A1", fmt.Sprintf("CloudPSI %s导出", title))
	workbook.SetCellStyle(summarySheet, "A1", "A1", titleStyle)
	workbook.SetCellValue(summarySheet, "A2", "单据编号")
	workbook.SetCellValue(summarySheet, "B2", docNo)
	workbook.SetCellValue(summarySheet, "A3", "导出时间")
	workbook.SetCellValue(summarySheet, "B3", now.In(time.Local).Format("2006-01-02 15:04:05"))
	workbook.SetColWidth(summarySheet, "A", "A", 18)
	workbook.SetColWidth(summarySheet, "B", "B", 34)

	startRow := 5
	for idx, item := range meta {
		row := startRow + idx
		workbook.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), item.Label)
		workbook.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), item.Value)
	}
	if len(meta) > 0 {
		workbook.SetCellStyle(summarySheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("B%d", startRow+len(meta)-1), bodyStyle)
	}
	if footer != "" {
		row := startRow + len(meta) + 1
		workbook.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), "汇总")
		workbook.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), footer)
		workbook.SetCellStyle(summarySheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), bodyStyle)
	}

	lineSheet := "明细行"
	if err := fillRow(workbook, lineSheet, 1, []any{"商品", "数量", "单价", "说明"}); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(lineSheet, "A1", "D1", headerStyle)
	workbook.SetColWidth(lineSheet, "A", "A", 24)
	workbook.SetColWidth(lineSheet, "B", "C", 14)
	workbook.SetColWidth(lineSheet, "D", "D", 48)
	if len(lines) == 0 {
		workbook.SetCellValue(lineSheet, "A2", "暂无明细")
		if err := workbook.MergeCell(lineSheet, "A2", "D2"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(lineSheet, "A2", "D2", bodyStyle)
	} else {
		for idx, line := range lines {
			row := 2 + idx
			if err := fillRow(workbook, lineSheet, row, []any{line.ProductName, line.Qty, line.UnitPrice, line.Note}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(lineSheet, "A2", fmt.Sprintf("D%d", len(lines)+1), bodyStyle)
	}

	workbook.SetActiveSheet(0)
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("cloudpsi-%s-%s.xlsx", filePrefix, docNo)
	return buffer.Bytes(), filename, nil
}

func sendWorkbookFile(ctx *gin.Context, filename string, workbook []byte) {
	ctx.Header("Content-Type", inventoryWorkbookContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.Data(http.StatusOK, inventoryWorkbookContentType, workbook)
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func formatTaxBps(value int64) string {
	return fmt.Sprintf("%.2f%%", float64(value)/100)
}

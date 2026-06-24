package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	setService "cloudpsi-backend/internal/usecase/settlement"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

const reconciliationWorkbookContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (c *Controllers) ExportCustomerReconciliation(ctx *gin.Context) {
	c.exportCounterpartyReconciliation(ctx, shared.SettlementCounterpartyCustomer, "customers", "客户")
}

func (c *Controllers) ExportSupplierReconciliation(ctx *gin.Context) {
	c.exportCounterpartyReconciliation(ctx, shared.SettlementCounterpartySupplier, "suppliers", "供应商")
}

func (c *Controllers) exportCounterpartyReconciliation(ctx *gin.Context, counterpartyType, filePrefix, titlePrefix string) {
	keyword := strings.TrimSpace(ctx.Query("keyword"))
	summaryLimit := parsePositiveInt(ctx.Query("summary_limit"), 1000, 5000)
	ledgerLimit := parsePositiveInt(ctx.Query("ledger_limit"), 2000, 10000)

	summaries, err := c.settlementService.ListCounterpartySummary(ctx, setService.ListSummaryParams{
		Actor:            actorScopeFromGin(ctx),
		CounterpartyType: counterpartyType,
		Keyword:          keyword,
		Limit:            summaryLimit,
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	ledgers, err := c.settlementService.ListLedgers(ctx, setService.ListLedgersParams{
		Actor:            actorScopeFromGin(ctx),
		CounterpartyType: counterpartyType,
		CounterpartyName: keyword,
		Limit:            ledgerLimit,
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	workbook, filename, err := buildReconciliationWorkbook(filePrefix, titlePrefix, keyword, summaries, ledgers, time.Now())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	ctx.Header("Content-Type", reconciliationWorkbookContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.Data(http.StatusOK, reconciliationWorkbookContentType, workbook)
}

func buildReconciliationWorkbook(
	filePrefix string,
	titlePrefix string,
	keyword string,
	summaries []setService.CounterpartySummary,
	ledgers []entities.SettlementLedger,
	now time.Time,
) ([]byte, string, error) {
	workbook := excelize.NewFile()
	summarySheet := "汇总"
	detailSheet := "单据明细"
	workbook.SetSheetName(workbook.GetSheetName(0), summarySheet)
	workbook.NewSheet(detailSheet)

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

	if err := workbook.MergeCell(summarySheet, "A1", "I1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(summarySheet, "A1", fmt.Sprintf("CloudPSI %s对账单", titlePrefix))
	workbook.SetCellStyle(summarySheet, "A1", "A1", titleStyle)
	workbook.SetCellValue(summarySheet, "A2", "导出时间")
	workbook.SetCellValue(summarySheet, "B2", now.In(time.Local).Format("2006-01-02 15:04:05"))
	workbook.SetCellValue(summarySheet, "A3", "筛选关键字")
	workbook.SetCellValue(summarySheet, "B3", fallbackKeyword(keyword))

	summaryHeaders := []any{"往来对象", "待处理笔数", "应收未结", "应付未结", "未结合计", "净未结", "应收总额", "应付总额", "已结合计"}
	if err := fillRow(workbook, summarySheet, 5, summaryHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(summarySheet, "A5", "I5", headerStyle)
	workbook.SetColWidth(summarySheet, "A", "A", 22)
	workbook.SetColWidth(summarySheet, "B", "I", 16)

	nextSummaryRow := 6
	if len(summaries) == 0 {
		workbook.SetCellValue(summarySheet, "A6", "暂无符合条件的对账摘要")
		if err := workbook.MergeCell(summarySheet, "A6", "I6"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(summarySheet, "A6", "I6", bodyStyle)
		nextSummaryRow = 7
	} else {
		for idx, item := range summaries {
			rowIndex := 6 + idx
			if err := fillRow(workbook, summarySheet, rowIndex, []any{
				item.CounterpartyName,
				item.OpenLedgerCount,
				moneyYuan(item.ReceivableOutstandingCents),
				moneyYuan(item.PayableOutstandingCents),
				moneyYuan(item.AmountOutstandingCents),
				moneyYuan(item.NetOutstandingCents),
				moneyYuan(item.ReceivableDueCents),
				moneyYuan(item.PayableDueCents),
				moneyYuan(item.AmountSettledCents),
			}); err != nil {
				return nil, "", err
			}
		}
		nextSummaryRow = 6 + len(summaries)
		workbook.SetCellStyle(summarySheet, "A6", fmt.Sprintf("I%d", nextSummaryRow-1), bodyStyle)
	}

	workbook.SetCellValue(summarySheet, fmt.Sprintf("A%d", nextSummaryRow+1), "说明")
	workbook.SetCellValue(summarySheet, fmt.Sprintf("B%d", nextSummaryRow+1), "净未结 = 应收未结 - 应付未结，正数代表对方仍欠我方，负数代表我方仍欠对方。")
	workbook.SetCellStyle(summarySheet, fmt.Sprintf("A%d", nextSummaryRow+1), fmt.Sprintf("B%d", nextSummaryRow+1), bodyStyle)

	if err := workbook.MergeCell(detailSheet, "A1", "L1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(detailSheet, "A1", fmt.Sprintf("CloudPSI %s对账单明细", titlePrefix))
	workbook.SetCellStyle(detailSheet, "A1", "A1", titleStyle)
	detailHeaders := []any{"往来对象", "方向", "单据类型", "单据编号", "状态", "应收/应付总额", "已结金额", "未结金额", "业务日期", "到期日期", "最近结算", "币种"}
	if err := fillRow(workbook, detailSheet, 3, detailHeaders); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(detailSheet, "A3", "L3", headerStyle)
	workbook.SetColWidth(detailSheet, "A", "A", 20)
	workbook.SetColWidth(detailSheet, "B", "E", 14)
	workbook.SetColWidth(detailSheet, "F", "H", 16)
	workbook.SetColWidth(detailSheet, "I", "K", 20)
	workbook.SetColWidth(detailSheet, "L", "L", 10)

	if len(ledgers) == 0 {
		workbook.SetCellValue(detailSheet, "A4", "暂无符合条件的单据明细")
		if err := workbook.MergeCell(detailSheet, "A4", "L4"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(detailSheet, "A4", "L4", bodyStyle)
	} else {
		for idx, item := range ledgers {
			rowIndex := 4 + idx
			if err := fillRow(workbook, detailSheet, rowIndex, []any{
				item.CounterpartyName,
				ledgerDirectionLabel(item.Direction),
				ledgerDocTypeLabel(item.SourceDocType),
				item.SourceDocNo,
				ledgerStatusLabel(item.Status),
				moneyYuan(item.AmountDueCents),
				moneyYuan(item.AmountSettledCents),
				moneyYuan(item.AmountOutstandingCents),
				formatExcelTime(item.OccurredAt),
				formatExcelTime(item.DueAt),
				formatExcelTime(item.LastSettledAt),
				item.Currency,
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(detailSheet, "A4", fmt.Sprintf("L%d", len(ledgers)+3), bodyStyle)
	}

	workbook.SetActiveSheet(0)
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("cloudpsi-%s-reconciliation-%s.xlsx", filePrefix, now.UTC().Format("20060102-150405"))
	return buffer.Bytes(), filename, nil
}

func fillRow(workbook *excelize.File, sheet string, row int, values []any) error {
	for idx, value := range values {
		cellName, err := excelize.CoordinatesToCellName(idx+1, row)
		if err != nil {
			return err
		}
		workbook.SetCellValue(sheet, cellName, value)
	}
	return nil
}

func moneyYuan(cents int64) string {
	return fmt.Sprintf("¥%.2f", float64(cents)/100)
}

func fallbackKeyword(keyword string) string {
	if strings.TrimSpace(keyword) == "" {
		return "全部"
	}
	return keyword
}

func formatExcelTime(value time.Time) string {
	if value.IsZero() {
		return "未记录"
	}
	return value.In(time.Local).Format("2006-01-02 15:04:05")
}

func ledgerDirectionLabel(direction string) string {
	switch direction {
	case shared.SettlementDirectionReceivable:
		return "应收"
	case shared.SettlementDirectionPayable:
		return "应付"
	default:
		return direction
	}
}

func ledgerStatusLabel(status string) string {
	switch status {
	case shared.SettlementStatusOpen:
		return "未结"
	case shared.SettlementStatusPartial:
		return "部分结清"
	case shared.SettlementStatusSettled:
		return "已结清"
	default:
		return status
	}
}

func ledgerDocTypeLabel(docType string) string {
	switch docType {
	case "PurchaseInbound":
		return "采购入库"
	case "PurchaseReturn":
		return "采购退货"
	case "SalesOutbound":
		return "销售出库"
	case "SalesReturn":
		return "销售退货"
	default:
		return docType
	}
}

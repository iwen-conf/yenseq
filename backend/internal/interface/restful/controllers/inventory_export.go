package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

const inventoryWorkbookContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type inventoryMovementRow struct {
	MovementType string
	WarehouseID  string
	ProductID    string
	ProductName  string
	QtyDelta     int64
	DocType      string
	DocNo        string
	OccurredAt   time.Time
	CreatedBy    string
}

func (c *Controllers) ExportInventorySummary(ctx *gin.Context) {
	wh, err := c.resolveInventoryWarehouse(ctx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	keyword := strings.TrimSpace(ctx.Query("keyword"))
	warehouseName := "无可用仓库"
	items := []repositories.InventoryItem{}
	if wh != nil {
		warehouseName = wh.Name
		items, err = c.repos.StockMovements.GetInventory(ctx, wh.ID, keyword)
		if err != nil {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
	}

	workbook, filename, err := buildInventorySummaryWorkbook(keyword, warehouseName, items, time.Now())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	ctx.Header("Content-Type", inventoryWorkbookContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.Data(http.StatusOK, inventoryWorkbookContentType, workbook)
}

func (c *Controllers) ExportStockMovements(ctx *gin.Context) {
	limit := parsePositiveInt(ctx.Query("limit"), 1000, 10000)
	productID := strings.TrimSpace(ctx.Query("product_id"))
	items, err := c.loadMovementExportRows(ctx, limit, productID)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	workbook, filename, err := buildStockMovementWorkbook(productID, items, time.Now())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	ctx.Header("Content-Type", inventoryWorkbookContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.Data(http.StatusOK, inventoryWorkbookContentType, workbook)
}

func (c *Controllers) loadMovementExportRows(ctx *gin.Context, limit int, productID string) ([]inventoryMovementRow, error) {
	type row struct {
		MovementType string
		WarehouseID  string
		ProductID    string
		ProductName  string
		QtyDelta     int64
		DocType      string
		DocNo        string
		OccurredAt   time.Time
		CreatedBy    string
	}

	q := c.db.WithContext(ctx).
		Table("stock_movements as sm").
		Select("sm.movement_type as movement_type, sm.warehouse_id as warehouse_id, sm.product_id as product_id, p.name as product_name, sm.qty_delta as qty_delta, sm.doc_type as doc_type, sm.doc_no as doc_no, sm.occurred_at as occurred_at, sm.created_by as created_by").
		Joins("left join products p on p.id = sm.product_id").
		Order("sm.occurred_at desc").
		Limit(limit)
	if productID != "" {
		q = q.Where("sm.product_id = ?", productID)
	}
	q = shared.ScopeWarehouseQuery(q, actorScopeFromGin(ctx), "sm.warehouse_id")

	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]inventoryMovementRow, 0, len(rows))
	for _, item := range rows {
		items = append(items, inventoryMovementRow{
			MovementType: item.MovementType,
			WarehouseID:  item.WarehouseID,
			ProductID:    item.ProductID,
			ProductName:  item.ProductName,
			QtyDelta:     item.QtyDelta,
			DocType:      item.DocType,
			DocNo:        item.DocNo,
			OccurredAt:   item.OccurredAt,
			CreatedBy:    item.CreatedBy,
		})
	}
	return items, nil
}

func buildInventorySummaryWorkbook(keyword, warehouseName string, items []repositories.InventoryItem, now time.Time) ([]byte, string, error) {
	workbook, err := newWorkbookWithSheet("库存汇总")
	if err != nil {
		return nil, "", err
	}
	titleStyle, headerStyle, bodyStyle, err := newWorkbookStyles(workbook)
	if err != nil {
		return nil, "", err
	}
	sheet := "库存汇总"
	if err := workbook.MergeCell(sheet, "A1", "D1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(sheet, "A1", "CloudPSI 库存汇总导出")
	workbook.SetCellStyle(sheet, "A1", "A1", titleStyle)
	workbook.SetCellValue(sheet, "A2", "导出时间")
	workbook.SetCellValue(sheet, "B2", now.In(time.Local).Format("2006-01-02 15:04:05"))
	workbook.SetCellValue(sheet, "A3", "仓库")
	workbook.SetCellValue(sheet, "B3", warehouseName)
	workbook.SetCellValue(sheet, "A4", "筛选关键字")
	workbook.SetCellValue(sheet, "B4", fallbackKeyword(keyword))

	if err := fillRow(workbook, sheet, 6, []any{"仓库", "商品编码", "商品名称", "账面库存"}); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(sheet, "A6", "D6", headerStyle)
	workbook.SetColWidth(sheet, "A", "A", 18)
	workbook.SetColWidth(sheet, "B", "C", 24)
	workbook.SetColWidth(sheet, "D", "D", 14)

	if len(items) == 0 {
		workbook.SetCellValue(sheet, "A7", "暂无库存数据")
		if err := workbook.MergeCell(sheet, "A7", "D7"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(sheet, "A7", "D7", bodyStyle)
	} else {
		for idx, item := range items {
			row := 7 + idx
			if err := fillRow(workbook, sheet, row, []any{
				warehouseName,
				item.ProductID,
				item.ProductName,
				item.OnHandQty,
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(sheet, "A7", fmt.Sprintf("D%d", len(items)+6), bodyStyle)
	}

	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("cloudpsi-inventory-summary-%s.xlsx", now.UTC().Format("20060102-150405"))
	return buffer.Bytes(), filename, nil
}

func buildStockMovementWorkbook(productID string, items []inventoryMovementRow, now time.Time) ([]byte, string, error) {
	workbook, err := newWorkbookWithSheet("库存流水")
	if err != nil {
		return nil, "", err
	}
	titleStyle, headerStyle, bodyStyle, err := newWorkbookStyles(workbook)
	if err != nil {
		return nil, "", err
	}
	sheet := "库存流水"
	if err := workbook.MergeCell(sheet, "A1", "H1"); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(sheet, "A1", "CloudPSI 库存流水导出")
	workbook.SetCellStyle(sheet, "A1", "A1", titleStyle)
	workbook.SetCellValue(sheet, "A2", "导出时间")
	workbook.SetCellValue(sheet, "B2", now.In(time.Local).Format("2006-01-02 15:04:05"))
	workbook.SetCellValue(sheet, "A3", "商品过滤")
	workbook.SetCellValue(sheet, "B3", fallbackKeyword(productID))

	if err := fillRow(workbook, sheet, 5, []any{"时间", "流水类型", "商品编码", "商品名称", "数量变化", "仓库", "关联单据", "操作人"}); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(sheet, "A5", "H5", headerStyle)
	workbook.SetColWidth(sheet, "A", "A", 20)
	workbook.SetColWidth(sheet, "B", "B", 18)
	workbook.SetColWidth(sheet, "C", "D", 22)
	workbook.SetColWidth(sheet, "E", "F", 14)
	workbook.SetColWidth(sheet, "G", "H", 20)

	if len(items) == 0 {
		workbook.SetCellValue(sheet, "A6", "暂无库存流水")
		if err := workbook.MergeCell(sheet, "A6", "H6"); err != nil {
			return nil, "", err
		}
		workbook.SetCellStyle(sheet, "A6", "H6", bodyStyle)
	} else {
		for idx, item := range items {
			row := 6 + idx
			if err := fillRow(workbook, sheet, row, []any{
				formatExcelTime(item.OccurredAt),
				inventoryMovementLabel(item.MovementType),
				item.ProductID,
				item.ProductName,
				item.QtyDelta,
				item.WarehouseID,
				fmt.Sprintf("%s %s", item.DocType, item.DocNo),
				item.CreatedBy,
			}); err != nil {
				return nil, "", err
			}
		}
		workbook.SetCellStyle(sheet, "A6", fmt.Sprintf("H%d", len(items)+5), bodyStyle)
	}

	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("cloudpsi-stock-movements-%s.xlsx", now.UTC().Format("20060102-150405"))
	return buffer.Bytes(), filename, nil
}

func inventoryMovementLabel(value string) string {
	switch value {
	case "INBOUND_PURCHASE":
		return "采购入库"
	case "OUTBOUND_SALE":
		return "销售出库"
	case "OUTBOUND_PURCHASE_RETURN":
		return "采购退货"
	case "INBOUND_SALES_RETURN":
		return "销售退货"
	case "COUNT_CORRECTION":
		return "盘点修正"
	case "ADJUST_UP":
		return "调整增加"
	case "ADJUST_DOWN":
		return "调整减少"
	default:
		return value
	}
}

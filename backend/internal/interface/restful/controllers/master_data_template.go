package controllers

import (
	"fmt"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func (c *Controllers) DownloadProductImportTemplate(ctx *gin.Context) {
	workbook, filename, err := buildMasterDataTemplateWorkbook(
		"商品导入模板",
		"商品模板",
		[]string{"商品名称", "SKU", "分类", "单位", "默认采购价", "默认销售价", "默认税率", "低库存阈值", "状态"},
		[]string{"经典可乐", "COLA-001", "饮料", "瓶", "3.2", "5.8", "13", "8", "active"},
		[]string{
			"支持 .csv / .xlsx 导入",
			"优先按 SKU 匹配，未命中时按商品名称匹配",
			"默认税率填写百分比，例如 13",
		},
		"cloudpsi-products-import-template",
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) DownloadSupplierImportTemplate(ctx *gin.Context) {
	workbook, filename, err := buildMasterDataTemplateWorkbook(
		"供应商导入模板",
		"供应商模板",
		[]string{"名称", "联系人", "电话", "邮箱", "地址", "税号", "账期", "状态"},
		[]string{"杭州供应商", "老王", "13300000000", "supplier@example.com", "杭州滨江", "TAX-S001", "30", "active"},
		[]string{
			"支持 .csv / .xlsx 导入",
			"按供应商名称匹配，命中时更新原记录",
			"账期填写整数天数",
		},
		"cloudpsi-suppliers-import-template",
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func (c *Controllers) DownloadCustomerImportTemplate(ctx *gin.Context) {
	workbook, filename, err := buildMasterDataTemplateWorkbook(
		"客户导入模板",
		"客户模板",
		[]string{"名称", "联系人", "电话", "邮箱", "地址", "税号", "账期", "状态"},
		[]string{"零售客户", "小李", "18800000000", "customer@example.com", "上海徐汇", "TAX-C001", "15", "active"},
		[]string{
			"支持 .csv / .xlsx 导入",
			"按客户名称匹配，命中时更新原记录",
			"账期填写整数天数",
		},
		"cloudpsi-customers-import-template",
		time.Now(),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	sendWorkbookFile(ctx, filename, workbook)
}

func buildMasterDataTemplateWorkbook(
	title string,
	sheetName string,
	headers []string,
	sampleRow []string,
	tips []string,
	filePrefix string,
	now time.Time,
) ([]byte, string, error) {
	workbook, err := newWorkbookWithSheet(sheetName)
	if err != nil {
		return nil, "", err
	}
	titleStyle, headerStyle, bodyStyle, err := newWorkbookStyles(workbook)
	if err != nil {
		return nil, "", err
	}

	maxColumn := len(headers)
	if maxColumn < 1 {
		maxColumn = 1
	}
	endCell, err := excelColumnName(maxColumn)
	if err != nil {
		return nil, "", err
	}

	if err := workbook.MergeCell(sheetName, "A1", fmt.Sprintf("%s1", endCell)); err != nil {
		return nil, "", err
	}
	workbook.SetCellValue(sheetName, "A1", fmt.Sprintf("CloudPSI %s", title))
	workbook.SetCellStyle(sheetName, "A1", "A1", titleStyle)
	workbook.SetCellValue(sheetName, "A2", "导出时间")
	workbook.SetCellValue(sheetName, "B2", now.In(time.Local).Format("2006-01-02 15:04:05"))

	headerValues := make([]any, 0, len(headers))
	for _, item := range headers {
		headerValues = append(headerValues, item)
	}
	if err := fillRow(workbook, sheetName, 4, headerValues); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(sheetName, "A4", fmt.Sprintf("%s4", endCell), headerStyle)

	sampleValues := make([]any, 0, len(sampleRow))
	for _, item := range sampleRow {
		sampleValues = append(sampleValues, item)
	}
	if err := fillRow(workbook, sheetName, 5, sampleValues); err != nil {
		return nil, "", err
	}
	workbook.SetCellStyle(sheetName, "A5", fmt.Sprintf("%s5", endCell), bodyStyle)

	workbook.SetColWidth(sheetName, "A", endCell, 18)

	tipSheet := "导入说明"
	workbook.NewSheet(tipSheet)
	workbook.SetCellValue(tipSheet, "A1", "导入说明")
	workbook.SetCellStyle(tipSheet, "A1", "A1", titleStyle)
	for idx, tip := range tips {
		workbook.SetCellValue(tipSheet, fmt.Sprintf("A%d", idx+3), tip)
	}
	workbook.SetCellStyle(tipSheet, "A3", fmt.Sprintf("A%d", len(tips)+2), bodyStyle)
	workbook.SetColWidth(tipSheet, "A", "A", 56)

	workbook.SetActiveSheet(0)
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("%s-%s.xlsx", filePrefix, now.UTC().Format("20060102-150405"))
	return buffer.Bytes(), filename, nil
}

func excelColumnName(index int) (string, error) {
	cell, err := excelize.CoordinatesToCellName(index, 1)
	if err != nil {
		return "", err
	}
	return string(cell[:len(cell)-1]), nil
}

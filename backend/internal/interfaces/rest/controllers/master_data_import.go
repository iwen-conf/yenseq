package controllers

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type importSummary struct {
	CreatedCount int `json:"created_count"`
	UpdatedCount int `json:"updated_count"`
	SkippedCount int `json:"skipped_count"`
	TotalRows    int `json:"total_rows"`
}

func (c *Controllers) ImportProducts(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		responses.BadRequest(ctx, "FILE_REQUIRED", "请上传商品导入文件")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		responses.BadRequest(ctx, "FILE_OPEN_FAILED", "导入文件无法读取")
		return
	}
	defer func() { _ = file.Close() }()

	rows, err := parseImportRows(fileHeader, file)
	if err != nil {
		responses.BadRequest(ctx, "INVALID_IMPORT_FILE", err.Error())
		return
	}

	now := time.Now().UTC()
	summary := importSummary{TotalRows: len(rows)}
	for _, row := range rows {
		if row.empty {
			summary.SkippedCount++
			continue
		}
		body, err := buildImportedProductBody(row)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		current, err := c.findProductForImport(ctx, body)
		if err != nil {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
		item, err := buildProductEntity(current, body)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := c.repos.Products.Create(ctx, item); err != nil {
				respondMasterDataWriteError(ctx, err, "导入商品时发现名称或编码冲突")
				return
			}
			summary.CreatedCount++
			continue
		}
		item.UpdatedAt = now
		if err := c.repos.Products.Update(ctx, item); err != nil {
			respondMasterDataWriteError(ctx, err, "导入商品时发现名称或编码冲突")
			return
		}
		summary.UpdatedCount++
	}

	responses.Success(ctx, summary)
}

func (c *Controllers) ImportSuppliers(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		responses.BadRequest(ctx, "FILE_REQUIRED", "请上传供应商导入文件")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		responses.BadRequest(ctx, "FILE_OPEN_FAILED", "导入文件无法读取")
		return
	}
	defer func() { _ = file.Close() }()

	rows, err := parseImportRows(fileHeader, file)
	if err != nil {
		responses.BadRequest(ctx, "INVALID_IMPORT_FILE", err.Error())
		return
	}

	now := time.Now().UTC()
	summary := importSummary{TotalRows: len(rows)}
	for _, row := range rows {
		if row.empty {
			summary.SkippedCount++
			continue
		}
		body, err := buildImportedPartyBody(row)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		current, err := c.repos.Suppliers.GetByName(ctx, strings.TrimSpace(body.Name))
		if err != nil {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
		item, err := buildSupplierEntity(current, body)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := c.repos.Suppliers.Create(ctx, item); err != nil {
				respondMasterDataWriteError(ctx, err, "导入供应商时发现名称冲突")
				return
			}
			summary.CreatedCount++
			continue
		}
		item.UpdatedAt = now
		if err := c.repos.Suppliers.Update(ctx, item); err != nil {
			respondMasterDataWriteError(ctx, err, "导入供应商时发现名称冲突")
			return
		}
		summary.UpdatedCount++
	}

	responses.Success(ctx, summary)
}

func (c *Controllers) ImportCustomers(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		responses.BadRequest(ctx, "FILE_REQUIRED", "请上传客户导入文件")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		responses.BadRequest(ctx, "FILE_OPEN_FAILED", "导入文件无法读取")
		return
	}
	defer func() { _ = file.Close() }()

	rows, err := parseImportRows(fileHeader, file)
	if err != nil {
		responses.BadRequest(ctx, "INVALID_IMPORT_FILE", err.Error())
		return
	}

	now := time.Now().UTC()
	summary := importSummary{TotalRows: len(rows)}
	for _, row := range rows {
		if row.empty {
			summary.SkippedCount++
			continue
		}
		body, err := buildImportedPartyBody(row)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		current, err := c.repos.Customers.GetByName(ctx, strings.TrimSpace(body.Name))
		if err != nil {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
		item, err := buildCustomerEntity(current, body)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_IMPORT_ROW", fmt.Sprintf("第 %d 行：%s", row.rowNo, err.Error()))
			return
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := c.repos.Customers.Create(ctx, item); err != nil {
				respondMasterDataWriteError(ctx, err, "导入客户时发现名称冲突")
				return
			}
			summary.CreatedCount++
			continue
		}
		item.UpdatedAt = now
		if err := c.repos.Customers.Update(ctx, item); err != nil {
			respondMasterDataWriteError(ctx, err, "导入客户时发现名称冲突")
			return
		}
		summary.UpdatedCount++
	}

	responses.Success(ctx, summary)
}

type importedSheetRow struct {
	rowNo int
	cells map[string]string
	empty bool
}

func parseImportRows(fileHeader *multipart.FileHeader, reader io.Reader) ([]importedSheetRow, error) {
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch ext {
	case ".csv":
		return parseCSVRows(reader)
	case ".xlsx":
		return parseXLSXRows(reader)
	default:
		return nil, fmt.Errorf("仅支持 .csv 或 .xlsx 文件")
	}
}

func parseCSVRows(reader io.Reader) ([]importedSheetRow, error) {
	csvReader := csv.NewReader(reader)
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV 文件格式错误")
	}
	return parseImportRecords(records)
}

func parseXLSXRows(reader io.Reader) ([]importedSheetRow, error) {
	workbook, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("Excel 文件格式错误")
	}
	defer func() { _ = workbook.Close() }()

	sheets := workbook.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel 文件没有工作表")
	}
	rows, err := workbook.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("Excel 文件读取失败")
	}
	return parseImportRecords(rows)
}

func parseImportRecords(records [][]string) ([]importedSheetRow, error) {
	if len(records) == 0 {
		return nil, fmt.Errorf("导入文件为空")
	}
	headerMap := make(map[int]string)
	for idx, value := range records[0] {
		header := normalizeImportHeader(value)
		if header != "" {
			headerMap[idx] = header
		}
	}
	if len(headerMap) == 0 {
		return nil, fmt.Errorf("导入文件缺少表头")
	}

	rows := make([]importedSheetRow, 0, len(records)-1)
	for idx, record := range records[1:] {
		item := importedSheetRow{
			rowNo: idx + 2,
			cells: make(map[string]string),
			empty: true,
		}
		for colIdx, header := range headerMap {
			if colIdx >= len(record) {
				continue
			}
			value := strings.TrimSpace(record[colIdx])
			if value != "" {
				item.empty = false
			}
			item.cells[header] = value
		}
		rows = append(rows, item)
	}
	return rows, nil
}

func normalizeImportHeader(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	replacer := strings.NewReplacer(" ", "", "_", "", "-", "", "（", "", "）", "", "(", "", ")", "", "：", "", ":", "")
	value = replacer.Replace(value)
	switch value {
	case "商品名称", "名称", "name":
		return "name"
	case "sku", "skucode", "商品编码", "编码":
		return "sku_code"
	case "条码", "barcode":
		return "barcode"
	case "分类", "category", "categoryname":
		return "category_name"
	case "单位", "unit", "unitname":
		return "unit_name"
	case "默认采购价", "采购价", "进价", "defaultpurchaseprice":
		return "default_purchase_price"
	case "默认销售价", "销售价", "售价", "defaultsaleprice":
		return "default_sale_price"
	case "默认税率", "税率", "taxrate":
		return "default_tax_rate"
	case "低库存阈值", "预警阈值", "threshold", "lowstockthreshold":
		return "low_stock_threshold"
	case "状态", "status":
		return "status"
	case "联系人", "contact", "contactname":
		return "contact_name"
	case "电话", "手机", "phone":
		return "phone"
	case "邮箱", "email":
		return "email"
	case "地址", "address":
		return "address"
	case "税号", "taxno":
		return "tax_no"
	case "账期", "账期天数", "paymentterm", "paymenttermdays":
		return "payment_term_days"
	default:
		return ""
	}
}

func buildImportedProductBody(row importedSheetRow) (productBody, error) {
	body := productBody{
		Name:         row.cells["name"],
		SKUCode:      row.cells["sku_code"],
		Barcode:      row.cells["barcode"],
		CategoryName: row.cells["category_name"],
		UnitName:     defaultIfEmpty(row.cells["unit_name"], "件"),
		TaxMode:      "EXCLUSIVE",
		Status:       defaultIfEmpty(row.cells["status"], "active"),
	}

	purchasePrice, err := parseMoneyCell(row.cells["default_purchase_price"])
	if err != nil {
		return body, fmt.Errorf("默认采购价格式错误")
	}
	salePrice, err := parseMoneyCell(row.cells["default_sale_price"])
	if err != nil {
		return body, fmt.Errorf("默认销售价格式错误")
	}
	taxRate, err := parseRateCell(row.cells["default_tax_rate"])
	if err != nil {
		return body, fmt.Errorf("默认税率格式错误")
	}
	threshold, err := parseIntCell(row.cells["low_stock_threshold"])
	if err != nil {
		return body, fmt.Errorf("低库存阈值格式错误")
	}
	body.DefaultPurchasePriceCents = purchasePrice
	body.DefaultSalePriceCents = salePrice
	body.DefaultTaxRateBps = taxRate
	body.LowStockThreshold = threshold
	return body, nil
}

func buildImportedPartyBody(row importedSheetRow) (partyBody, error) {
	body := partyBody{
		Name:        row.cells["name"],
		ContactName: row.cells["contact_name"],
		Phone:       row.cells["phone"],
		Email:       row.cells["email"],
		Address:     row.cells["address"],
		TaxNo:       row.cells["tax_no"],
		Status:      defaultIfEmpty(row.cells["status"], "active"),
	}
	paymentTermDays, err := parseIntCell(row.cells["payment_term_days"])
	if err != nil {
		return body, fmt.Errorf("账期格式错误")
	}
	body.PaymentTermDays = int(paymentTermDays)
	return body, nil
}

func (c *Controllers) findProductForImport(ctx *gin.Context, body productBody) (*entities.Product, error) {
	if sku := strings.TrimSpace(body.SKUCode); sku != "" {
		item, err := c.repos.Products.GetBySKUCode(ctx, sku)
		if err != nil {
			return nil, err
		}
		if item != nil {
			return item, nil
		}
	}
	return c.repos.Products.GetByName(ctx, strings.TrimSpace(body.Name))
}

func parseMoneyCell(raw string) (int64, error) {
	value := strings.TrimSpace(strings.TrimPrefix(raw, "¥"))
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	return int64(math.Round(parsed * 100)), nil
}

func parseRateCell(raw string) (int, error) {
	value := strings.TrimSpace(strings.TrimSuffix(raw, "%"))
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	return int(math.Round(parsed * 100)), nil
}

func parseIntCell(raw string) (int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}

func defaultIfEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

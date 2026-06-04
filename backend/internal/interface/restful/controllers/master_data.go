package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type productBody struct {
	Name                      string `json:"name"`
	SKUCode                   string `json:"sku_code"`
	Barcode                   string `json:"barcode"`
	CategoryID                string `json:"category_id"`
	CategoryName              string `json:"category_name"`
	UnitName                  string `json:"unit_name"`
	DefaultPurchasePriceCents int64  `json:"default_purchase_price_cents"`
	DefaultSalePriceCents     int64  `json:"default_sale_price_cents"`
	DefaultTaxRateBps         int    `json:"default_tax_rate_bps"`
	TaxMode                   string `json:"tax_mode"`
	LowStockThreshold         int64  `json:"low_stock_threshold"`
	Status                    string `json:"status"`
}

type productCategoryBody struct {
	ParentID     string `json:"parent_id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	CodingPrefix string `json:"coding_prefix"`
	SKUPadding   int    `json:"sku_padding"`
	SKUSeparator string `json:"sku_separator"`
	Status       string `json:"status"`
}

type partyBody struct {
	Name            string `json:"name"`
	ContactName     string `json:"contact_name"`
	Phone           string `json:"phone"`
	Email           string `json:"email"`
	Address         string `json:"address"`
	TaxNo           string `json:"tax_no"`
	PaymentTermDays int    `json:"payment_term_days"`
	Status          string `json:"status"`
}

func (c *Controllers) ListProducts(ctx *gin.Context) {
	items, err := c.repos.Products.List(ctx, parsePositiveInt(ctx.Query("limit"), 100, 500), strings.TrimSpace(ctx.Query("keyword")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetProduct(ctx *gin.Context) {
	item, err := c.repos.Products.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) CreateProduct(ctx *gin.Context) {
	var b productBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.buildProductEntity(ctx, nil, b)
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	item.ID = uuid.NewString()
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = item.CreatedAt
	if err := c.repos.Products.Create(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "商品名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateProduct(ctx *gin.Context) {
	var b productBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	current, err := c.repos.Products.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if current == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品不存在")
		return
	}
	item, err := c.buildProductEntity(ctx, current, b)
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	item.UpdatedAt = time.Now().UTC()
	if err := c.repos.Products.Update(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "商品名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListProductCategories(ctx *gin.Context) {
	items, err := c.repos.ProductCategories.List(ctx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) CreateProductCategory(ctx *gin.Context) {
	var b productCategoryBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.buildProductCategoryEntity(ctx, nil, b)
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	item.ID = uuid.NewString()
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = item.CreatedAt
	if err := c.repos.ProductCategories.Create(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "商品分类编码已存在")
		return
	}
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateProductCategory(ctx *gin.Context) {
	var b productCategoryBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	current, err := c.repos.ProductCategories.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if current == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品分类不存在")
		return
	}
	item, err := c.buildProductCategoryEntity(ctx, current, b)
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	item.UpdatedAt = time.Now().UTC()
	if err := c.repos.ProductCategories.Update(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "商品分类编码已存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteProductCategory(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	current, err := c.repos.ProductCategories.GetByID(ctx, id)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if current == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品分类不存在")
		return
	}
	children, err := c.repos.ProductCategories.ListChildren(ctx, &current.ID)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if len(children) > 0 {
		responses.Conflict(ctx, "CATEGORY_HAS_CHILDREN", "请先删除子分类")
		return
	}
	usageCount, err := c.repos.Products.CountByCategoryID(ctx, current.ID)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if usageCount > 0 {
		responses.Conflict(ctx, "PRODUCT_CATEGORY_IN_USE", "已有商品引用该分类")
		return
	}
	if err := c.repos.ProductCategories.Delete(ctx, current.ID); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) PeekNextProductCategorySKU(ctx *gin.Context) {
	code, err := c.repos.ProductCategories.PeekNextSKU(ctx, ctx.Param("id"))
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	responses.Success(ctx, gin.H{"next_sku_code": code})
}

func (c *Controllers) ListSuppliers(ctx *gin.Context) {
	items, err := c.repos.Suppliers.List(ctx, parsePositiveInt(ctx.Query("limit"), 100, 500), strings.TrimSpace(ctx.Query("keyword")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetSupplier(ctx *gin.Context) {
	item, err := c.repos.Suppliers.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "供应商不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) CreateSupplier(ctx *gin.Context) {
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := buildSupplierEntity(nil, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "供应商参数不合法")
		return
	}
	item.ID = uuid.NewString()
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = item.CreatedAt
	if err := c.repos.Suppliers.Create(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "供应商名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateSupplier(ctx *gin.Context) {
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	current, err := c.repos.Suppliers.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if current == nil {
		responses.NotFound(ctx, "NOT_FOUND", "供应商不存在")
		return
	}
	item, err := buildSupplierEntity(current, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "供应商参数不合法")
		return
	}
	item.UpdatedAt = time.Now().UTC()
	if err := c.repos.Suppliers.Update(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "供应商名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListCustomers(ctx *gin.Context) {
	items, err := c.repos.Customers.List(ctx, parsePositiveInt(ctx.Query("limit"), 100, 500), strings.TrimSpace(ctx.Query("keyword")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetCustomer(ctx *gin.Context) {
	item, err := c.repos.Customers.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "客户不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) CreateCustomer(ctx *gin.Context) {
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := buildCustomerEntity(nil, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "客户参数不合法")
		return
	}
	item.ID = uuid.NewString()
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = item.CreatedAt
	if err := c.repos.Customers.Create(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "客户名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateCustomer(ctx *gin.Context) {
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	current, err := c.repos.Customers.GetByID(ctx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if current == nil {
		responses.NotFound(ctx, "NOT_FOUND", "客户不存在")
		return
	}
	item, err := buildCustomerEntity(current, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "客户参数不合法")
		return
	}
	item.UpdatedAt = time.Now().UTC()
	if err := c.repos.Customers.Update(ctx, item); err != nil {
		respondMasterDataWriteError(ctx, err, "客户名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListWarehouses(ctx *gin.Context) {
	items, err := c.repos.Warehouses.List(ctx, parsePositiveInt(ctx.Query("limit"), 20, 100), strings.TrimSpace(ctx.Query("keyword")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if len(items) == 0 {
		wh, ensureErr := c.ensureDefaultWarehouse(ctx)
		if ensureErr != nil {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
		items = []entities.Warehouse{*wh}
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) buildProductEntity(ctx *gin.Context, current *entities.Product, b productBody) (*entities.Product, error) {
	if strings.TrimSpace(b.Name) == "" {
		return nil, errFieldRequired("NAME_REQUIRED")
	}
	if b.DefaultPurchasePriceCents < 0 || b.DefaultSalePriceCents < 0 || b.LowStockThreshold < 0 {
		return nil, errFieldRequired("INVALID_AMOUNT")
	}
	if b.DefaultTaxRateBps < 0 || b.DefaultTaxRateBps > 10000 {
		return nil, errFieldRequired("INVALID_TAX_RATE")
	}
	item := &entities.Product{}
	if current != nil {
		*item = *current
	}

	var categoryID *string
	categoryName := strings.TrimSpace(b.CategoryName)
	if rawCategoryID := strings.TrimSpace(b.CategoryID); rawCategoryID != "" {
		category, err := c.repos.ProductCategories.GetByID(ctx, rawCategoryID)
		if err != nil {
			return nil, err
		}
		if category == nil {
			return nil, errFieldRequired("CATEGORY_NOT_FOUND")
		}
		categoryID = &category.ID
		categoryName = category.Name
	}

	item.Name = strings.TrimSpace(b.Name)
	item.SKUCode = strings.TrimSpace(b.SKUCode)
	item.Barcode = strings.TrimSpace(b.Barcode)
	item.CategoryID = categoryID
	item.CategoryName = categoryName
	item.UnitName = strings.TrimSpace(b.UnitName)
	item.DefaultPurchasePriceCents = b.DefaultPurchasePriceCents
	item.DefaultSalePriceCents = b.DefaultSalePriceCents
	item.DefaultTaxRateBps = b.DefaultTaxRateBps
	item.LowStockThreshold = b.LowStockThreshold
	item.TaxMode = normalizeTaxMode(b.TaxMode)
	item.Status = normalizeStatus(b.Status)
	return item, nil
}

func (c *Controllers) buildProductCategoryEntity(ctx *gin.Context, current *entities.ProductCategory, b productCategoryBody) (*entities.ProductCategory, error) {
	if strings.TrimSpace(b.Name) == "" {
		return nil, errFieldRequired("NAME_REQUIRED")
	}

	item := &entities.ProductCategory{}
	if current != nil {
		*item = *current
	}

	var parent *entities.ProductCategory
	var parentID *string
	rawParentID := strings.TrimSpace(b.ParentID)
	if rawParentID != "" {
		found, err := c.repos.ProductCategories.GetByID(ctx, rawParentID)
		if err != nil {
			return nil, err
		}
		if found == nil {
			return nil, errFieldRequired("PARENT_CATEGORY_NOT_FOUND")
		}
		parent = found
		parentID = &found.ID
	}

	code := strings.TrimSpace(strings.ToUpper(b.Code))
	if code == "" {
		code = slugifyCategoryCode(b.Name)
	}
	codingPrefix := strings.TrimSpace(strings.ToUpper(b.CodingPrefix))
	if codingPrefix == "" {
		codingPrefix = code
	}
	padding := b.SKUPadding
	if padding <= 0 {
		padding = 4
	}
	separator := strings.TrimSpace(b.SKUSeparator)
	if separator == "" {
		separator = "-"
	}

	item.ParentID = parentID
	item.Code = code
	item.Name = strings.TrimSpace(b.Name)
	item.CodingPrefix = codingPrefix
	item.SKUPadding = padding
	item.SKUSeparator = separator
	item.Status = normalizeStatus(b.Status)
	item.Path = buildCategoryPath(parent, code)
	item.Depth = categoryDepth(parent)
	return item, nil
}

func buildSupplierEntity(current *entities.Supplier, b partyBody) (*entities.Supplier, error) {
	if strings.TrimSpace(b.Name) == "" {
		return nil, errFieldRequired("NAME_REQUIRED")
	}
	if b.PaymentTermDays < 0 {
		return nil, errFieldRequired("INVALID_PAYMENT_TERM")
	}
	item := &entities.Supplier{}
	if current != nil {
		*item = *current
	}
	item.Name = strings.TrimSpace(b.Name)
	item.ContactName = strings.TrimSpace(b.ContactName)
	item.Phone = strings.TrimSpace(b.Phone)
	item.Email = strings.TrimSpace(b.Email)
	item.Address = strings.TrimSpace(b.Address)
	item.TaxNo = strings.TrimSpace(b.TaxNo)
	item.PaymentTermDays = b.PaymentTermDays
	item.Status = normalizeStatus(b.Status)
	return item, nil
}

func buildCustomerEntity(current *entities.Customer, b partyBody) (*entities.Customer, error) {
	if strings.TrimSpace(b.Name) == "" {
		return nil, errFieldRequired("NAME_REQUIRED")
	}
	if b.PaymentTermDays < 0 {
		return nil, errFieldRequired("INVALID_PAYMENT_TERM")
	}
	item := &entities.Customer{}
	if current != nil {
		*item = *current
	}
	item.Name = strings.TrimSpace(b.Name)
	item.ContactName = strings.TrimSpace(b.ContactName)
	item.Phone = strings.TrimSpace(b.Phone)
	item.Email = strings.TrimSpace(b.Email)
	item.Address = strings.TrimSpace(b.Address)
	item.TaxNo = strings.TrimSpace(b.TaxNo)
	item.PaymentTermDays = b.PaymentTermDays
	item.Status = normalizeStatus(b.Status)
	return item, nil
}

func normalizeTaxMode(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "INCLUSIVE":
		return "INCLUSIVE"
	default:
		return "EXCLUSIVE"
	}
}

func normalizeStatus(raw string) string {
	status := strings.TrimSpace(raw)
	if status == "" {
		return "active"
	}
	return status
}

func respondMasterDataWriteError(ctx *gin.Context, err error, message string) {
	if isUniqueConstraintText(err) {
		responses.Conflict(ctx, "NAME_CONFLICT", message)
		return
	}
	responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
}

func handleProductWriteError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "NAME_REQUIRED":
		responses.BadRequest(ctx, "NAME_REQUIRED", "名称不能为空")
	case "INVALID_AMOUNT":
		responses.BadRequest(ctx, "INVALID_AMOUNT", "金额或库存阈值不能为负")
	case "INVALID_TAX_RATE":
		responses.BadRequest(ctx, "INVALID_TAX_RATE", "税率必须在 0~10000 之间")
	case "CATEGORY_NOT_FOUND":
		responses.BadRequest(ctx, "CATEGORY_NOT_FOUND", "商品分类不存在")
	case "PARENT_CATEGORY_NOT_FOUND":
		responses.BadRequest(ctx, "PARENT_CATEGORY_NOT_FOUND", "父级商品分类不存在")
	case "CATEGORY_ID_REQUIRED":
		responses.BadRequest(ctx, "CATEGORY_ID_REQUIRED", "缺少商品分类")
	default:
		if isUniqueConstraintText(err) {
			responses.Conflict(ctx, "NAME_CONFLICT", "名称或编码冲突")
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

func isUniqueConstraintText(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

type fieldError string

func (e fieldError) Error() string { return string(e) }

func errFieldRequired(code string) error {
	return fieldError(code)
}

func buildCategoryPath(parent *entities.ProductCategory, code string) string {
	if parent == nil {
		return "/" + code
	}
	return strings.TrimRight(parent.Path, "/") + "/" + code
}

func categoryDepth(parent *entities.ProductCategory) int {
	if parent == nil {
		return 0
	}
	return parent.Depth + 1
}

func slugifyCategoryCode(name string) string {
	name = strings.TrimSpace(strings.ToUpper(name))
	if name == "" {
		return "CATEGORY"
	}
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	code := strings.Trim(b.String(), "-")
	if code == "" {
		return "CATEGORY"
	}
	return code
}

package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type productBody struct {
	Name                      string `json:"name"`
	SKUCode                   string `json:"sku_code"`
	Barcode                   string `json:"barcode"`
	CategoryName              string `json:"category_name"`
	UnitName                  string `json:"unit_name"`
	DefaultPurchasePriceCents int64  `json:"default_purchase_price_cents"`
	DefaultSalePriceCents     int64  `json:"default_sale_price_cents"`
	DefaultTaxRateBps         int    `json:"default_tax_rate_bps"`
	TaxMode                   string `json:"tax_mode"`
	LowStockThreshold         int64  `json:"low_stock_threshold"`
	Status                    string `json:"status"`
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
	item, err := buildProductEntity(nil, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "商品参数不合法")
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
	item, err := buildProductEntity(current, b)
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "商品参数不合法")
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

func buildProductEntity(current *entities.Product, b productBody) (*entities.Product, error) {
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
	item.Name = strings.TrimSpace(b.Name)
	item.SKUCode = strings.TrimSpace(b.SKUCode)
	item.Barcode = strings.TrimSpace(b.Barcode)
	item.CategoryName = strings.TrimSpace(b.CategoryName)
	item.UnitName = strings.TrimSpace(b.UnitName)
	item.DefaultPurchasePriceCents = b.DefaultPurchasePriceCents
	item.DefaultSalePriceCents = b.DefaultSalePriceCents
	item.DefaultTaxRateBps = b.DefaultTaxRateBps
	item.LowStockThreshold = b.LowStockThreshold
	item.TaxMode = normalizeTaxMode(b.TaxMode)
	item.Status = normalizeStatus(b.Status)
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

package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	"github.com/gin-gonic/gin"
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

type supplierProductBody struct {
	ID               string     `json:"id"`
	ProductID        string     `json:"product_id"`
	ProductName      string     `json:"product_name"`
	SupplierSKU      string     `json:"supplier_sku"`
	Status           string     `json:"status"`
	IsPrimary        bool       `json:"is_primary"`
	PriceCents       int64      `json:"price_cents"`
	TaxRateBps       int        `json:"tax_rate_bps"`
	MinOrderQty      int64      `json:"min_order_qty"`
	LeadDays         int        `json:"lead_days"`
	DeliveryWeekdays string     `json:"delivery_weekdays"`
	CutoffTime       string     `json:"cutoff_time"`
	ValidFrom        *time.Time `json:"valid_from"`
	ValidTo          *time.Time `json:"valid_to"`
}

func (c *Controllers) ListProducts(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListProducts(ctx.Request.Context(), parsePositiveInt(ctx.Query("limit"), 100, 500), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetProduct(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := service.GetProduct(ctx.Request.Context(), ctx.Param("id"))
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
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b productBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateProduct(ctx.Request.Context(), productParamsFromBody(b))
	if err != nil {
		if handleProductFieldError(ctx, err) {
			return
		}
		respondMasterDataWriteError(ctx, err, "商品名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateProduct(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b productBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateProduct(ctx.Request.Context(), ctx.Param("id"), productParamsFromBody(b))
	if err != nil {
		if handleProductFieldError(ctx, err) {
			return
		}
		respondMasterDataWriteError(ctx, err, "商品名称已存在")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListProductCategories(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListProductCategories(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) CreateProductCategory(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b productCategoryBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateProductCategory(ctx.Request.Context(), productCategoryParamsFromBody(b))
	if err != nil {
		if handleProductFieldError(ctx, err) {
			return
		}
		respondMasterDataWriteError(ctx, err, "商品分类编码已存在")
		return
	}
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateProductCategory(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b productCategoryBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateProductCategory(ctx.Request.Context(), ctx.Param("id"), productCategoryParamsFromBody(b))
	if err != nil {
		if handleProductFieldError(ctx, err) {
			return
		}
		respondMasterDataWriteError(ctx, err, "商品分类编码已存在")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "商品分类不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteProductCategory(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteProductCategory(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		switch err.Error() {
		case "CATEGORY_HAS_CHILDREN":
			responses.Conflict(ctx, "CATEGORY_HAS_CHILDREN", "请先删除子分类")
		case "PRODUCT_CATEGORY_IN_USE":
			responses.Conflict(ctx, "PRODUCT_CATEGORY_IN_USE", "已有商品引用该分类")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "商品分类不存在")
		return
	}
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) PeekNextProductCategorySKU(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	code, err := service.PeekNextProductCategorySKU(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		handleProductWriteError(ctx, err)
		return
	}
	responses.Success(ctx, gin.H{"next_sku_code": code})
}

func (c *Controllers) ListSuppliers(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListSuppliers(ctx.Request.Context(), parsePositiveInt(ctx.Query("limit"), 100, 500), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetSupplier(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := service.GetSupplier(ctx.Request.Context(), ctx.Param("id"))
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
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateSupplier(ctx.Request.Context(), partyParamsFromBody(b))
	if err != nil {
		if handlePartyFieldError(ctx, err, "供应商参数不合法") {
			return
		}
		respondMasterDataWriteError(ctx, err, "供应商名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateSupplier(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateSupplier(ctx.Request.Context(), ctx.Param("id"), partyParamsFromBody(b))
	if err != nil {
		if handlePartyFieldError(ctx, err, "供应商参数不合法") {
			return
		}
		respondMasterDataWriteError(ctx, err, "供应商名称已存在")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "供应商不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListSupplierProducts(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListSupplierProducts(ctx.Request.Context(), ctx.Param("id"), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) SaveSupplierProduct(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b supplierProductBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	if itemID := strings.TrimSpace(ctx.Param("productRelationID")); itemID != "" {
		b.ID = itemID
	}
	item, err := service.SaveSupplierProduct(ctx.Request.Context(), ctx.Param("id"), supplierProductParamsFromBody(b))
	if err != nil {
		if handleSupplierProductError(ctx, err) {
			return
		}
		respondMasterDataWriteError(ctx, err, "供应商商品已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopePurchaseDocs, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteSupplierProduct(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteSupplierProduct(ctx.Request.Context(), ctx.Param("id"), ctx.Param("productRelationID"))
	if err != nil {
		if handleSupplierProductError(ctx, err) {
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "供应商商品不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopePurchaseDocs, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) GetSupplierProductQuote(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	at := time.Now().UTC()
	if raw := strings.TrimSpace(ctx.Query("at")); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			responses.BadRequest(ctx, "INVALID_TIME", "时间格式不合法")
			return
		}
		at = parsed.UTC()
	}
	item, err := service.FindEffectiveSupplierProduct(ctx.Request.Context(), ctx.Param("id"), ctx.Query("product_id"), at)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "当前没有有效协议价")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) ListCustomers(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListCustomers(ctx.Request.Context(), parsePositiveInt(ctx.Query("limit"), 100, 500), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetCustomer(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := service.GetCustomer(ctx.Request.Context(), ctx.Param("id"))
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
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateCustomer(ctx.Request.Context(), partyParamsFromBody(b))
	if err != nil {
		if handlePartyFieldError(ctx, err, "客户参数不合法") {
			return
		}
		respondMasterDataWriteError(ctx, err, "客户名称已存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateCustomer(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b partyBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateCustomer(ctx.Request.Context(), ctx.Param("id"), partyParamsFromBody(b))
	if err != nil {
		if handlePartyFieldError(ctx, err, "客户参数不合法") {
			return
		}
		respondMasterDataWriteError(ctx, err, "客户名称已存在")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "客户不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, item)
}

func (c *Controllers) ListWarehouses(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListWarehouses(ctx.Request.Context(), parsePositiveInt(ctx.Query("limit"), 20, 100), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func productParamsFromBody(b productBody) masterdataService.ProductParams {
	return masterdataService.ProductParams{
		Name:                      b.Name,
		SKUCode:                   b.SKUCode,
		Barcode:                   b.Barcode,
		CategoryID:                b.CategoryID,
		CategoryName:              b.CategoryName,
		UnitName:                  b.UnitName,
		DefaultPurchasePriceCents: b.DefaultPurchasePriceCents,
		DefaultSalePriceCents:     b.DefaultSalePriceCents,
		DefaultTaxRateBps:         b.DefaultTaxRateBps,
		TaxMode:                   b.TaxMode,
		LowStockThreshold:         b.LowStockThreshold,
		Status:                    b.Status,
	}
}

func productCategoryParamsFromBody(b productCategoryBody) masterdataService.ProductCategoryParams {
	return masterdataService.ProductCategoryParams{
		ParentID:     b.ParentID,
		Code:         b.Code,
		Name:         b.Name,
		CodingPrefix: b.CodingPrefix,
		SKUPadding:   b.SKUPadding,
		SKUSeparator: b.SKUSeparator,
		Status:       b.Status,
	}
}

func partyParamsFromBody(b partyBody) masterdataService.PartyParams {
	return masterdataService.PartyParams{
		Name:            b.Name,
		ContactName:     b.ContactName,
		Phone:           b.Phone,
		Email:           b.Email,
		Address:         b.Address,
		TaxNo:           b.TaxNo,
		PaymentTermDays: b.PaymentTermDays,
		Status:          b.Status,
	}
}

func supplierProductParamsFromBody(b supplierProductBody) masterdataService.SupplierProductParams {
	return masterdataService.SupplierProductParams{
		ID:               b.ID,
		ProductID:        b.ProductID,
		ProductName:      b.ProductName,
		SupplierSKU:      b.SupplierSKU,
		Status:           b.Status,
		IsPrimary:        b.IsPrimary,
		PriceCents:       b.PriceCents,
		TaxRateBps:       b.TaxRateBps,
		MinOrderQty:      b.MinOrderQty,
		LeadDays:         b.LeadDays,
		DeliveryWeekdays: b.DeliveryWeekdays,
		CutoffTime:       b.CutoffTime,
		ValidFrom:        b.ValidFrom,
		ValidTo:          b.ValidTo,
	}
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

func handleProductFieldError(ctx *gin.Context, err error) bool {
	switch err.Error() {
	case "NAME_REQUIRED", "INVALID_AMOUNT", "INVALID_TAX_RATE", "CATEGORY_NOT_FOUND", "PARENT_CATEGORY_NOT_FOUND", "CATEGORY_ID_REQUIRED":
		handleProductWriteError(ctx, err)
		return true
	default:
		return false
	}
}

func handlePartyFieldError(ctx *gin.Context, err error, message string) bool {
	switch err.Error() {
	case "NAME_REQUIRED", "INVALID_PAYMENT_TERM":
		responses.BadRequest(ctx, err.Error(), message)
		return true
	default:
		return false
	}
}

func handleSupplierProductError(ctx *gin.Context, err error) bool {
	switch err.Error() {
	case "SUPPLIER_NOT_FOUND":
		responses.NotFound(ctx, "SUPPLIER_NOT_FOUND", "供应商不存在")
	case "PRODUCT_NOT_FOUND":
		responses.BadRequest(ctx, "PRODUCT_NOT_FOUND", "商品不存在")
	case "PRODUCT_REQUIRED":
		responses.BadRequest(ctx, "PRODUCT_REQUIRED", "缺少商品")
	case "SUPPLIER_PRODUCT_NOT_FOUND":
		responses.NotFound(ctx, "SUPPLIER_PRODUCT_NOT_FOUND", "供应商商品不存在")
	case "INVALID_AMOUNT":
		responses.BadRequest(ctx, "INVALID_AMOUNT", "协议价或起订量不能为负")
	case "INVALID_TAX_RATE":
		responses.BadRequest(ctx, "INVALID_TAX_RATE", "税率必须在 0~10000 之间")
	case "INVALID_LEAD_DAYS":
		responses.BadRequest(ctx, "INVALID_LEAD_DAYS", "交期不能为负")
	case "INVALID_VALID_RANGE":
		responses.BadRequest(ctx, "INVALID_VALID_RANGE", "有效期结束时间不能早于开始时间")
	default:
		return false
	}
	return true
}

func isUniqueConstraintText(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

package controllers

import (
	"errors"
	"strings"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	masterdataUC "cloudpsi-backend/internal/usecase/masterdata"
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

func (c *Controllers) masterDataServiceOrError() (masterdataUC.Contract, error) {
	if c.masterDataService == nil {
		return nil, errors.New("missing master data service")
	}
	return c.masterDataService, nil
}

func productParamsFromBody(b productBody) masterdataUC.ProductParams {
	return masterdataUC.ProductParams{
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

func productCategoryParamsFromBody(b productCategoryBody) masterdataUC.ProductCategoryParams {
	return masterdataUC.ProductCategoryParams{
		ParentID:     b.ParentID,
		Code:         b.Code,
		Name:         b.Name,
		CodingPrefix: b.CodingPrefix,
		SKUPadding:   b.SKUPadding,
		SKUSeparator: b.SKUSeparator,
		Status:       b.Status,
	}
}

func partyParamsFromBody(b partyBody) masterdataUC.PartyParams {
	return masterdataUC.PartyParams{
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

func isUniqueConstraintText(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

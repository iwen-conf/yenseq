package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	orgmanagementService "cloudpsi-backend/internal/usecase/orgmanagement"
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

type warehouseBody struct {
	Name   string `json:"name"`
	Remark string `json:"remark"`
	Status string `json:"status"`
}

type storeBody struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	ParentOrgNodeID string `json:"parent_org_node_id"`
	WarehouseID     string `json:"warehouse_id"`
	Contact         string `json:"contact"`
	Address         string `json:"address"`
	Timezone        string `json:"timezone"`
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

func (c *Controllers) DeleteProduct(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteProduct(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		switch err.Error() {
		case "PRODUCT_IN_USE":
			responses.Conflict(ctx, "PRODUCT_IN_USE", "商品已被单据、库存流水或供应商协议价引用，不能直接删除")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "商品不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, gin.H{"deleted": true})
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

func (c *Controllers) DeleteSupplier(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteSupplier(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		switch err.Error() {
		case "SUPPLIER_IN_USE":
			responses.Conflict(ctx, "SUPPLIER_IN_USE", "供应商已被采购单、协议价、资产或结算台账引用，不能直接删除")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "供应商不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, gin.H{"deleted": true})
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

func (c *Controllers) DeleteCustomer(ctx *gin.Context) {
	service, err := c.masterDataServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteCustomer(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		switch err.Error() {
		case "CUSTOMER_IN_USE":
			responses.Conflict(ctx, "CUSTOMER_IN_USE", "客户已被销售单或结算台账引用，不能直接删除")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "客户不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeSettlement)
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) ListWarehouses(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListWarehouses(ctx.Request.Context(), actorScopeFromGin(ctx), parsePositiveInt(ctx.Query("limit"), 20, 100), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) CreateWarehouse(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b warehouseBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateWarehouse(ctx.Request.Context(), actorScopeFromGin(ctx), warehouseParamsFromBody(b))
	if err != nil {
		handleWarehouseWriteError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateWarehouse(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b warehouseBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateWarehouse(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Param("id"), warehouseParamsFromBody(b))
	if err != nil {
		handleWarehouseWriteError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteWarehouse(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteWarehouse(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		handleWarehouseWriteError(ctx, err)
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "仓库不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) ListStores(ctx *gin.Context) {
	service, err := c.orgManagementServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListStores(ctx.Request.Context(), actorScopeFromGin(ctx), parsePositiveInt(ctx.Query("limit"), 100, 500), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStore(ctx *gin.Context) {
	service, err := c.orgManagementServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := service.GetStore(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "门店不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) CreateStore(ctx *gin.Context) {
	service, err := c.orgManagementServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b storeBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.CreateStore(ctx.Request.Context(), actorScopeFromGin(ctx), storeParamsFromBody(b))
	if err != nil {
		handleStoreWriteError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateStore(ctx *gin.Context) {
	service, err := c.orgManagementServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	var b storeBody
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := service.UpdateStore(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Param("id"), storeParamsFromBody(b))
	if err != nil {
		handleStoreWriteError(ctx, err)
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "门店不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteStore(ctx *gin.Context) {
	service, err := c.orgManagementServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	deleted, err := service.DeleteStore(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		handleStoreWriteError(ctx, err)
		return
	}
	if !deleted {
		responses.NotFound(ctx, "NOT_FOUND", "门店不存在")
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard)
	responses.Success(ctx, gin.H{"deleted": true})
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

func warehouseParamsFromBody(b warehouseBody) inventoryService.WarehouseParams {
	return inventoryService.WarehouseParams{
		Name:   b.Name,
		Remark: b.Remark,
		Status: b.Status,
	}
}

func storeParamsFromBody(b storeBody) orgmanagementService.StoreParams {
	return orgmanagementService.StoreParams{
		Code:            b.Code,
		Name:            b.Name,
		ParentOrgNodeID: b.ParentOrgNodeID,
		WarehouseID:     b.WarehouseID,
		Contact:         b.Contact,
		Address:         b.Address,
		Timezone:        b.Timezone,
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

func handleWarehouseWriteError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "WAREHOUSE_NAME_REQUIRED":
		responses.BadRequest(ctx, "WAREHOUSE_NAME_REQUIRED", "仓库名称不能为空")
	case "INVALID_WAREHOUSE_STATUS":
		responses.BadRequest(ctx, "INVALID_WAREHOUSE_STATUS", "仓库状态不合法")
	case "WAREHOUSE_NAME_EXISTS":
		responses.Conflict(ctx, "WAREHOUSE_NAME_EXISTS", "仓库名称已存在")
	case "WAREHOUSE_IN_USE":
		responses.Conflict(ctx, "WAREHOUSE_IN_USE", "仓库已被门店、单据、盘点或库存流水引用，不能直接删除")
	case "NOT_FOUND":
		responses.NotFound(ctx, "NOT_FOUND", "仓库不存在")
	case "FORBIDDEN":
		responses.Forbidden(ctx, "FORBIDDEN", "当前账号不能维护该仓库")
	default:
		if isUniqueConstraintText(err) {
			responses.Conflict(ctx, "WAREHOUSE_NAME_EXISTS", "仓库名称已存在")
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

func handleStoreWriteError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "STORE_CODE_REQUIRED":
		responses.BadRequest(ctx, "STORE_CODE_REQUIRED", "门店编码不能为空")
	case "STORE_NAME_REQUIRED":
		responses.BadRequest(ctx, "STORE_NAME_REQUIRED", "门店名称不能为空")
	case "WAREHOUSE_REQUIRED":
		responses.BadRequest(ctx, "WAREHOUSE_REQUIRED", "缺少绑定仓库")
	case "INVALID_STORE_STATUS":
		responses.BadRequest(ctx, "INVALID_STORE_STATUS", "门店状态不合法")
	case "PARENT_ORG_NOT_FOUND":
		responses.BadRequest(ctx, "PARENT_ORG_NOT_FOUND", "上级组织不存在或不能挂载门店")
	case "WAREHOUSE_NOT_FOUND":
		responses.BadRequest(ctx, "WAREHOUSE_NOT_FOUND", "绑定仓库不存在")
	case "STORE_CODE_EXISTS":
		responses.Conflict(ctx, "STORE_CODE_EXISTS", "门店编码已存在")
	case "STORE_IN_USE":
		responses.Conflict(ctx, "STORE_IN_USE", "门店已被用户、单据、资产、库存或流程引用，不能直接删除")
	case "ORG_NODE_HAS_CHILDREN":
		responses.Conflict(ctx, "ORG_NODE_HAS_CHILDREN", "门店组织节点下还有子节点，不能直接删除")
	case "FORBIDDEN":
		responses.Forbidden(ctx, "FORBIDDEN", "当前账号不能维护该门店")
	default:
		if isUniqueConstraintText(err) {
			responses.Conflict(ctx, "STORE_CODE_EXISTS", "门店编码已存在")
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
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

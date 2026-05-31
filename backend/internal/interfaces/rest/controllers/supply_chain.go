package controllers

import (
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	ahpUC "cloudpsi-backend/internal/usecase/adhocpurchase"
	orUC "cloudpsi-backend/internal/usecase/orderrequest"
	shipUC "cloudpsi-backend/internal/usecase/shipment"
	sdUC "cloudpsi-backend/internal/usecase/stockdamage"
	stUC "cloudpsi-backend/internal/usecase/storetransfer"
	"github.com/gin-gonic/gin"
)

func actorScopeFromGin(ctx *gin.Context) *authdomain.ActorScope {
	if value, ok := ctx.Get(authdomain.CtxKeyActorScope); ok {
		if scope, ok := value.(*authdomain.ActorScope); ok {
			return scope
		}
	}
	return nil
}

func handleSupplyChainCreateError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "STORE_REQUIRED", "STORE_NOT_FOUND", "LINES_REQUIRED", "PRODUCT_REQUIRED", "PRODUCT_NOT_FOUND", "INVALID_QTY", "INVALID_UNIT_PRICE", "REASON_REQUIRED", "INVALID_STORE_TRANSFER", "INVALID_KIND":
		responses.BadRequest(ctx, err.Error(), "参数不合法")
	case "FORBIDDEN":
		responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

func (c *Controllers) CreateOrderRequest(ctx *gin.Context) {
	type line struct {
		ProductID      string  `json:"product_id"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID string `json:"store_id"`
		Remark  string `json:"remark"`
		Items   []line `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]orUC.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, orUC.ItemParam{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.orderRequestSvc.Create(ctx, actorScopeFromGin(ctx), orUC.CreateParams{
		StoreID:   b.StoreID,
		Remark:    b.Remark,
		CreatedBy: ctx.GetString("user_id"),
		Items:     items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopePurchaseDocs)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListOrderRequests(ctx *gin.Context) {
	items, err := c.orderRequestSvc.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetOrderRequest(ctx *gin.Context) {
	doc, err := c.orderRequestSvc.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) ResubmitOrderRequest(ctx *gin.Context) {
	doc, err := c.orderRequestSvc.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopePurchaseDocs)
	responses.Success(ctx, doc)
}

func (c *Controllers) CreateStoreTransfer(ctx *gin.Context) {
	type line struct {
		ProductID      string  `json:"product_id"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		FromStoreID string `json:"from_store_id"`
		ToStoreID   string `json:"to_store_id"`
		Remark      string `json:"remark"`
		Items       []line `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]stUC.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, stUC.ItemParam{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.storeTransferSvc.Create(ctx, actorScopeFromGin(ctx), stUC.CreateParams{
		FromStoreID: b.FromStoreID,
		ToStoreID:   b.ToStoreID,
		Remark:      b.Remark,
		CreatedBy:   ctx.GetString("user_id"),
		Items:       items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStoreTransfers(ctx *gin.Context) {
	items, err := c.storeTransferSvc.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStoreTransfer(ctx *gin.Context) {
	doc, err := c.storeTransferSvc.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	if c.repos.FreightRecords != nil {
		if summary, err := c.repos.FreightRecords.Summarize(ctx, actorScopeFromGin(ctx), "StoreTransfer", doc.ID); err == nil {
			doc.FreightSummary = summary
		}
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) ResubmitStoreTransfer(ctx *gin.Context) {
	doc, err := c.storeTransferSvc.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.Success(ctx, doc)
}

func (c *Controllers) CreateStockDamage(ctx *gin.Context) {
	type line struct {
		ProductID      string  `json:"product_id"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID string `json:"store_id"`
		Reason  string `json:"reason"`
		Remark  string `json:"remark"`
		Items   []line `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]sdUC.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, sdUC.ItemParam{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.stockDamageSvc.Create(ctx, actorScopeFromGin(ctx), sdUC.CreateParams{
		StoreID:   b.StoreID,
		Reason:    b.Reason,
		Remark:    b.Remark,
		CreatedBy: ctx.GetString("user_id"),
		Items:     items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStockDamages(ctx *gin.Context) {
	items, err := c.stockDamageSvc.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStockDamage(ctx *gin.Context) {
	doc, err := c.stockDamageSvc.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) ResubmitStockDamage(ctx *gin.Context) {
	doc, err := c.stockDamageSvc.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.Success(ctx, doc)
}

func (c *Controllers) CreateAdHocPurchase(ctx *gin.Context) {
	type line struct {
		ProductID      string  `json:"product_id"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID string `json:"store_id"`
		Kind    string `json:"kind"`
		Reason  string `json:"reason"`
		Remark  string `json:"remark"`
		Items   []line `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]ahpUC.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, ahpUC.ItemParam{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.adHocPurchaseSvc.Create(ctx, actorScopeFromGin(ctx), ahpUC.CreateParams{
		StoreID:   b.StoreID,
		Kind:      b.Kind,
		Reason:    b.Reason,
		Remark:    b.Remark,
		CreatedBy: ctx.GetString("user_id"),
		Items:     items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListAdHocPurchases(ctx *gin.Context) {
	items, err := c.adHocPurchaseSvc.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAdHocPurchase(ctx *gin.Context) {
	doc, err := c.adHocPurchaseSvc.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) ResubmitAdHocPurchase(ctx *gin.Context) {
	doc, err := c.adHocPurchaseSvc.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.Success(ctx, doc)
}

func (c *Controllers) ListShipments(ctx *gin.Context) {
	items, err := c.shipmentSvc.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetShipment(ctx *gin.Context) {
	item, err := c.shipmentSvc.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) AllocateShipment(ctx *gin.Context) {
	type body struct {
		Carrier    string `json:"carrier"`
		TrackingNo string `json:"tracking_no"`
		Remark     string `json:"remark"`
	}
	var b body
	_ = ctx.ShouldBindJSON(&b)
	item, err := c.shipmentSvc.Allocate(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"), shipUC.UpdateParams{
		Carrier:    b.Carrier,
		TrackingNo: b.TrackingNo,
		Remark:     b.Remark,
	})
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, item)
}

func (c *Controllers) ShipShipment(ctx *gin.Context) {
	type body struct {
		Carrier    string `json:"carrier"`
		TrackingNo string `json:"tracking_no"`
		Remark     string `json:"remark"`
	}
	var b body
	_ = ctx.ShouldBindJSON(&b)
	item, err := c.shipmentSvc.Ship(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"), shipUC.UpdateParams{
		Carrier:    b.Carrier,
		TrackingNo: b.TrackingNo,
		Remark:     b.Remark,
	})
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, item)
}

func (c *Controllers) ReceiveShipment(ctx *gin.Context) {
	item, err := c.shipmentSvc.Receive(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, item)
}

func (c *Controllers) ListWorkflowDefinitions(ctx *gin.Context) {
	if c.repos.WorkflowDefs == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := c.repos.WorkflowDefs.List(ctx, strings.TrimSpace(ctx.Query("code")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) ListMyWorkflowTasks(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := c.workflowEngine.GetMyTasks(ctx, ctx.GetString("user_id"), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) ApproveWorkflowTask(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	type body struct {
		Comment string `json:"comment"`
	}
	var b body
	_ = ctx.ShouldBindJSON(&b)
	if err := c.workflowEngine.Act(ctx, ctx.Param("id"), ctx.GetString("user_id"), "approve", b.Comment); err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, gin.H{"ok": true})
}

func (c *Controllers) RejectWorkflowTask(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	type body struct {
		Comment string `json:"comment"`
	}
	var b body
	_ = ctx.ShouldBindJSON(&b)
	if err := c.workflowEngine.Act(ctx, ctx.Param("id"), ctx.GetString("user_id"), "reject", b.Comment); err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, gin.H{"ok": true})
}

package controllers

import (
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	ahpService "cloudpsi-backend/internal/usecase/adhocpurchase"
	orService "cloudpsi-backend/internal/usecase/orderrequest"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	sdService "cloudpsi-backend/internal/usecase/stockdamage"
	stService "cloudpsi-backend/internal/usecase/storetransfer"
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
	case "FORBIDDEN", "ROLE_REQUIRED":
		responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

func (c *Controllers) CreateOrderRequest(ctx *gin.Context) {
	type line struct {
		ProductID      string  `json:"product_id"`
		ProductCode    string  `json:"product_code"`
		ProductName    string  `json:"product_name"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID             string   `json:"store_id"`
		Remark              string   `json:"remark"`
		EvidenceAttachments []string `json:"evidence_attachments"`
		Items               []line   `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]orService.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, orService.ItemParam{
			ProductID:      item.ProductID,
			ProductCode:    item.ProductCode,
			ProductName:    item.ProductName,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.orderRequestService.Create(ctx, actorScopeFromGin(ctx), orService.CreateParams{
		StoreID:             b.StoreID,
		Remark:              b.Remark,
		CreatedBy:           currentUserID(ctx),
		EvidenceAttachments: b.EvidenceAttachments,
		Items:               items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopePurchaseDocs)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListOrderRequests(ctx *gin.Context) {
	items, err := c.orderRequestService.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetOrderRequest(ctx *gin.Context) {
	doc, err := c.orderRequestService.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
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
	doc, err := c.orderRequestService.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx))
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
		ProductCode    string  `json:"product_code"`
		ProductName    string  `json:"product_name"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		FromStoreID         string   `json:"from_store_id"`
		ToStoreID           string   `json:"to_store_id"`
		Remark              string   `json:"remark"`
		EvidenceAttachments []string `json:"evidence_attachments"`
		Items               []line   `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]stService.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, stService.ItemParam{
			ProductID:      item.ProductID,
			ProductCode:    item.ProductCode,
			ProductName:    item.ProductName,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.storeTransferService.Create(ctx, actorScopeFromGin(ctx), stService.CreateParams{
		FromStoreID:         b.FromStoreID,
		ToStoreID:           b.ToStoreID,
		Remark:              b.Remark,
		CreatedBy:           currentUserID(ctx),
		EvidenceAttachments: b.EvidenceAttachments,
		Items:               items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStoreTransfers(ctx *gin.Context) {
	items, err := c.storeTransferService.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStoreTransfer(ctx *gin.Context) {
	doc, err := c.storeTransferService.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	if c.freightService != nil {
		if summary, err := c.freightService.GetFreightSummary(ctx, actorScopeFromGin(ctx), "StoreTransfer", doc.ID); err == nil {
			doc.FreightSummary = summary
		}
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) ResubmitStoreTransfer(ctx *gin.Context) {
	doc, err := c.storeTransferService.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx))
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
		ProductCode    string  `json:"product_code"`
		ProductName    string  `json:"product_name"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID             string   `json:"store_id"`
		Reason              string   `json:"reason"`
		Remark              string   `json:"remark"`
		EvidenceAttachments []string `json:"evidence_attachments"`
		Items               []line   `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]sdService.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, sdService.ItemParam{
			ProductID:      item.ProductID,
			ProductCode:    item.ProductCode,
			ProductName:    item.ProductName,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.stockDamageService.Create(ctx, actorScopeFromGin(ctx), sdService.CreateParams{
		StoreID:             b.StoreID,
		Reason:              b.Reason,
		Remark:              b.Remark,
		CreatedBy:           currentUserID(ctx),
		EvidenceAttachments: b.EvidenceAttachments,
		Items:               items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStockDamages(ctx *gin.Context) {
	items, err := c.stockDamageService.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStockDamage(ctx *gin.Context) {
	doc, err := c.stockDamageService.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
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
	doc, err := c.stockDamageService.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx))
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
		ProductCode    string  `json:"product_code"`
		ProductName    string  `json:"product_name"`
		Quantity       float64 `json:"quantity"`
		UnitPriceCents *int64  `json:"unit_price_cents"`
		Remark         string  `json:"remark"`
	}
	type body struct {
		StoreID             string   `json:"store_id"`
		Kind                string   `json:"kind"`
		Reason              string   `json:"reason"`
		Remark              string   `json:"remark"`
		EvidenceAttachments []string `json:"evidence_attachments"`
		Items               []line   `json:"items"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	items := make([]ahpService.ItemParam, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, ahpService.ItemParam{
			ProductID:      item.ProductID,
			ProductCode:    item.ProductCode,
			ProductName:    item.ProductName,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         item.Remark,
		})
	}
	doc, err := c.adHocPurchaseService.Create(ctx, actorScopeFromGin(ctx), ahpService.CreateParams{
		StoreID:             b.StoreID,
		Kind:                b.Kind,
		Reason:              b.Reason,
		Remark:              b.Remark,
		CreatedBy:           currentUserID(ctx),
		EvidenceAttachments: b.EvidenceAttachments,
		Items:               items,
	})
	if err != nil {
		handleSupplyChainCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListAdHocPurchases(ctx *gin.Context) {
	items, err := c.adHocPurchaseService.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAdHocPurchase(ctx *gin.Context) {
	doc, err := c.adHocPurchaseService.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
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
	doc, err := c.adHocPurchaseService.Resubmit(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)
	responses.Success(ctx, doc)
}

func (c *Controllers) ListShipments(ctx *gin.Context) {
	items, err := c.shipmentService.List(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetShipment(ctx *gin.Context) {
	item, err := c.shipmentService.Get(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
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
	item, err := c.shipmentService.Allocate(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx), shipService.UpdateParams{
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
	item, err := c.shipmentService.Ship(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx), shipService.UpdateParams{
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
	type body struct {
		ReceiptAttachments   []string `json:"receipt_attachments"`
		ReceivedPackageCount int64    `json:"received_package_count"`
		ReceiptVariance      string   `json:"receipt_variance"`
	}
	var b body
	_ = ctx.ShouldBindJSON(&b)
	item, err := c.shipmentService.Receive(ctx, actorScopeFromGin(ctx), ctx.Param("id"), currentUserID(ctx), shipService.ReceiveParams{
		ReceiptAttachments:   b.ReceiptAttachments,
		ReceivedPackageCount: b.ReceivedPackageCount,
		ReceiptVariance:      b.ReceiptVariance,
	})
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, item)
}

func (c *Controllers) ListWorkflowDefinitions(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := c.workflowEngine.ListDefinitions(ctx, strings.TrimSpace(ctx.Query("code")))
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
	items, err := c.workflowEngine.GetMyTasks(ctx, currentUserID(ctx), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	result := make([]responses.WorkflowTaskResponse, 0, len(items))
	for _, item := range items {
		result = append(result, buildWorkflowTaskResponse(item))
	}
	responses.Success(ctx, responses.WorkflowTaskListResponse{Items: result})
}

func (c *Controllers) GetMyWorkflowTask(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := c.workflowEngine.GetMyTask(ctx, ctx.Param("id"), currentUserID(ctx), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "待办任务不存在")
		return
	}
	responses.Success(ctx, buildWorkflowTaskResponse(*item))
}

func (c *Controllers) GetWorkflowInstance(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	item, err := c.workflowEngine.GetInstanceByBiz(ctx, ctx.Param("bizType"), ctx.Param("bizID"), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "流程实例不存在")
		return
	}
	responses.Success(ctx, buildWorkflowInstanceResponse(item))
}

func (c *Controllers) ListWorkflowInstanceTasks(ctx *gin.Context) {
	if c.workflowEngine == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := c.workflowEngine.ListInstanceTasks(ctx, ctx.Param("bizType"), ctx.Param("bizID"), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	result := make([]responses.WorkflowTaskHistoryItemResponse, 0, len(items))
	for _, item := range items {
		result = append(result, responses.WorkflowTaskHistoryItemResponse{
			ID:              item.ID,
			InstanceID:      item.InstanceID,
			Node:            item.Node,
			NodeName:        item.NodeName,
			AssigneeType:    item.AssigneeType,
			AssigneeRef:     item.AssigneeRef,
			CandidateUserID: item.CandidateUserID,
			Status:          item.Status,
			Action:          item.Action,
			Comment:         item.Comment,
			ActedBy:         item.ActedBy,
			ActedAt:         item.ActedAt,
			CreatedAt:       item.CreatedAt,
		})
	}
	responses.Success(ctx, responses.WorkflowTaskHistoryListResponse{Items: result})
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
	if err := c.workflowEngine.Act(ctx, ctx.Param("id"), currentUserID(ctx), "approve", b.Comment); err != nil {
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
	if err := c.workflowEngine.Act(ctx, ctx.Param("id"), currentUserID(ctx), "reject", b.Comment); err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory, scopePurchaseDocs)
	responses.Success(ctx, gin.H{"ok": true})
}

func buildWorkflowInstanceResponse(item *workflowdomain.InstanceView) responses.WorkflowInstanceResponse {
	nodes := make([]responses.WorkflowNodeSummaryResponse, 0, len(item.Definition.Nodes))
	for _, node := range item.Definition.Nodes {
		routes := make([]responses.WorkflowRouteDecisionResponse, 0, len(node.Routes))
		for _, route := range node.Routes {
			routes = append(routes, responses.WorkflowRouteDecisionResponse{
				When: route.When,
				To:   route.To,
			})
		}
		nodes = append(nodes, responses.WorkflowNodeSummaryResponse{
			ID:     node.ID,
			Name:   node.Name,
			Next:   node.Next,
			Routes: routes,
		})
	}
	return responses.WorkflowInstanceResponse{
		ID:                item.ID,
		DefinitionID:      item.DefinitionID,
		DefinitionCode:    item.DefinitionCode,
		DefinitionVersion: item.DefinitionVersion,
		Definition: responses.WorkflowDefinitionSummaryResponse{
			Code:      item.Definition.Code,
			Version:   item.Definition.Version,
			StartNode: item.Definition.StartNode,
			Nodes:     nodes,
		},
		BizType:      item.Biz.Type,
		BizID:        item.Biz.ID,
		BizOrgNodeID: item.Biz.OrgNodeID,
		CurrentNode: responses.WorkflowCurrentNodeResponse{
			ID:   item.CurrentNode,
			Name: item.CurrentNodeName,
		},
		Status:     item.Status,
		Context:    item.ContextValues,
		StartedBy:  item.StartedBy,
		StartedAt:  item.StartedAt,
		FinishedAt: item.FinishedAt,
	}
}

func buildWorkflowTaskResponse(item workflowdomain.TaskView) responses.WorkflowTaskResponse {
	return responses.WorkflowTaskResponse{
		ID:              item.ID,
		InstanceID:      item.InstanceID,
		Node:            item.Node,
		Status:          item.Status,
		AssigneeType:    item.AssigneeType,
		AssigneeRef:     item.AssigneeRef,
		CandidateUserID: item.CandidateUserID,
	}
}

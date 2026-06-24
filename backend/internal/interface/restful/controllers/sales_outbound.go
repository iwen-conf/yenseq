package controllers

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"time"
)

func (c *Controllers) CreateSalesOutbound(ctx *gin.Context) {
	type line struct {
		ProductName    string `json:"product_name"`
		Qty            int64  `json:"qty"`
		UnitPriceCents int64  `json:"unit_price_cents"`
	}
	type body struct {
		CustomerName string     `json:"customer_name"`
		Remark       string     `json:"remark"`
		OccurredAt   *time.Time `json:"occurred_at"`
		Lines        []line     `json:"lines"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	lines := make([]soService.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, soService.LineParam{
			ProductName:    ln.ProductName,
			Qty:            ln.Qty,
			UnitPriceCents: ln.UnitPriceCents,
		})
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.CreateDraft(requestCtx, soService.CreateDraftParams{
		CreatedBy:    currentUserID(ctx),
		CustomerName: b.CustomerName,
		Remark:       b.Remark,
		OccurredAt:   b.OccurredAt,
		Lines:        lines,
	})
	if err != nil {
		switch err.Error() {
		case "CUSTOMER_REQUIRED", "LINES_REQUIRED", "PRODUCT_REQUIRED", "INVALID_QTY", "INVALID_UNIT_PRICE":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeSalesDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListSalesOutbounds(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	items, err := c.salesOutboundService.List(requestCtx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetSalesOutbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	if c.freightService != nil {
		if summary, err := c.freightService.GetFreightSummary(ctx, actorScopeFromGin(ctx), "SalesOutbound", doc.ID); err == nil {
			doc.FreightSummary = summary
		}
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) SubmitSalesOutbound(ctx *gin.Context) {
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.Submit(requestCtx, ctx.Param("id"), currentUserID(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("sales", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApproveSalesOutbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.Approve(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("sales", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelSalesOutbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesOutboundService.Cancel(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("sales", "cancel")...)
	responses.Success(ctx, doc)
}

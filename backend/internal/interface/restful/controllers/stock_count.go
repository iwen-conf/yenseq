package controllers

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	"github.com/gin-gonic/gin"
	"time"
)

func (c *Controllers) CreateStockCount(ctx *gin.Context) {
	type line struct {
		ProductID   string `json:"product_id"`
		ProductCode string `json:"product_code"`
		ProductName string `json:"product_name"`
		CountQty    int64  `json:"count_qty"`
	}
	type body struct {
		Remark              string     `json:"remark"`
		OccurredAt          *time.Time `json:"occurred_at"`
		EvidenceAttachments []string   `json:"evidence_attachments"`
		Lines               []line     `json:"lines"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	lines := make([]scService.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, scService.LineParam{ProductID: ln.ProductID, ProductCode: ln.ProductCode, ProductName: ln.ProductName, CountQty: ln.CountQty})
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role"))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.scService.CreateDraft(requestCtx, scService.CreateDraftParams{
		CreatedBy:           ctx.GetString("user_id"),
		Remark:              b.Remark,
		OccurredAt:          b.OccurredAt,
		EvidenceAttachments: b.EvidenceAttachments,
		Lines:               lines,
	})
	if err != nil {
		switch err.Error() {
		case "LINES_REQUIRED", "PRODUCT_REQUIRED", "PRODUCT_NOT_FOUND", "INVALID_QTY":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeCountDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStockCounts(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	items, err := c.scService.List(requestCtx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStockCount(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.scService.Get(requestCtx, ctx.Param("id"))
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

func (c *Controllers) SubmitStockCount(ctx *gin.Context) {
	requestCtx := shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role"))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.scService.Submit(requestCtx, ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("count", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApproveStockCount(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.scService.Approve(requestCtx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("count", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelStockCount(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.scService.Cancel(requestCtx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("count", "cancel")...)
	responses.Success(ctx, doc)
}

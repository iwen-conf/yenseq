package controllers

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	"github.com/gin-gonic/gin"
	"time"
)

func (c *Controllers) CreateStockAdjust(ctx *gin.Context) {
	type line struct {
		ProductID   string `json:"product_id"`
		ProductCode string `json:"product_code"`
		ProductName string `json:"product_name"`
		QtyDelta    int64  `json:"qty_delta"`
	}
	type body struct {
		Reason              string     `json:"reason"`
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
	lines := make([]saService.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, saService.LineParam{ProductID: ln.ProductID, ProductCode: ln.ProductCode, ProductName: ln.ProductName, QtyDelta: ln.QtyDelta})
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.CreateDraft(requestCtx, saService.CreateDraftParams{
		CreatedBy:           currentUserID(ctx),
		Reason:              b.Reason,
		Remark:              b.Remark,
		OccurredAt:          b.OccurredAt,
		EvidenceAttachments: b.EvidenceAttachments,
		Lines:               lines,
	})
	if err != nil {
		switch err.Error() {
		case "LINES_REQUIRED", "PRODUCT_REQUIRED", "PRODUCT_NOT_FOUND", "INVALID_QTY", "REASON_REQUIRED":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeAdjustDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListStockAdjusts(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	items, err := c.stockAdjustService.List(requestCtx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStockAdjust(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.Get(requestCtx, ctx.Param("id"))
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

func (c *Controllers) SubmitStockAdjust(ctx *gin.Context) {
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.Submit(requestCtx, ctx.Param("id"), currentUserID(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApproveStockAdjust(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.Approve(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelStockAdjust(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.stockAdjustService.Cancel(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "cancel")...)
	responses.Success(ctx, doc)
}

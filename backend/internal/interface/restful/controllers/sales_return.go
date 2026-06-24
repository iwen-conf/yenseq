package controllers

import (
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) CreateSalesReturn(ctx *gin.Context) {
	type line struct {
		SourceLineID string `json:"source_line_id"`
		Qty          int64  `json:"qty"`
	}
	type body struct {
		SourceDocID string     `json:"source_doc_id"`
		Remark      string     `json:"remark"`
		OccurredAt  *time.Time `json:"occurred_at"`
		Lines       []line     `json:"lines"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	lines := make([]srService.LineParam, 0, len(b.Lines))
	for _, item := range b.Lines {
		lines = append(lines, srService.LineParam{SourceLineID: item.SourceLineID, Qty: item.Qty})
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.CreateDraft(requestCtx, srService.CreateDraftParams{
		CreatedBy:   currentUserID(ctx),
		SourceDocID: b.SourceDocID,
		Remark:      b.Remark,
		OccurredAt:  b.OccurredAt,
		Lines:       lines,
	})
	if err != nil {
		if err.Error() == "FORBIDDEN" || err.Error() == "ROLE_REQUIRED" {
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
			return
		}
		handleReturnCreateError(ctx, err)
		return
	}
	c.publishLiveSync(scopeSalesReturnDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListSalesReturns(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	items, err := c.salesReturnService.List(requestCtx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetSalesReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.Get(requestCtx, ctx.Param("id"))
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

func (c *Controllers) SubmitSalesReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.Submit(requestCtx, ctx.Param("id"), currentUserID(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("sales", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApproveSalesReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.Approve(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("sales", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelSalesReturn(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.salesReturnService.Cancel(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("sales", "cancel")...)
	responses.Success(ctx, doc)
}

package controllers

import (
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) CreatePurchaseReturn(ctx *gin.Context) {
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
	lines := make([]prService.LineParam, 0, len(b.Lines))
	for _, item := range b.Lines {
		lines = append(lines, prService.LineParam{SourceLineID: item.SourceLineID, Qty: item.Qty})
	}
	doc, err := c.prService.CreateDraft(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), prService.CreateDraftParams{
		CreatedBy:   ctx.GetString("user_id"),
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
	c.publishLiveSync(scopePurchaseReturnDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListPurchaseReturns(ctx *gin.Context) {
	items, err := c.prService.List(ctx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetPurchaseReturn(ctx *gin.Context) {
	doc, err := c.prService.Get(ctx, ctx.Param("id"))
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

func (c *Controllers) SubmitPurchaseReturn(ctx *gin.Context) {
	doc, err := c.prService.Submit(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("purchase", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApprovePurchaseReturn(ctx *gin.Context) {
	doc, err := c.prService.Approve(ctx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("purchase", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelPurchaseReturn(ctx *gin.Context) {
	doc, err := c.prService.Cancel(ctx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildReturnSyncScopes("purchase", "cancel")...)
	responses.Success(ctx, doc)
}

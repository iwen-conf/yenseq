package controllers

import (
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	"github.com/gin-gonic/gin"
	"time"
)

func (c *Controllers) CreateStockAdjust(ctx *gin.Context) {
	type line struct {
		ProductName string `json:"product_name"`
		QtyDelta    int64  `json:"qty_delta"`
	}
	type body struct {
		Reason     string     `json:"reason"`
		Remark     string     `json:"remark"`
		OccurredAt *time.Time `json:"occurred_at"`
		Lines      []line     `json:"lines"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	lines := make([]saUC.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, saUC.LineParam{ProductName: ln.ProductName, QtyDelta: ln.QtyDelta})
	}
	doc, err := c.saService.CreateDraft(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), saUC.CreateDraftParams{
		CreatedBy:  ctx.GetString("user_id"),
		Reason:     b.Reason,
		Remark:     b.Remark,
		OccurredAt: b.OccurredAt,
		Lines:      lines,
	})
	if err != nil {
		switch err.Error() {
		case "LINES_REQUIRED", "PRODUCT_REQUIRED", "INVALID_QTY", "REASON_REQUIRED":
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
	items, err := c.saService.List(ctx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetStockAdjust(ctx *gin.Context) {
	doc, err := c.saService.Get(ctx, ctx.Param("id"))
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
	doc, err := c.saService.Submit(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApproveStockAdjust(ctx *gin.Context) {
	doc, err := c.saService.Approve(ctx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelStockAdjust(ctx *gin.Context) {
	doc, err := c.saService.Cancel(ctx, ctx.Param("id"), ctx.GetString("user_id"), ctx.GetString("user_role"))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("adjust", "cancel")...)
	responses.Success(ctx, doc)
}

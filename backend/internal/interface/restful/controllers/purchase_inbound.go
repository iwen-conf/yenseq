package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) CreatePurchaseInbound(ctx *gin.Context) {
	idempotencyKey := strings.TrimSpace(ctx.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" {
		responses.BadRequest(ctx, "IDEMPOTENCY_KEY_REQUIRED", "缺少幂等键")
		return
	}
	type line struct {
		ProductID      string `json:"product_id"`
		ProductCode    string `json:"product_code"`
		ProductName    string `json:"product_name"`
		Qty            int64  `json:"qty"`
		UnitPriceCents int64  `json:"unit_price_cents"`
	}
	type body struct {
		SupplierName        string     `json:"supplier_name"`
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
	lines := make([]piService.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, piService.LineParam{
			ProductID:      ln.ProductID,
			ProductCode:    ln.ProductCode,
			ProductName:    ln.ProductName,
			Qty:            ln.Qty,
			UnitPriceCents: ln.UnitPriceCents,
		})
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	doc, err := c.purchaseInboundService.CreateDraft(requestCtx, piService.CreateDraftParams{
		CreatedBy:           currentUserID(ctx),
		IdempotencyKey:      idempotencyKey,
		SupplierName:        b.SupplierName,
		Remark:              b.Remark,
		OccurredAt:          b.OccurredAt,
		EvidenceAttachments: b.EvidenceAttachments,
		Lines:               lines,
	})
	if err != nil {
		switch err.Error() {
		case "SUPPLIER_REQUIRED", "LINES_REQUIRED", "PRODUCT_REQUIRED", "PRODUCT_NOT_FOUND", "INVALID_QTY", "INVALID_UNIT_PRICE", "IDEMPOTENCY_KEY_INVALID":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		case "IDEMPOTENCY_KEY_REUSED":
			responses.Conflict(ctx, err.Error(), "幂等键已用于其他请求")
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopePurchaseDocs, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, doc)
}

func (c *Controllers) ListPurchaseInbounds(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	items, err := c.purchaseInboundService.List(requestCtx, ctx.Query("status"), 100)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetPurchaseInbound(ctx *gin.Context) {
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	doc, err := c.purchaseInboundService.Get(requestCtx, ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	if c.freightService != nil {
		if summary, err := c.freightService.GetFreightSummary(ctx, actorScopeFromGin(ctx), "PurchaseInbound", doc.ID); err == nil {
			doc.FreightSummary = summary
		}
	}
	responses.Success(ctx, doc)
}

func (c *Controllers) SubmitPurchaseInbound(ctx *gin.Context) {
	idempotencyKey := strings.TrimSpace(ctx.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" {
		responses.BadRequest(ctx, "IDEMPOTENCY_KEY_REQUIRED", "缺少幂等键")
		return
	}
	requestCtx := shared.WithActorRole(ctx.Request.Context(), currentUserRole(ctx))
	requestCtx = shared.WithActorScope(requestCtx, actorScopeFromGin(ctx))
	requestCtx = shared.WithIdempotencyKey(requestCtx, idempotencyKey)
	doc, err := c.purchaseInboundService.Submit(requestCtx, ctx.Param("id"), currentUserID(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("purchase", "submit")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) ApprovePurchaseInbound(ctx *gin.Context) {
	idempotencyKey := strings.TrimSpace(ctx.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" {
		responses.BadRequest(ctx, "IDEMPOTENCY_KEY_REQUIRED", "缺少幂等键")
		return
	}
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	requestCtx = shared.WithIdempotencyKey(requestCtx, idempotencyKey)
	doc, err := c.purchaseInboundService.Approve(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("purchase", "approve")...)
	responses.Success(ctx, doc)
}

func (c *Controllers) CancelPurchaseInbound(ctx *gin.Context) {
	idempotencyKey := strings.TrimSpace(ctx.GetHeader("Idempotency-Key"))
	if idempotencyKey == "" {
		responses.BadRequest(ctx, "IDEMPOTENCY_KEY_REQUIRED", "缺少幂等键")
		return
	}
	requestCtx := shared.WithActorScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	requestCtx = shared.WithIdempotencyKey(requestCtx, idempotencyKey)
	doc, err := c.purchaseInboundService.Cancel(requestCtx, ctx.Param("id"), currentUserID(ctx), currentUserRole(ctx))
	if err != nil {
		handleDocumentActionError(ctx, err)
		return
	}
	c.publishLiveSync(buildDocumentSyncScopes("purchase", "cancel")...)
	responses.Success(ctx, doc)
}

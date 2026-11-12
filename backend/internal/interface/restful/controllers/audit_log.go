package controllers

import (
	"strconv"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	auditService "cloudpsi-backend/internal/usecase/auditlog"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) ListAuditLogs(ctx *gin.Context) {
	limit := 100
	if v := ctx.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := c.auditService.List(ctx, auditService.ListParams{
		DocType: ctx.Query("doc_type"),
		DocID:   ctx.Query("doc_id"),
		ActorID: ctx.Query("actor_id"),
		Limit:   limit,
		Actor:   actorScopeFromGin(ctx),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func handleDocumentActionError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "FORBIDDEN", "ROLE_REQUIRED":
		responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
	case "NOT_FOUND":
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
	case "INVALID_STATUS":
		responses.Conflict(ctx, "INVALID_STATUS", "当前单据状态不允许执行该操作")
	case "INSUFFICIENT_STOCK":
		responses.Conflict(ctx, "INSUFFICIENT_STOCK", "库存不足，无法完成出库或扣减")
	case "IDEMPOTENCY_KEY_REUSED":
		responses.Conflict(ctx, "IDEMPOTENCY_KEY_REUSED", "幂等键已用于其他请求")
	case "IDEMPOTENCY_KEY_REQUIRED", "IDEMPOTENCY_KEY_INVALID":
		responses.BadRequest(ctx, err.Error(), "幂等键无效")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

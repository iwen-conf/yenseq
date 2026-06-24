package controllers

import (
	"context"
	"strconv"
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	setService "cloudpsi-backend/internal/usecase/settlement"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) ListReceivables(ctx *gin.Context) {
	items, err := c.settlementService.ListLedgers(ctx, setService.ListLedgersParams{
		Actor:            actorScopeFromGin(ctx),
		Direction:        shared.SettlementDirectionReceivable,
		Status:           strings.TrimSpace(ctx.Query("status")),
		CounterpartyName: strings.TrimSpace(ctx.Query("counterparty_name")),
		Limit:            parsePositiveInt(ctx.Query("limit"), 100, 500),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) ListPayables(ctx *gin.Context) {
	items, err := c.settlementService.ListLedgers(ctx, setService.ListLedgersParams{
		Actor:            actorScopeFromGin(ctx),
		Direction:        shared.SettlementDirectionPayable,
		Status:           strings.TrimSpace(ctx.Query("status")),
		CounterpartyName: strings.TrimSpace(ctx.Query("counterparty_name")),
		Limit:            parsePositiveInt(ctx.Query("limit"), 100, 500),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetSettlementLedger(ctx *gin.Context) {
	item, err := c.settlementService.GetLedger(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "台账不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) ListSettlementTransactions(ctx *gin.Context) {
	items, err := c.settlementService.ListTransactions(ctx, setService.ListTransactionsParams{
		Actor:    actorScopeFromGin(ctx),
		LedgerID: strings.TrimSpace(ctx.Query("ledger_id")),
		Limit:    parsePositiveInt(ctx.Query("limit"), 100, 500),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) RegisterReceipt(ctx *gin.Context) {
	c.registerSettlementTx(ctx, c.settlementService.RegisterReceipt, currentUserID(ctx), ctx.Param("id"))
}

func (c *Controllers) RegisterPayment(ctx *gin.Context) {
	c.registerSettlementTx(ctx, c.settlementService.RegisterPayment, currentUserID(ctx), ctx.Param("id"))
}

func (c *Controllers) ListCustomerReconciliation(ctx *gin.Context) {
	items, err := c.settlementService.ListCounterpartySummary(ctx, setService.ListSummaryParams{
		Actor:            actorScopeFromGin(ctx),
		CounterpartyType: shared.SettlementCounterpartyCustomer,
		Keyword:          strings.TrimSpace(ctx.Query("keyword")),
		Limit:            parsePositiveInt(ctx.Query("limit"), 100, 500),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) ListSupplierReconciliation(ctx *gin.Context) {
	items, err := c.settlementService.ListCounterpartySummary(ctx, setService.ListSummaryParams{
		Actor:            actorScopeFromGin(ctx),
		CounterpartyType: shared.SettlementCounterpartySupplier,
		Keyword:          strings.TrimSpace(ctx.Query("keyword")),
		Limit:            parsePositiveInt(ctx.Query("limit"), 100, 500),
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) registerSettlementTx(ctx *gin.Context, fn func(context.Context, setService.RegisterTxParams) (*setService.RegisterTxResult, error), userID, ledgerID string) {
	type body struct {
		AmountCents int64      `json:"amount_cents"`
		OccurredAt  *time.Time `json:"occurred_at"`
		Remark      string     `json:"remark"`
		Attachments []string   `json:"attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	result, err := fn(ctx, setService.RegisterTxParams{
		Actor:          actorScopeFromGin(ctx),
		LedgerID:       ledgerID,
		AmountCents:    b.AmountCents,
		OccurredAt:     b.OccurredAt,
		Remark:         b.Remark,
		Attachments:    b.Attachments,
		CreatedBy:      userID,
		ActorRole:      currentUserRole(ctx),
		IdempotencyKey: strings.TrimSpace(ctx.GetHeader("Idempotency-Key")),
	})
	if err != nil {
		switch err.Error() {
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		case "IDEMPOTENCY_KEY_REQUIRED":
			responses.BadRequest(ctx, "IDEMPOTENCY_KEY_REQUIRED", "请求缺少必要信息，请刷新后再试")
		case "INVALID_AMOUNT":
			responses.BadRequest(ctx, "INVALID_AMOUNT", "金额必须大于 0")
		case "NOT_FOUND":
			responses.NotFound(ctx, "NOT_FOUND", "这笔账单不存在或已被删除")
		case "IDEMPOTENCY_KEY_REUSED":
			responses.Conflict(ctx, "IDEMPOTENCY_KEY_REUSED", "这次登记和刚才的请求不一致，请刷新后重新提交")
		case "INVALID_DIRECTION":
			responses.Conflict(ctx, "INVALID_DIRECTION", "这笔账单不支持当前操作，请确认是收款还是付款")
		case "INVALID_LEDGER_DIRECTION":
			responses.Conflict(ctx, "INVALID_LEDGER_DIRECTION", "这笔账单的方向设置有误，请联系管理员检查")
		case "ALREADY_SETTLED":
			responses.Conflict(ctx, "ALREADY_SETTLED", "这笔账已经结清，无需重复登记")
		case "OVER_SETTLEMENT":
			responses.Conflict(ctx, "OVER_SETTLEMENT", "登记金额不能超过未结金额")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeSettlement, scopeDashboard, scopeAudit)
	responses.Success(ctx, result)
}

func parsePositiveInt(raw string, defaultValue, maxValue int) int {
	limit := defaultValue
	if v := strings.TrimSpace(raw); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if maxValue > 0 && limit > maxValue {
		limit = maxValue
	}
	return limit
}

package controllers

import (
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	fnUC "cloudpsi-backend/internal/usecase/freightnotification"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

const freightDocType = "FreightRecord"

func (c *Controllers) CreateFreightRecord(ctx *gin.Context) {
	type body struct {
		BizType       string `json:"biz_type"`
		BizID         string `json:"biz_id"`
		Carrier       string `json:"carrier"`
		TrackingNo    string `json:"tracking_no"`
		AmountCents   int64  `json:"amount_cents"`
		Remark        string `json:"remark"`
		AttachmentURL string `json:"attachment_url"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.freightService.CreateFreightRecord(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.GetString("user_id")), fnUC.CreateFreightRecordParams{
		BizType:       b.BizType,
		BizID:         b.BizID,
		Carrier:       b.Carrier,
		TrackingNo:    b.TrackingNo,
		AmountCents:   b.AmountCents,
		Remark:        b.Remark,
		AttachmentURL: b.AttachmentURL,
	})
	if err != nil {
		handleFreightError(ctx, err)
		return
	}
	_ = shared.WriteAuditLog(c.db.WithContext(ctx), "freight_record.created", freightDocType, item.ID, item.No, item.CreatedBy, map[string]any{
		"biz_type": item.BizType,
		"biz_id":   item.BizID,
		"status":   item.PaymentStatus,
		"amount":   item.AmountCents,
	})
	c.publishLiveSync(scopeSettlement, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) ListFreightRecords(ctx *gin.Context) {
	items, err := c.freightService.ListFreightRecords(
		ctx,
		actorScopeFromGin(ctx),
		ctx.Query("biz_type"),
		ctx.Query("biz_id"),
		ctx.Query("payment_status"),
		parsePositiveInt(ctx.Query("limit"), 100, 500),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetFreightRecord(ctx *gin.Context) {
	item, err := c.freightService.GetFreightRecord(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "运费记录不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) UpdateFreightRecord(ctx *gin.Context) {
	type body struct {
		Carrier       string `json:"carrier"`
		TrackingNo    string `json:"tracking_no"`
		AmountCents   int64  `json:"amount_cents"`
		Remark        string `json:"remark"`
		AttachmentURL string `json:"attachment_url"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.freightService.UpdateFreightRecord(ctx, actorScopeFromGin(ctx), ctx.Param("id"), fnUC.UpdateFreightRecordParams{
		Carrier:       b.Carrier,
		TrackingNo:    b.TrackingNo,
		AmountCents:   b.AmountCents,
		Remark:        b.Remark,
		AttachmentURL: b.AttachmentURL,
	})
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "运费记录不存在")
		return
	}
	_ = shared.WriteAuditLog(c.db.WithContext(ctx), "freight_record.updated", freightDocType, item.ID, item.No, strings.TrimSpace(ctx.GetString("user_id")), map[string]any{
		"status": item.PaymentStatus,
		"amount": item.AmountCents,
	})
	c.publishLiveSync(scopeSettlement, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) MarkFreightRecordPaid(ctx *gin.Context) {
	item, changed, err := c.freightService.MarkFreightRecordPaid(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.GetString("user_id")), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "运费记录不存在")
		return
	}
	if changed {
		_ = shared.WriteAuditLog(c.db.WithContext(ctx), "freight_record.paid", freightDocType, item.ID, item.No, strings.TrimSpace(ctx.GetString("user_id")), map[string]any{
			"status":  item.PaymentStatus,
			"paid_at": item.PaidAt,
		})
		c.publishLiveSync(scopeSettlement, scopeDashboard, scopeAudit)
	}
	responses.Success(ctx, item)
}

func (c *Controllers) DeleteFreightRecord(ctx *gin.Context) {
	item, err := c.freightService.DeleteFreightRecord(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "运费记录不存在")
		return
	}
	_ = shared.WriteAuditLog(c.db.WithContext(ctx), "freight_record.deleted", freightDocType, item.ID, item.No, strings.TrimSpace(ctx.GetString("user_id")), map[string]any{
		"deleted_at": item.DeletedAt,
	})
	c.publishLiveSync(scopeSettlement, scopeDashboard, scopeAudit)
	responses.Success(ctx, gin.H{"deleted": true})
}

func (c *Controllers) SummarizeFreightRecords(ctx *gin.Context) {
	items, err := c.freightService.SummarizeFreightRecords(ctx, actorScopeFromGin(ctx), ctx.Query("biz_type"), ctx.Query("biz_id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) ListNotifications(ctx *gin.Context) {
	items, err := c.freightService.ListNotifications(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.GetString("user_id")), parsePositiveInt(ctx.Query("limit"), 100, 500), strings.EqualFold(ctx.Query("include_dismissed"), "true"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetNotificationUnreadCount(ctx *gin.Context) {
	count, err := c.freightService.GetNotificationUnreadCount(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.GetString("user_id")))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"count": count})
}

func (c *Controllers) MarkNotificationRead(ctx *gin.Context) {
	if err := c.freightService.MarkNotificationRead(ctx, strings.TrimSpace(ctx.GetString("user_id")), ctx.Param("source_type"), ctx.Param("source_id"), time.Now().UTC()); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit)
	responses.Success(ctx, gin.H{"ok": true})
}

func (c *Controllers) DismissNotification(ctx *gin.Context) {
	if err := c.freightService.DismissNotification(ctx, strings.TrimSpace(ctx.GetString("user_id")), ctx.Param("source_type"), ctx.Param("source_id"), time.Now().UTC()); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit)
	responses.Success(ctx, gin.H{"ok": true})
}

func (c *Controllers) MarkAllNotificationsRead(ctx *gin.Context) {
	if err := c.freightService.MarkAllNotificationsRead(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.GetString("user_id")), time.Now().UTC()); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeDashboard, scopeAudit)
	responses.Success(ctx, gin.H{"ok": true})
}

func handleFreightError(ctx *gin.Context, err error) {
	if err == nil {
		return
	}
	switch strings.TrimSpace(err.Error()) {
	case "NOT_FOUND":
		responses.NotFound(ctx, "NOT_FOUND", "关联单据不存在")
	case "FORBIDDEN":
		responses.Forbidden(ctx, "FORBIDDEN", "当前账号没有执行该操作的权限")
	case "INVALID_REQUEST":
		responses.BadRequest(ctx, "INVALID_REQUEST", "参数不合法")
	default:
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			responses.Conflict(ctx, "FREIGHT_RECORD_EXISTS", "运费单号已存在")
			return
		}
		if errors.Is(err, contextCanceledErr()) {
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

func contextCanceledErr() error {
	return errors.New("context canceled")
}

package controllers

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) CreateConversation(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	conv, err := c.convService.CreateConversation(ctx, userID)
	if err != nil {
		switch err.Error() {
		case "MISSING_USER":
			responses.Unauthorized(ctx, "MISSING_USER", "缺少用户身份")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.SuccessCreated(ctx, gin.H{"conversation_id": conv.ID})
}

func (c *Controllers) SendMessage(ctx *gin.Context) {
	type body struct {
		Text string `json:"text"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	userID := ctx.GetString("user_id")
	convID := ctx.Param("id")
	reply, draft, err := c.convService.SendMessage(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), userID, convID, b.Text)
	if err != nil {
		switch err.Error() {
		case "MISSING_CONVERSATION_ID":
			responses.BadRequest(ctx, "MISSING_CONVERSATION_ID", "缺少会话ID")
		case "CONVERSATION_NOT_FOUND":
			responses.NotFound(ctx, "CONVERSATION_NOT_FOUND", "会话不存在")
		case "CONVERSATION_FORBIDDEN":
			responses.Forbidden(ctx, "CONVERSATION_FORBIDDEN", "无权限访问该会话")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, gin.H{"reply": reply, "draft": draft})
}

func (c *Controllers) CommitConversation(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	convID := ctx.Param("id")
	res, err := c.convService.Commit(shared.WithActorRole(ctx.Request.Context(), ctx.GetString("user_role")), userID, convID)
	if err != nil {
		switch err.Error() {
		case "CONVERSATION_NOT_FOUND":
			responses.NotFound(ctx, "CONVERSATION_NOT_FOUND", "会话不存在")
		case "CONVERSATION_FORBIDDEN":
			responses.Forbidden(ctx, "CONVERSATION_FORBIDDEN", "无权限访问该会话")
		case "CONVERSATION_ENDED":
			responses.BadRequest(ctx, "CONVERSATION_ENDED", "会话已结束，请新建会话")
		case "UNSUPPORTED_INTENT":
			responses.BadRequest(ctx, "UNSUPPORTED_INTENT", "这段对话暂时不能直接提交，请先补充必要信息")
		case "SUPPLIER_REQUIRED":
			responses.BadRequest(ctx, "SUPPLIER_REQUIRED", "请先选择供应商")
		case "CUSTOMER_REQUIRED":
			responses.BadRequest(ctx, "CUSTOMER_REQUIRED", "请先选择客户")
		case "SOURCE_DOC_REQUIRED":
			responses.BadRequest(ctx, "SOURCE_DOC_REQUIRED", "请先提供原始单据编号")
		case "SOURCE_DOC_NOT_FOUND":
			responses.NotFound(ctx, "SOURCE_DOC_NOT_FOUND", "原始单据不存在")
		case "SOURCE_DOC_STATUS_INVALID":
			responses.Conflict(ctx, "SOURCE_DOC_STATUS_INVALID", "原始单据当前状态不允许退货")
		case "NOTHING_TO_RETURN":
			responses.Conflict(ctx, "NOTHING_TO_RETURN", "这张单据已经没有可退数量")
		case "REASON_REQUIRED":
			responses.BadRequest(ctx, "REASON_REQUIRED", "请先填写调整原因")
		case "LINES_REQUIRED":
			responses.BadRequest(ctx, "LINES_REQUIRED", "请至少添加一条商品明细")
		case "INSUFFICIENT_STOCK":
			responses.Conflict(ctx, "INSUFFICIENT_STOCK", "库存不足，无法完成提交")
		case "PRODUCT_REQUIRED", "INVALID_QTY", "INVALID_UNIT_PRICE":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		case "PURCHASE_INBOUND_DISABLED":
			responses.InternalServerError(ctx, "PURCHASE_INBOUND_DISABLED", "服务未启用采购入库")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(buildConversationSyncScopes(res.DocType)...)
	responses.Success(ctx, gin.H{"result": res})
}

func (c *Controllers) CancelConversation(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	convID := ctx.Param("id")
	if err := c.convService.Cancel(ctx, userID, convID); err != nil {
		switch err.Error() {
		case "CONVERSATION_NOT_FOUND":
			responses.NotFound(ctx, "CONVERSATION_NOT_FOUND", "会话不存在")
		case "CONVERSATION_FORBIDDEN":
			responses.Forbidden(ctx, "CONVERSATION_FORBIDDEN", "无权限访问该会话")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, gin.H{})
}

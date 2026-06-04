package controllers

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

func handleReturnCreateError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "SOURCE_DOC_REQUIRED", "INVALID_QTY", "SOURCE_LINE_NOT_FOUND":
		responses.BadRequest(ctx, err.Error(), "参数不合法")
	case "SOURCE_DOC_NOT_FOUND":
		responses.NotFound(ctx, "SOURCE_DOC_NOT_FOUND", "原始单据不存在")
	case "SOURCE_DOC_STATUS_INVALID":
		responses.Conflict(ctx, "SOURCE_DOC_STATUS_INVALID", "原始单据当前状态不允许退货")
	case "NOTHING_TO_RETURN":
		responses.Conflict(ctx, "NOTHING_TO_RETURN", "这张单据已经没有可退数量")
	case "RETURN_QTY_EXCEEDS_REMAINING":
		responses.Conflict(ctx, "RETURN_QTY_EXCEEDS_REMAINING", "退货数量超过可退数量")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}

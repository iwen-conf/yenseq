package controllers

import (
	"errors"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) RunAIQuery(ctx *gin.Context) {
	type body struct {
		Question string `json:"question"`
	}
	var input body
	if err := ctx.ShouldBindJSON(&input); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	service, err := c.aiQueryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	result, err := service.Run(ctx.Request.Context(), actorScopeFromGin(ctx), currentUserID(ctx), input.Question)
	if err != nil {
		switch {
		case errors.Is(err, aiqueryService.ErrQuestionRequired):
			responses.BadRequest(ctx, "QUESTION_REQUIRED", "请输入问题")
		case errors.Is(err, aiqueryService.ErrLLMNotConfigured):
			responses.BadRequest(ctx, "LLM_NOT_CONFIGURED", "AI 查询尚未配置")
		case errors.Is(err, aiqueryService.ErrLLMTimeout):
			responses.GatewayTimeout(ctx, "LLM_TIMEOUT", "AI 服务响应超时，请稍后重试")
		case errors.Is(err, aiqueryService.ErrUnsafeSQL):
			responses.BadRequest(ctx, "UNSAFE_SQL", "生成的查询不安全，已拒绝执行")
		case errors.Is(err, aiqueryService.ErrSensitiveOperation):
			responses.Forbidden(ctx, "SENSITIVE_OPERATION", "敏感操作，当前门店和角色不支持此操作。请联系管理员或老板")
		case errors.Is(err, aiqueryService.ErrMultiTableUnsupported):
			responses.BadRequest(ctx, "MULTI_TABLE_UNSUPPORTED", "暂不支持跨表查询")
		case errors.Is(err, aiqueryService.ErrUnsupportedQuery):
			responses.BadRequest(ctx, "UNSUPPORTED_QUERY", "暂不支持该查询")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, result)
}

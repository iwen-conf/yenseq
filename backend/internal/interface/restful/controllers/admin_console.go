package controllers

import (
	"context"
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) GetAdminConsoleSettings(ctx *gin.Context) {
	settings, err := c.loadAdminConsoleSettings(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, settings)
}

func (c *Controllers) UpdateAdminConsoleSettings(ctx *gin.Context) {
	var payload shared.AdminConsoleSettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	payload.UpdatedBy = strings.TrimSpace(currentUserID(ctx))
	payload.UpdatedAt = time.Now().UTC()
	updated, err := c.updateAdminConsoleSettings(ctx.Request.Context(), payload)
	if err != nil {
		if isAdminConsoleValidationError(err) {
			responses.BadRequest(ctx, err.Error(), validationMessageForAdminConsole(err))
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeConsole, scopeDashboard)
	responses.Success(ctx, updated)
}

func (c *Controllers) GetAISettings(ctx *gin.Context) {
	settings, err := c.loadAISettings(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, settings)
}

func (c *Controllers) UpdateAISettings(ctx *gin.Context) {
	var payload shared.AISettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	payload.UpdatedBy = strings.TrimSpace(currentUserID(ctx))
	payload.UpdatedAt = time.Now().UTC()
	updated, err := c.updateAISettings(ctx.Request.Context(), payload)
	if err != nil {
		if isAISettingsValidationError(err) {
			responses.BadRequest(ctx, err.Error(), validationMessageForAISettings(err))
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeConsole)
	responses.Success(ctx, updated)
}

func (c *Controllers) ListAIModels(ctx *gin.Context) {
	var payload shared.AISettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	models, err := c.listAIModels(ctx.Request.Context(), payload)
	if err != nil {
		if isAISettingsValidationError(err) {
			responses.BadRequest(ctx, err.Error(), validationMessageForAISettings(err))
			return
		}
		responses.BadRequest(ctx, "AI_MODEL_FETCH_FAILED", "模型列表获取失败")
		return
	}
	responses.Success(ctx, models)
}

func (c *Controllers) GetOnePassKeySettings(ctx *gin.Context) {
	settings, err := c.loadOnePassKeySettings(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, settings)
}

func (c *Controllers) UpdateOnePassKeySettings(ctx *gin.Context) {
	var payload shared.OnePassKeySettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	payload.UpdatedBy = strings.TrimSpace(currentUserID(ctx))
	payload.UpdatedAt = time.Now().UTC()
	updated, err := c.updateOnePassKeySettings(ctx.Request.Context(), payload)
	if err != nil {
		if isOnePassKeySettingsValidationError(err) {
			responses.BadRequest(ctx, err.Error(), validationMessageForOnePassKeySettings(err))
			return
		}
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeConsole)
	responses.Success(ctx, updated)
}

func (c *Controllers) loadAdminConsoleSettings(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Get(ctx)
}

func (c *Controllers) updateAdminConsoleSettings(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Update(ctx, settings)
}

func (c *Controllers) loadAISettings(ctx context.Context) (*shared.AISettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.GetAISettings(ctx)
}

func (c *Controllers) updateAISettings(ctx context.Context, settings shared.AISettings) (*shared.AISettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.UpdateAISettings(ctx, settings)
}

func (c *Controllers) listAIModels(ctx context.Context, settings shared.AISettings) (*shared.AIModelList, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.ListAIModels(ctx, settings)
}

func (c *Controllers) loadOnePassKeySettings(ctx context.Context) (*shared.OnePassKeySettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		defaults := shared.DefaultOnePassKeySettings()
		return &defaults, nil
	}
	return service.GetOnePassKeySettings(ctx)
}

func (c *Controllers) updateOnePassKeySettings(ctx context.Context, settings shared.OnePassKeySettings) (*shared.OnePassKeySettings, error) {
	service, err := c.adminConsoleServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.UpdateOnePassKeySettings(ctx, settings)
}

func isAdminConsoleValidationError(err error) bool {
	if err == nil {
		return false
	}
	switch err.Error() {
	case "INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS":
		return true
	default:
		return false
	}
}

func isAISettingsValidationError(err error) bool {
	if err == nil {
		return false
	}
	return isAISettingsValidationCode(err.Error())
}

func isAISettingsValidationCode(code string) bool {
	switch code {
	case "INVALID_AI_PROTOCOL", "INVALID_AI_BASE_URL", "AI_API_KEY_REQUIRED", "AI_MODEL_REQUIRED":
		return true
	default:
		return false
	}
}

func isOnePassKeySettingsValidationError(err error) bool {
	if err == nil {
		return false
	}
	switch err.Error() {
	case "ONEPASSKEY_USER_ID_HEADER_REQUIRED",
		"ONEPASSKEY_USER_ROLE_HEADER_REQUIRED",
		"ONEPASSKEY_DEVICE_ID_HEADER_REQUIRED",
		"INVALID_ONEPASSKEY_ROLE_MAPPING",
		"INVALID_ONEPASSKEY_EMAIL_DOMAIN":
		return true
	default:
		return false
	}
}

func validationMessageForAISettings(err error) string {
	switch err.Error() {
	case "INVALID_AI_PROTOCOL":
		return "请选择有效的提供商协议"
	case "INVALID_AI_BASE_URL":
		return "请输入有效的 BaseURL"
	case "AI_API_KEY_REQUIRED":
		return "请输入 API Key"
	case "AI_MODEL_REQUIRED":
		return "请选择模型"
	default:
		return "AI 配置不合法"
	}
}

func validationMessageForAdminConsole(err error) string {
	switch err.Error() {
	case "INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS":
		return "超期宽限天数必须在 0 到 60 之间"
	default:
		return "控制台配置不合法"
	}
}

func validationMessageForOnePassKeySettings(err error) string {
	switch err.Error() {
	case "ONEPASSKEY_USER_ID_HEADER_REQUIRED":
		return "请填写 OnePassKey 用户 ID Header"
	case "ONEPASSKEY_USER_ROLE_HEADER_REQUIRED":
		return "请填写 OnePassKey 用户角色 Header"
	case "ONEPASSKEY_DEVICE_ID_HEADER_REQUIRED":
		return "请填写 OnePassKey 设备 Header"
	case "INVALID_ONEPASSKEY_ROLE_MAPPING":
		return "请选择有效的 OnePassKey 角色映射"
	case "INVALID_ONEPASSKEY_EMAIL_DOMAIN":
		return "请输入有效的 OnePassKey 邮箱域"
	default:
		return "OnePassKey 配置不合法"
	}
}

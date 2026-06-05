package controllers

import (
	"context"
	"errors"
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
	payload.UpdatedBy = strings.TrimSpace(ctx.GetString("user_id"))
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

func (c *Controllers) loadAdminConsoleSettings(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	if c.adminConsoleService == nil {
		return nil, errors.New("missing admin console service")
	}
	return c.adminConsoleService.Get(ctx)
}

func (c *Controllers) updateAdminConsoleSettings(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error) {
	if c.adminConsoleService == nil {
		return nil, errors.New("missing admin console service")
	}
	return c.adminConsoleService.Update(ctx, settings)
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

func validationMessageForAdminConsole(err error) string {
	switch err.Error() {
	case "INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS":
		return "超期宽限天数必须在 0 到 60 之间"
	default:
		return "控制台配置不合法"
	}
}

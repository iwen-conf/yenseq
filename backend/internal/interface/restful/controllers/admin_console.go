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
	payload.UpdatedBy = strings.TrimSpace(ctx.GetString("user_id"))
	payload.UpdatedAt = time.Now().UTC()
	if err := shared.ValidateAdminConsoleSettings(payload); err != nil {
		responses.BadRequest(ctx, err.Error(), validationMessageForAdminConsole(err))
		return
	}
	if err := c.saveAdminConsoleSettings(ctx, payload); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	c.publishLiveSync(scopeConsole, scopeDashboard)
	responses.Success(ctx, payload)
}

func (c *Controllers) loadAdminConsoleSettings(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	return shared.LoadAdminConsoleSettings(ctx, c.db)
}

func (c *Controllers) saveAdminConsoleSettings(ctx *gin.Context, settings shared.AdminConsoleSettings) error {
	return shared.SaveAdminConsoleSettings(ctx, c.db, settings)
}

func validationMessageForAdminConsole(err error) string {
	switch err.Error() {
	case "INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS":
		return "超期宽限天数必须在 0 到 60 之间"
	default:
		return "控制台配置不合法"
	}
}

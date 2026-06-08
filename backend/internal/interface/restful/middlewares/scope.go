package middlewares

import (
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

const ActiveRoleHeader = "X-CloudPSI-Role"

func ScopeMiddleware(resolver authdomain.ScopeResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString(ContextUserIDKey)
		if userID == "" || resolver == nil {
			c.Next()
			return
		}
		activeRole := strings.TrimSpace(c.GetHeader(ActiveRoleHeader))
		if activeRole == "" {
			activeRole = strings.TrimSpace(c.GetString(ContextCurrentRoleKey))
		}
		scope, err := resolver.Resolve(c.Request.Context(), userID, activeRole)
		if err != nil {
			if err.Error() == "ROLE_NOT_AVAILABLE" {
				responses.Forbidden(c, "ROLE_NOT_AVAILABLE", "当前账号不可切换到该角色")
				c.Abort()
				return
			}
			responses.InternalServerError(c, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			c.Abort()
			return
		}
		if scope != nil {
			c.Set(ContextCurrentRoleKey, strings.TrimSpace(scope.BaseRole))
		}
		c.Set(authdomain.CtxKeyActorScope, scope)
		c.Next()
	}
}

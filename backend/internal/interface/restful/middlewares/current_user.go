package middlewares

import (
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"strings"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func LoadCurrentUser(users repositories.User) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := strings.TrimSpace(c.GetString("user_id"))
		if userID == "" || users == nil {
			c.Next()
			return
		}

		user, err := users.GetByID(c.Request.Context(), userID)
		if err != nil {
			responses.InternalServerError(c, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			c.Abort()
			return
		}
		if user == nil {
			responses.Unauthorized(c, "INVALID_TOKEN", "登录状态已失效，请重新登录")
			c.Abort()
			return
		}
		if strings.TrimSpace(user.Status) != "" && strings.TrimSpace(user.Status) != "active" {
			responses.Forbidden(c, "ACCOUNT_INACTIVE", "当前账号已停用")
			c.Abort()
			return
		}

		c.Set("user_role", strings.TrimSpace(user.Role))
		c.Set("user_email", strings.TrimSpace(user.Email))
		c.Set("user_nickname", strings.TrimSpace(user.Nickname))
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if v := strings.TrimSpace(role); v != "" {
			allowed[v] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		role := strings.TrimSpace(c.GetString("user_role"))
		if role == "" {
			responses.Forbidden(c, "ROLE_REQUIRED", "当前账号未配置角色，无法执行该操作")
			c.Abort()
			return
		}
		if _, ok := allowed[role]; !ok {
			responses.Forbidden(c, "FORBIDDEN", "当前账号没有执行该操作的权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireConsolePermission(db *gorm.DB, capability string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := strings.TrimSpace(c.GetString("user_role"))
		if err := shared.EnsureAdminConsolePermission(c.Request.Context(), sqlitepersist.NewGormQuerier(db), role, capability, roles...); err != nil {
			if err.Error() == "ROLE_REQUIRED" || err.Error() == "FORBIDDEN" {
				responses.Forbidden(c, err.Error(), "当前账号没有执行该操作的权限")
				c.Abort()
				return
			}
			responses.InternalServerError(c, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			c.Abort()
			return
		}
		c.Next()
	}
}

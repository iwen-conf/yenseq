package middlewares

import (
	"strings"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func LoadCurrentUser(users repositories.User) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := strings.TrimSpace(c.GetString(ContextUserIDKey))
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

		baseRole := strings.TrimSpace(user.Role)
		c.Set(ContextBaseRoleKey, baseRole)
		c.Set(ContextCurrentRoleKey, baseRole)
		c.Set(ContextUserEmailKey, strings.TrimSpace(user.Email))
		c.Set(ContextUserNicknameKey, strings.TrimSpace(user.Nickname))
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
		role := strings.TrimSpace(c.GetString(ContextCurrentRoleKey))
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

type ConsolePermissionRequirement struct {
	Capability string
	Roles      []string
}

func RequireConsolePermission(q repositories.Querier, capability string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := strings.TrimSpace(c.GetString(ContextCurrentRoleKey))
		if err := shared.EnsureAdminConsolePermission(c.Request.Context(), q, role, capability, roles...); err != nil {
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

func RequireAnyConsolePermission(q repositories.Querier, requirements ...ConsolePermissionRequirement) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := strings.TrimSpace(c.GetString(ContextCurrentRoleKey))
		var internalErr error
		for _, requirement := range requirements {
			err := shared.EnsureAdminConsolePermission(c.Request.Context(), q, role, requirement.Capability, requirement.Roles...)
			if err == nil {
				c.Next()
				return
			}
			if err.Error() != "ROLE_REQUIRED" && err.Error() != "FORBIDDEN" {
				internalErr = err
			}
		}
		if internalErr != nil {
			responses.InternalServerError(c, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			c.Abort()
			return
		}
		responses.Forbidden(c, "FORBIDDEN", "当前账号没有执行该操作的权限")
		c.Abort()
	}
}

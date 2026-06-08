package middlewares

import (
	"strings"

	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey       = "user_id"
	ContextCurrentRoleKey  = "user_role"
	ContextBaseRoleKey     = "user_base_role"
	ContextUserEmailKey    = "user_email"
	ContextUserNicknameKey = "user_nickname"
)

type AuthContext struct {
	JWTService *security.JWTService
}

func Auth(authCtx AuthContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractAuthToken(c)
		if authCtx.JWTService == nil || token == "" {
			responses.Unauthorized(c, "MISSING_TOKEN", "未提供访问令牌")
			c.Abort()
			return
		}
		claims, err := authCtx.JWTService.ParseAccessToken(token)
		if err != nil || claims == nil || strings.TrimSpace(claims.Subject) == "" {
			responses.Unauthorized(c, "INVALID_TOKEN", "登录状态已失效，请重新登录")
			c.Abort()
			return
		}
		c.Set(ContextUserIDKey, strings.TrimSpace(claims.Subject))
		c.Next()
	}
}

func OptionalAuth(authCtx AuthContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractAuthToken(c)
		if authCtx.JWTService == nil || token == "" {
			c.Next()
			return
		}
		claims, err := authCtx.JWTService.ParseAccessToken(token)
		if err == nil && claims != nil && strings.TrimSpace(claims.Subject) != "" {
			c.Set(ContextUserIDKey, strings.TrimSpace(claims.Subject))
		}
		c.Next()
	}
}

func extractAuthToken(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if authz := strings.TrimSpace(c.GetHeader("Authorization")); authz != "" {
		const bearer = "Bearer "
		if strings.HasPrefix(authz, bearer) {
			return strings.TrimSpace(authz[len(bearer):])
		}
	}
	if token := strings.TrimSpace(c.Query("access_token")); token != "" {
		return token
	}
	return strings.TrimSpace(c.Query("token"))
}

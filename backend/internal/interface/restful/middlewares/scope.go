package middlewares

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

func ScopeMiddleware(resolver authdomain.ScopeResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString(ContextUserIDKey)
		if userID == "" || resolver == nil {
			c.Next()
			return
		}
		scope, err := resolver.Resolve(c.Request.Context(), userID)
		if err != nil {
			responses.InternalServerError(c, "INTERNAL_SERVER_ERROR", "服务器内部错误")
			c.Abort()
			return
		}
		c.Set(authdomain.CtxKeyActorScope, scope)
		c.Next()
	}
}

package middlewares

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("user_id") == "" {
			responses.Unauthorized(c, "MISSING_TOKEN", "未提供访问令牌")
			c.Abort()
			return
		}
		c.Next()
	}
}

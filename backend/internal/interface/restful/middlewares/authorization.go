package middlewares

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	"github.com/gin-gonic/gin"
)

func AuthorizationContext(contract authdomain.Contract) gin.HandlerFunc {
	return func(c *gin.Context) {
		if contract != nil {
			c.Request = c.Request.WithContext(authdomain.WithAuthorization(c.Request.Context(), contract))
		}
		c.Next()
	}
}

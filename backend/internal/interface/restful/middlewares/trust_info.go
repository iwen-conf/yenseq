package middlewares

import (
	"strings"

	"cloudpsi-backend/internal/infrastructure/support/security"
	"github.com/gin-gonic/gin"
)

func GetTrustInfo(jwtService *security.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string
		if authz := c.GetHeader("Authorization"); authz != "" {
			const bearer = "Bearer "
			if len(authz) > len(bearer) && strings.HasPrefix(authz, bearer) {
				tokenStr = strings.TrimSpace(authz[len(bearer):])
			}
		}
		if tokenStr == "" {
			if q := c.Query("access_token"); q != "" {
				tokenStr = strings.TrimSpace(q)
			}
			if tokenStr == "" {
				if q := c.Query("token"); q != "" {
					tokenStr = strings.TrimSpace(q)
				}
			}
		}
		if jwtService != nil && tokenStr != "" {
			if claims, err := jwtService.ValidateToken(tokenStr); err == nil && claims != nil && claims.Subject != "" {
				c.Set("user_id", claims.Subject)
			}
		}
		c.Next()
	}
}

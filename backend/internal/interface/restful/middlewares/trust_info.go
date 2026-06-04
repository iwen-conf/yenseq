package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
)

func GetTrustInfo(tm *jwt.TokenManager) gin.HandlerFunc {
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
		if tm != nil && tokenStr != "" {
			if claims, err := tm.ValidateToken(tokenStr); err == nil && claims != nil && claims.Subject != "" {
				c.Set("user_id", claims.Subject)
			}
		}
		c.Next()
	}
}

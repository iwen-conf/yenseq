package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func registerAuthOnlyRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("/auth/wechat/bind", c.BindWechat)
	r.POST("/auth/oidc/bind/start", c.OIDCBindStart)
	RegisterBackupRoutes(r, c)
	RegisterAdminConsoleRoutes(r, c)
}

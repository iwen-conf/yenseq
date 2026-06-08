package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.GET("/options", c.AuthOptions)
	r.POST("/onepasskey/login", c.OnePassKeyLogin)
	r.POST("/wechat/login", c.WechatLogin)
	r.GET("/oidc/start", c.OIDCStart)
	r.GET("/oidc/callback", c.OIDCCallback)
	r.POST("/register", c.Register)
	r.POST("/login", c.Login)
	r.POST("/refresh", c.Refresh)
	r.POST("/logout", c.Logout)
}

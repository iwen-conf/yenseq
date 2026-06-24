package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func registerPublicRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	RegisterAuthRoutes(r.Group("/auth"), c)
	RegisterMCPRoutes(r, c)
	r.GET("/branding/logo.png", c.GetBrandingLogo)
}

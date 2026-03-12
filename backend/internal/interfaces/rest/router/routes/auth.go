package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("/register", c.Register)
	r.POST("/login", c.Login)
	r.POST("/refresh", c.Refresh)
	r.POST("/logout", c.Logout)
}

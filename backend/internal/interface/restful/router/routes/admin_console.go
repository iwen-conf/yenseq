package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAdminConsoleRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	reader := r.Group("/admin-console")
	reader.Use(middlewares.RequireAuth())
	reader.GET("", c.GetAdminConsoleSettings)

	writer := r.Group("/admin-console")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.PATCH("", c.UpdateAdminConsoleSettings)
}

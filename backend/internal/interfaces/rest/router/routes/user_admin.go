package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterUserAdminRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.GET("/me", c.GetCurrentUser)

	reader := r.Group("/users")
	reader.Use(middlewares.RequireRoles("owner", "admin"))
	reader.GET("", c.ListUsers)

	writer := r.Group("/users")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.POST("", c.CreateUser)
	writer.PATCH("/:id/role", c.UpdateUserRole)
	writer.PATCH("/:id/status", c.UpdateUserStatus)
	writer.PATCH("/:id/password", c.ResetUserPassword)
}

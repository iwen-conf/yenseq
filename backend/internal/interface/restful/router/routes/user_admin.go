package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterUserAdminRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	r.GET("/me", c.GetCurrentUser)
	r.GET("/me/scope", c.GetCurrentUserScope)

	reader := r.Group("/users")
	reader.Use(middlewares.RequireConsolePermission(db, shared.PermissionManageUsers, "owner", "admin"))
	reader.GET("", c.ListUsers)

	writer := r.Group("/users")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionManageUsers, "owner", "admin"))
	writer.POST("", c.CreateUser)
	writer.PATCH("/:id/role", c.UpdateUserRole)
	writer.PATCH("/:id/status", c.UpdateUserStatus)
	writer.PATCH("/:id/password", c.ResetUserPassword)
}

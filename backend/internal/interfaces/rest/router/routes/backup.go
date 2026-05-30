package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterBackupRoutes(r *gin.RouterGroup, c *controllers.Controllers, _ *gorm.DB) {
	writer := r.Group("/admin/backups")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.POST("", c.ExportBackupArchive)
	writer.GET("/manifest", c.GetBackupManifest)
}

package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterBackupRoutes(r *gin.RouterGroup, c *controllers.Controllers, _ *gorm.DB) {
	writer := r.Group("/admin/backups")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.POST("", c.ExportBackupArchive)
	writer.POST("/save", c.SaveBackupArchive)
	writer.GET("/manifest", c.GetBackupManifest)
}

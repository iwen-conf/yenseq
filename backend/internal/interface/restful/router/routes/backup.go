package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterBackupRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("/admin/backups")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.POST("", c.ExportBackupArchive)
	writer.POST("/save", c.SaveBackupArchive)
	writer.POST("/restore-preview", c.PreviewBackupRestore)
	writer.GET("/manifest", c.GetBackupManifest)
}

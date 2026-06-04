package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterAuditLogRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	readable := r.Group("")
	readable.Use(middlewares.RequireConsolePermission(db, shared.PermissionViewAudit, "owner", "admin", "auditor"))
	readable.GET("/audit-logs", c.ListAuditLogs)
}

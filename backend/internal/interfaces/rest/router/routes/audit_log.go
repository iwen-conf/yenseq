package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAuditLogRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	readable := r.Group("")
	readable.Use(middlewares.RequireRoles("owner", "admin", "auditor"))
	readable.GET("/audit-logs", c.ListAuditLogs)
}

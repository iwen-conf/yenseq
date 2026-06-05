package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterAuditLogRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	readable := r.Group("")
	readable.Use(middlewares.RequireConsolePermission(q, shared.PermissionViewAudit, "owner", "admin", "auditor"))
	readable.GET("/audit-logs", c.ListAuditLogs)
}

package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.GET("/dashboard/overview", c.GetDashboardOverview)
	r.GET("/dashboard/trends", c.GetDashboardTrends)
	r.GET("/dashboard/alerts", c.GetDashboardAlerts)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireRoles("owner", "admin", "auditor"))
	exporter.GET("/dashboard/reports/operations/export", c.ExportDashboardOperationsReport)
}

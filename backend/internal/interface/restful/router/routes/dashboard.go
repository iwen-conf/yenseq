package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	r.GET("/dashboard/overview", c.GetDashboardOverview)
	r.GET("/dashboard/trends", c.GetDashboardTrends)
	r.GET("/dashboard/alerts", c.GetDashboardAlerts)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"))
	exporter.GET("/dashboard/reports/operations/export", c.ExportDashboardOperationsReport)
}

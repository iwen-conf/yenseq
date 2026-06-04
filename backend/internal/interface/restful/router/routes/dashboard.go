package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterDashboardRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	r.GET("/dashboard/overview", c.GetDashboardOverview)
	r.GET("/dashboard/trends", c.GetDashboardTrends)
	r.GET("/dashboard/alerts", c.GetDashboardAlerts)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"))
	exporter.GET("/dashboard/reports/operations/export", c.ExportDashboardOperationsReport)
}

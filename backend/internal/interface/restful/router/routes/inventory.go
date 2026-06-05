package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterInventoryRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	r.GET("/inventory", c.GetInventory)
	r.GET("/stock-movements", c.ListStockMovements)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"))
	exporter.GET("/inventory/export", c.ExportInventorySummary)
	exporter.GET("/stock-movements/export", c.ExportStockMovements)
}

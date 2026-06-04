package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterInventoryRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	r.GET("/inventory", c.GetInventory)
	r.GET("/stock-movements", c.ListStockMovements)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"))
	exporter.GET("/inventory/export", c.ExportInventorySummary)
	exporter.GET("/stock-movements/export", c.ExportStockMovements)
}

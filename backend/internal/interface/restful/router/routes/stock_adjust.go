package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterStockAdjustRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionCreateStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"))
	writer.POST("", c.CreateStockAdjust)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(db, shared.PermissionSubmitStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"))
	submitter.POST("/:id/submit", c.SubmitStockAdjust)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(db, shared.PermissionReviewStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"))
	reviewer.POST("/:id/approve", c.ApproveStockAdjust)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(db, shared.PermissionCancelStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"))
	canceler.POST("/:id/cancel", c.CancelStockAdjust)

	r.GET("", c.ListStockAdjusts)
	r.GET("/:id", c.GetStockAdjust)
	r.GET("/:id/export", middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportStockAdjust)
}

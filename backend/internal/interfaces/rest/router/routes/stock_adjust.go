package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterStockAdjustRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionCreateStockAdjust, "owner", "admin", "warehouse_clerk"))
	writer.POST("", c.CreateStockAdjust)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(db, shared.PermissionSubmitStockAdjust, "owner", "admin", "warehouse_clerk"))
	submitter.POST("/:id/submit", c.SubmitStockAdjust)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(db, shared.PermissionReviewStockAdjust, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveStockAdjust)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(db, shared.PermissionCancelStockAdjust, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelStockAdjust)

	r.GET("", c.ListStockAdjusts)
	r.GET("/:id", c.GetStockAdjust)
	r.GET("/:id/export", middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportStockAdjust)
}

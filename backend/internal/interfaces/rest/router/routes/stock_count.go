package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterStockCountRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionCreateStockCount, "owner", "admin", "warehouse_clerk"))
	writer.POST("", c.CreateStockCount)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(db, shared.PermissionSubmitStockCount, "owner", "admin", "warehouse_clerk"))
	submitter.POST("/:id/submit", c.SubmitStockCount)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(db, shared.PermissionReviewStockCount, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveStockCount)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(db, shared.PermissionCancelStockCount, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelStockCount)

	r.GET("", c.ListStockCounts)
	r.GET("/:id", c.GetStockCount)
	r.GET("/:id/export", middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportStockCount)
}

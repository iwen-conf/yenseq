package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterPurchaseReturnRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionCreatePurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"))
	writer.POST("", c.CreatePurchaseReturn)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(db, shared.PermissionSubmitPurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"))
	submitter.POST("/:id/submit", c.SubmitPurchaseReturn)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(db, shared.PermissionReviewPurchaseReturn, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApprovePurchaseReturn)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(db, shared.PermissionCancelPurchaseReturn, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelPurchaseReturn)

	r.GET("", c.ListPurchaseReturns)
	r.GET("/:id", c.GetPurchaseReturn)
	r.GET("/:id/export", middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportPurchaseReturn)
}

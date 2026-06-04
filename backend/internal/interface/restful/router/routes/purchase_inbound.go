package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterPurchaseInboundRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionCreatePurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"))
	writer.POST("", c.CreatePurchaseInbound)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(db, shared.PermissionSubmitPurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"))
	submitter.POST("/:id/submit", c.SubmitPurchaseInbound)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(db, shared.PermissionReviewPurchaseInbound, "owner", "admin", "supply_chain_lead"))
	reviewer.POST("/:id/approve", c.ApprovePurchaseInbound)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(db, shared.PermissionCancelPurchaseInbound, "owner", "admin", "supply_chain_lead"))
	canceler.POST("/:id/cancel", c.CancelPurchaseInbound)

	r.GET("", c.ListPurchaseInbounds)
	r.GET("/:id", c.GetPurchaseInbound)
	r.GET("/:id/export", middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportPurchaseInbound)
}

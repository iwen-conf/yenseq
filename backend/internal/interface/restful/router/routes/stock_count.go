package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterStockCountRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(q, shared.PermissionCreateStockCount, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"))
	writer.POST("", c.CreateStockCount)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(q, shared.PermissionSubmitStockCount, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"))
	submitter.POST("/:id/submit", c.SubmitStockCount)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(q, shared.PermissionReviewStockCount, "owner", "admin", "store_manager", "supply_chain_lead"))
	reviewer.POST("/:id/approve", c.ApproveStockCount)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(q, shared.PermissionCancelStockCount, "owner", "admin", "store_manager", "supply_chain_lead"))
	canceler.POST("/:id/cancel", c.CancelStockCount)

	r.GET("", c.ListStockCounts)
	r.GET("/:id", c.GetStockCount)
	r.GET("/:id/export", middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportStockCount)
}

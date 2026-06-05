package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterPurchaseReturnRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(q, shared.PermissionCreatePurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"))
	writer.POST("", c.CreatePurchaseReturn)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(q, shared.PermissionSubmitPurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"))
	submitter.POST("/:id/submit", c.SubmitPurchaseReturn)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(q, shared.PermissionReviewPurchaseReturn, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApprovePurchaseReturn)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(q, shared.PermissionCancelPurchaseReturn, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelPurchaseReturn)

	r.GET("", c.ListPurchaseReturns)
	r.GET("/:id", c.GetPurchaseReturn)
	r.GET("/:id/export", middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportPurchaseReturn)
}

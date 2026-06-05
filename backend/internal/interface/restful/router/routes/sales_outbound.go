package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterSalesOutboundRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(q, shared.PermissionCreateSalesOutbound, "owner", "admin", "seller"))
	writer.POST("", c.CreateSalesOutbound)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(q, shared.PermissionSubmitSalesOutbound, "owner", "admin", "seller"))
	submitter.POST("/:id/submit", c.SubmitSalesOutbound)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(q, shared.PermissionReviewSalesOutbound, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveSalesOutbound)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(q, shared.PermissionCancelSalesOutbound, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelSalesOutbound)

	r.GET("", c.ListSalesOutbounds)
	r.GET("/:id", c.GetSalesOutbound)
	r.GET("/:id/export", middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportSalesOutbound)
}

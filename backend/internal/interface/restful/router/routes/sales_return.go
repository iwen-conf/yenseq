package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterSalesReturnRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(q, shared.PermissionCreateSalesReturn, "owner", "admin", "seller"))
	writer.POST("", c.CreateSalesReturn)

	submitter := r.Group("")
	submitter.Use(middlewares.RequireConsolePermission(q, shared.PermissionSubmitSalesReturn, "owner", "admin", "seller"))
	submitter.POST("/:id/submit", c.SubmitSalesReturn)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireConsolePermission(q, shared.PermissionReviewSalesReturn, "owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveSalesReturn)

	canceler := r.Group("")
	canceler.Use(middlewares.RequireConsolePermission(q, shared.PermissionCancelSalesReturn, "owner", "admin"))
	canceler.POST("/:id/cancel", c.CancelSalesReturn)

	r.GET("", c.ListSalesReturns)
	r.GET("/:id", c.GetSalesReturn)
	r.GET("/:id/export", middlewares.RequireConsolePermission(q, shared.PermissionExportReports, "owner", "admin", "auditor"), c.ExportSalesReturn)
}

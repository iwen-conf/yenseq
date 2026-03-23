package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterSalesReturnRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "seller"))
	writer.POST("", c.CreateSalesReturn)
	writer.POST("/:id/submit", c.SubmitSalesReturn)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveSalesReturn)
	reviewer.POST("/:id/cancel", c.CancelSalesReturn)

	r.GET("", c.ListSalesReturns)
	r.GET("/:id", c.GetSalesReturn)
	r.GET("/:id/export", c.ExportSalesReturn)
}

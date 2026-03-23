package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterSalesOutboundRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "seller"))
	writer.POST("", c.CreateSalesOutbound)
	writer.POST("/:id/submit", c.SubmitSalesOutbound)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveSalesOutbound)
	reviewer.POST("/:id/cancel", c.CancelSalesOutbound)

	r.GET("", c.ListSalesOutbounds)
	r.GET("/:id", c.GetSalesOutbound)
	r.GET("/:id/export", c.ExportSalesOutbound)
}

package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterPurchaseInboundRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "buyer", "warehouse_clerk"))
	writer.POST("", c.CreatePurchaseInbound)
	writer.POST("/:id/submit", c.SubmitPurchaseInbound)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApprovePurchaseInbound)
	reviewer.POST("/:id/cancel", c.CancelPurchaseInbound)

	r.GET("", c.ListPurchaseInbounds)
	r.GET("/:id", c.GetPurchaseInbound)
	r.GET("/:id/export", c.ExportPurchaseInbound)
}

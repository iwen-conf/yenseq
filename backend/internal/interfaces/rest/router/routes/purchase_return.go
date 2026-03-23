package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterPurchaseReturnRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "buyer", "warehouse_clerk"))
	writer.POST("", c.CreatePurchaseReturn)
	writer.POST("/:id/submit", c.SubmitPurchaseReturn)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApprovePurchaseReturn)
	reviewer.POST("/:id/cancel", c.CancelPurchaseReturn)

	r.GET("", c.ListPurchaseReturns)
	r.GET("/:id", c.GetPurchaseReturn)
	r.GET("/:id/export", c.ExportPurchaseReturn)
}

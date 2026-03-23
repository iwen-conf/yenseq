package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterStockCountRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "warehouse_clerk"))
	writer.POST("", c.CreateStockCount)
	writer.POST("/:id/submit", c.SubmitStockCount)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveStockCount)
	reviewer.POST("/:id/cancel", c.CancelStockCount)

	r.GET("", c.ListStockCounts)
	r.GET("/:id", c.GetStockCount)
	r.GET("/:id/export", c.ExportStockCount)
}

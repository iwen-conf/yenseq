package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterStockAdjustRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "warehouse_clerk"))
	writer.POST("", c.CreateStockAdjust)
	writer.POST("/:id/submit", c.SubmitStockAdjust)

	reviewer := r.Group("")
	reviewer.Use(middlewares.RequireRoles("owner", "admin"))
	reviewer.POST("/:id/approve", c.ApproveStockAdjust)
	reviewer.POST("/:id/cancel", c.CancelStockAdjust)

	r.GET("", c.ListStockAdjusts)
	r.GET("/:id", c.GetStockAdjust)
	r.GET("/:id/export", c.ExportStockAdjust)
}

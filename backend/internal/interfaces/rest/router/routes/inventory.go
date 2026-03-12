package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterInventoryRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.GET("/inventory", c.GetInventory)
	r.GET("/stock-movements", c.ListStockMovements)
}

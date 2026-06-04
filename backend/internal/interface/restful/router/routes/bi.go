package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterBIRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	bi := r.Group("/bi")
	bi.GET("/sales", c.GetBISales)
	bi.GET("/purchase", c.GetBIPurchase)
	bi.GET("/inventory", c.GetBIInventory)
}

package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterPurchaseInboundRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("", c.CreatePurchaseInbound)
	r.GET("", c.ListPurchaseInbounds)
	r.GET("/:id", c.GetPurchaseInbound)
}

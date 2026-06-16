package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterMCPRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("/mcp", c.HandleMCP)
}

package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterAIQueryRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("/ai-query", c.RunAIQuery)
}

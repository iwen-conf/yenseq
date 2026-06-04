package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterLiveSyncRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.GET("/events", c.StreamLiveSync)
}

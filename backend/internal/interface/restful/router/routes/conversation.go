package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterConversationRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	r.POST("", c.CreateConversation)
	r.POST("/:id/messages", c.SendMessage)
	r.POST("/:id/actions/commit", c.CommitConversation)
	r.POST("/:id/actions/cancel", c.CancelConversation)
}

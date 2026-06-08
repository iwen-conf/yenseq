package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAdminConsoleRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	reader := r.Group("/admin-console")
	reader.GET("", c.GetAdminConsoleSettings)
	reader.GET("/ai-settings", c.GetAISettings)
	reader.GET("/onepasskey-settings", c.GetOnePassKeySettings)
	reader.GET("/activation", c.GetNexusActivationStatus)

	writer := r.Group("/admin-console")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.PATCH("", c.UpdateAdminConsoleSettings)
	writer.PATCH("/ai-settings", c.UpdateAISettings)
	writer.POST("/ai-settings/models", c.ListAIModels)
	writer.PATCH("/onepasskey-settings", c.UpdateOnePassKeySettings)
	writer.PATCH("/activation/settings", c.UpdateNexusActivationSettings)
	writer.POST("/activation", c.ActivateNexus)
	writer.POST("/activation/check", c.CheckNexusActivation)
}

package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func registerAuthOnlyRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	RegisterBackupRoutes(r, c)
	RegisterAdminConsoleRoutes(r, c)
}

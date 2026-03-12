package router

import (
	"net/http"

	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"cloudpsi-backend/internal/interfaces/rest/router/routes"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
)

type Manager struct {
	controllers  *controllers.Controllers
	tokenManager *jwt.TokenManager
	engine       *gin.Engine
}

func NewManager(ctrl *controllers.Controllers, tm *jwt.TokenManager, engine *gin.Engine) *Manager {
	var r *gin.Engine
	if engine != nil {
		r = engine
	} else {
		r = gin.New()
		r.RedirectTrailingSlash = false
		r.Use(gin.Recovery(), gin.Logger())
	}
	return &Manager{controllers: ctrl, tokenManager: tm, engine: r}
}

func (rm *Manager) SetupRoutes() *gin.Engine {
	rm.engine.Use(middlewares.CORS())
	rm.engine.Use(middlewares.GetTrustInfo(rm.tokenManager))

	api := rm.engine.Group("/v1")
	routes.RegisterAuthRoutes(api.Group("/auth"), rm.controllers)

	authed := api.Group("")
	authed.Use(middlewares.RequireAuth())
	routes.RegisterConversationRoutes(authed.Group("/conversations"), rm.controllers)
	routes.RegisterPurchaseInboundRoutes(authed.Group("/purchase-inbounds"), rm.controllers)
	routes.RegisterInventoryRoutes(authed, rm.controllers)

	rm.engine.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	rm.engine.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	return rm.engine
}

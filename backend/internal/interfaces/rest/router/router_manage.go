package router

import (
	"net/http"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"cloudpsi-backend/internal/interfaces/rest/router/routes"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
)

type Manager struct {
	controllers  *controllers.Controllers
	tokenManager *jwt.TokenManager
	userRepo     repositories.UserRepository
	engine       *gin.Engine
}

func NewManager(ctrl *controllers.Controllers, tm *jwt.TokenManager, userRepo repositories.UserRepository, engine *gin.Engine) *Manager {
	var r *gin.Engine
	if engine != nil {
		r = engine
	} else {
		r = gin.New()
		r.RedirectTrailingSlash = false
		r.Use(gin.Recovery(), gin.Logger())
	}
	return &Manager{controllers: ctrl, tokenManager: tm, userRepo: userRepo, engine: r}
}

func (rm *Manager) SetupRoutes() *gin.Engine {
	rm.engine.Use(middlewares.CORS())
	rm.engine.Use(middlewares.GetTrustInfo(rm.tokenManager))

	rm.registerAPI("/v1")
	rm.registerAPI("/api/v1")

	rm.engine.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	rm.engine.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	return rm.engine
}

func (rm *Manager) registerAPI(prefix string) {
	api := rm.engine.Group(prefix)
	routes.RegisterAuthRoutes(api.Group("/auth"), rm.controllers)

	authed := api.Group("")
	authed.Use(middlewares.RequireAuth(), middlewares.LoadCurrentUser(rm.userRepo))
	routes.RegisterConversationRoutes(authed.Group("/conversations"), rm.controllers)
	routes.RegisterDashboardRoutes(authed, rm.controllers)
	routes.RegisterMasterDataRoutes(authed, rm.controllers)
	routes.RegisterPurchaseInboundRoutes(authed.Group("/purchase-inbounds"), rm.controllers)
	routes.RegisterPurchaseReturnRoutes(authed.Group("/purchase-returns"), rm.controllers)
	routes.RegisterSalesOutboundRoutes(authed.Group("/sales-outbounds"), rm.controllers)
	routes.RegisterSalesReturnRoutes(authed.Group("/sales-returns"), rm.controllers)
	routes.RegisterStockCountRoutes(authed.Group("/stock-counts"), rm.controllers)
	routes.RegisterStockAdjustRoutes(authed.Group("/stock-adjusts"), rm.controllers)
	routes.RegisterInventoryRoutes(authed, rm.controllers)
	routes.RegisterAuditLogRoutes(authed, rm.controllers)
	routes.RegisterSettlementRoutes(authed.Group("/settlements"), rm.controllers)
	routes.RegisterUserAdminRoutes(authed, rm.controllers)
	routes.RegisterAdminConsoleRoutes(authed, rm.controllers)
}

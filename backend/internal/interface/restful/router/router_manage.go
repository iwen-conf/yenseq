package router

import (
	"net/http"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/interface/restful/router/routes"
	"github.com/gin-gonic/gin"
)

type Manager struct {
	server        *http.Server
	controllers   *controllers.Controllers
	tokenManager  *security.JWTService
	userRepo      repositories.User
	querier       repositories.Querier
	scopeResolver authdomain.ScopeResolver
	authorization authdomain.Contract
}

func NewManager(server *http.Server, ctrl *controllers.Controllers, tm *security.JWTService, userRepo repositories.User, querier repositories.Querier, scopeResolver authdomain.ScopeResolver, authorization authdomain.Contract) *Manager {
	if server == nil {
		server = &http.Server{}
	}
	return &Manager{server: server, controllers: ctrl, tokenManager: tm, userRepo: userRepo, querier: querier, scopeResolver: scopeResolver, authorization: authorization}
}

func (rm *Manager) Setup() *http.Server {
	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery(), gin.Logger())
	engine.Use(middlewares.CORS())
	engine.Use(middlewares.GetTrustInfo(rm.tokenManager))

	rm.registerAPI(engine, "/v1")
	rm.registerAPI(engine, "/api/v1")

	engine.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	engine.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })

	rm.server.Handler = engine
	return rm.server
}

func (rm *Manager) registerAPI(engine *gin.Engine, prefix string) {
	api := engine.Group(prefix)
	routes.RegisterAuthRoutes(api.Group("/auth"), rm.controllers)

	authed := api.Group("")
	authed.Use(middlewares.RequireAuth(), middlewares.LoadCurrentUser(rm.userRepo), middlewares.AuthorizationContext(rm.authorization), middlewares.ScopeMiddleware(rm.scopeResolver))
	routes.RegisterAIQueryRoutes(authed, rm.controllers)
	routes.RegisterLiveSyncRoutes(authed.Group("/sync"), rm.controllers)
	routes.RegisterConversationRoutes(authed.Group("/conversations"), rm.controllers)
	routes.RegisterDashboardRoutes(authed, rm.controllers, rm.querier)
	routes.RegisterBIRoutes(authed, rm.controllers)
	routes.RegisterMasterDataRoutes(authed, rm.controllers, rm.querier)
	routes.RegisterPurchaseInboundRoutes(authed.Group("/purchase-inbounds"), rm.controllers, rm.querier)
	routes.RegisterPurchaseReturnRoutes(authed.Group("/purchase-returns"), rm.controllers, rm.querier)
	routes.RegisterSalesOutboundRoutes(authed.Group("/sales-outbounds"), rm.controllers, rm.querier)
	routes.RegisterSalesReturnRoutes(authed.Group("/sales-returns"), rm.controllers, rm.querier)
	routes.RegisterStockCountRoutes(authed.Group("/stock-counts"), rm.controllers, rm.querier)
	routes.RegisterStockAdjustRoutes(authed.Group("/stock-adjusts"), rm.controllers, rm.querier)
	routes.RegisterInventoryRoutes(authed, rm.controllers, rm.querier)
	routes.RegisterAuditLogRoutes(authed, rm.controllers, rm.querier)
	routes.RegisterSettlementRoutes(authed.Group("/settlements"), rm.controllers, rm.querier)
	routes.RegisterUserAdminRoutes(authed, rm.controllers, rm.querier)
	routes.RegisterBackupRoutes(authed, rm.controllers)
	routes.RegisterAdminConsoleRoutes(authed, rm.controllers)
	routes.RegisterAssetRoutes(authed, rm.controllers)
	routes.RegisterFreightNotificationRoutes(authed, rm.controllers)
	routes.RegisterSupplyChainRoutes(authed, rm.controllers)
}

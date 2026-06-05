// Package routes centralizes REST route registration.
package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

// Config describes the dependencies needed to register one API version group.
type Config struct {
	Base            *gin.RouterGroup
	Controllers     *controllers.Controllers
	AuthMiddlewares []gin.HandlerFunc
	Querier         repositories.Querier
}

// RegisterAll registers all routes for a single API version group.
func RegisterAll(cfg Config) {
	RegisterAuthRoutes(cfg.Base.Group("/auth"), cfg.Controllers)

	authed := cfg.Base.Group("")
	if len(cfg.AuthMiddlewares) > 0 {
		authed.Use(cfg.AuthMiddlewares...)
	}

	RegisterAIQueryRoutes(authed, cfg.Controllers)
	RegisterLiveSyncRoutes(authed.Group("/sync"), cfg.Controllers)
	RegisterConversationRoutes(authed.Group("/conversations"), cfg.Controllers)
	RegisterDashboardRoutes(authed, cfg.Controllers, cfg.Querier)
	RegisterBIRoutes(authed, cfg.Controllers)
	RegisterMasterDataRoutes(authed, cfg.Controllers, cfg.Querier)
	RegisterPurchaseInboundRoutes(authed.Group("/purchase-inbounds"), cfg.Controllers, cfg.Querier)
	RegisterPurchaseReturnRoutes(authed.Group("/purchase-returns"), cfg.Controllers, cfg.Querier)
	RegisterSalesOutboundRoutes(authed.Group("/sales-outbounds"), cfg.Controllers, cfg.Querier)
	RegisterSalesReturnRoutes(authed.Group("/sales-returns"), cfg.Controllers, cfg.Querier)
	RegisterStockCountRoutes(authed.Group("/stock-counts"), cfg.Controllers, cfg.Querier)
	RegisterStockAdjustRoutes(authed.Group("/stock-adjusts"), cfg.Controllers, cfg.Querier)
	RegisterInventoryRoutes(authed, cfg.Controllers, cfg.Querier)
	RegisterAuditLogRoutes(authed, cfg.Controllers, cfg.Querier)
	RegisterSettlementRoutes(authed.Group("/settlements"), cfg.Controllers, cfg.Querier)
	RegisterUserAdminRoutes(authed, cfg.Controllers, cfg.Querier)
	RegisterBackupRoutes(authed, cfg.Controllers)
	RegisterAdminConsoleRoutes(authed, cfg.Controllers)
	RegisterAssetRoutes(authed, cfg.Controllers)
	RegisterFreightNotificationRoutes(authed, cfg.Controllers)
	RegisterSupplyChainRoutes(authed, cfg.Controllers)
}

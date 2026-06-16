package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func registerAuthorizedRoutes(r *gin.RouterGroup, c *controllers.Controllers, querier repositories.Querier, uploadMiddlewares []gin.HandlerFunc) {
	RegisterAIQueryRoutes(r, c)
	RegisterMCPRoutes(r, c)
	RegisterLiveSyncRoutes(r.Group("/sync"), c)
	RegisterConversationRoutes(r.Group("/conversations"), c)
	RegisterDashboardRoutes(r, c, querier)
	RegisterBIRoutes(r, c)
	RegisterMasterDataRoutes(r, c, querier)
	RegisterPurchaseInboundRoutes(r.Group("/purchase-inbounds"), c, querier)
	RegisterPurchaseReturnRoutes(r.Group("/purchase-returns"), c, querier)
	RegisterSalesOutboundRoutes(r.Group("/sales-outbounds"), c, querier)
	RegisterSalesReturnRoutes(r.Group("/sales-returns"), c, querier)
	RegisterStockCountRoutes(r.Group("/stock-counts"), c, querier)
	RegisterStockAdjustRoutes(r.Group("/stock-adjusts"), c, querier)
	RegisterInventoryRoutes(r, c, querier)
	RegisterAuditLogRoutes(r, c, querier)
	RegisterSettlementRoutes(r.Group("/settlements"), c, querier, uploadMiddlewares)
	RegisterUserAdminRoutes(r, c, querier)
	RegisterAssetRoutes(r, c)
	RegisterFreightNotificationRoutes(r, c)
	RegisterSupplyChainRoutes(r, c)
}

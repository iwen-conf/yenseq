package wire

import (
	"cloudpsi-backend/configs"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authService "cloudpsi-backend/internal/usecase/auth"
)

func newControllers(
	cfg *configs.Config,
	services usecaseSet,
	jwtService *security.JWTService,
	oidcManager *authService.Manager,
	wechatMiniProgram authService.WechatCodeExchanger,
	liveSyncBus livesync.Bus,
	scopeResolver authdomain.ScopeResolver,
) *controllers.Controllers {
	return controllers.New(
		services.auth,
		services.activation,
		services.aiQuery,
		services.conversation,
		services.purchaseInbound,
		services.purchaseReturn,
		services.salesOutbound,
		services.salesReturn,
		services.stockCount,
		services.stockAdjust,
		services.asset,
		services.freight,
		services.orderRequest,
		services.orgManagement,
		services.storeTransfer,
		services.stockDamage,
		services.adHocPurchase,
		services.shipment,
		services.workflow,
		services.audit,
		services.settlement,
		services.userAdmin,
		jwtService,
		oidcManager,
		wechatMiniProgram,
		cfg.Freight.OverdueThreshold,
		liveSyncBus,
		services.adminConsole,
		services.dashboard,
		services.bi,
		services.inventory,
		services.masterData,
		services.backup,
		services.settlementAttachment,
		scopeResolver,
		cfg.Miniapp,
		services.mcpSession,
	)
}

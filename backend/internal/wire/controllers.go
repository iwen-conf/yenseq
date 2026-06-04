package wire

import (
	"log"

	"cloudpsi-backend/configs"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	appRouter "cloudpsi-backend/internal/interface/restful/router"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
)

func provideHTTPHandler(
	cfg *configs.Config,
	services usecaseSet,
	tm *jwt.TokenManager,
	oidcManager *authUC.Manager,
	db *gorm.DB,
	repos Repos,
	liveSyncBus livesync.Bus,
) *gin.Engine {
	scopeResolver := sqlite.NewScopeResolver(repos.Users, repos.OrgNodes, repos.Stores, repos.UserMemberships)

	ctrl := controllers.NewControllers(
		services.authSvc,
		services.aiQuerySvc,
		services.convSvc,
		services.piSvc,
		services.prSvc,
		services.soSvc,
		services.srSvc,
		services.scSvc,
		services.saSvc,
		services.assetSvc,
		services.freightSvc,
		services.orderRequestSvc,
		services.storeTransferSvc,
		services.stockDamageSvc,
		services.adHocPurchaseSvc,
		services.shipmentSvc,
		services.workflowEngine,
		services.auditSvc,
		services.settlementSvc,
		services.userAdminSvc,
		tm,
		oidcManager,
		db,
		cfg.Upload.Dir,
		cfg.Backup.Dir,
		cfg.Upload.MaxSizeBytes,
		cfg.Upload.OrphanTTL,
		cfg.Freight.OverdueThreshold,
		liveSyncBus,
		scopeResolver,
		controllers.Repos{
			Users:             repos.Users,
			OrgNodes:          repos.OrgNodes,
			Stores:            repos.Stores,
			UserMemberships:   repos.UserMemberships,
			Warehouses:        repos.Warehouses,
			ProductCategories: repos.ProductCategories,
			Products:          repos.Products,
			Suppliers:         repos.Suppliers,
			Customers:         repos.Customers,
			AssetCategories:   repos.AssetCategories,
			Assets:            repos.Assets,
			AssetEvents:       repos.AssetEvents,
			AssetClaims:       repos.AssetClaims,
			AssetRepairs:      repos.AssetRepairs,
			AssetScraps:       repos.AssetScraps,
			PurchaseInbounds:  repos.PurchaseInbounds,
			StockMovements:    repos.StockMovements,
			OrderRequests:     repos.OrderRequests,
			StoreTransfers:    repos.StoreTransfers,
			StockDamages:      repos.StockDamages,
			AdHocPurchases:    repos.AdHocPurchases,
			Shipments:         repos.Shipments,
			FreightRecords:    repos.FreightRecords,
			NotificationState: repos.NotificationState,
			WorkflowDefs:      repos.WorkflowDefs,
			WorkflowInsts:     repos.WorkflowInsts,
			WorkflowTasks:     repos.WorkflowTasks,
		},
	)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		log.Printf("警告：启动时清理结算凭证目录失败: %v", err)
	}

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery(), gin.Logger())

	rm := appRouter.NewManager(ctrl, tm, repos.Users, scopeResolver, db, engine)
	return rm.SetupRoutes()
}

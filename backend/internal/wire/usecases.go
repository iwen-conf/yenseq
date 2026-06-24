package wire

import (
	"context"

	"cloudpsi-backend/configs"
	domainai "cloudpsi-backend/internal/domain/aiquery"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	mcpsessionmemory "cloudpsi-backend/internal/infrastructure/support/mcpsession/memory"
	"cloudpsi-backend/internal/infrastructure/support/security"
	activationService "cloudpsi-backend/internal/usecase/activation"
	ahpService "cloudpsi-backend/internal/usecase/adhocpurchase"
	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	assetService "cloudpsi-backend/internal/usecase/asset"
	auditService "cloudpsi-backend/internal/usecase/auditlog"
	authService "cloudpsi-backend/internal/usecase/auth"
	backupService "cloudpsi-backend/internal/usecase/backup"
	biService "cloudpsi-backend/internal/usecase/bi"
	convService "cloudpsi-backend/internal/usecase/conversation"
	dashboardService "cloudpsi-backend/internal/usecase/dashboard"
	fnService "cloudpsi-backend/internal/usecase/freightnotification"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	mcpsessionService "cloudpsi-backend/internal/usecase/mcpsession"
	orService "cloudpsi-backend/internal/usecase/orderrequest"
	orgmanagementService "cloudpsi-backend/internal/usecase/orgmanagement"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	setService "cloudpsi-backend/internal/usecase/settlement"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"cloudpsi-backend/internal/usecase/shared"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	sdService "cloudpsi-backend/internal/usecase/stockdamage"
	stService "cloudpsi-backend/internal/usecase/storetransfer"
	useradminService "cloudpsi-backend/internal/usecase/useradmin"
	wechatnotifyService "cloudpsi-backend/internal/usecase/wechatnotify"
	wfService "cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

type usecaseSet struct {
	auth                 authService.Contract
	activation           activationService.Contract
	adminConsole         adminconsoleService.Contract
	dashboard            dashboardService.Contract
	bi                   biService.Contract
	inventory            inventoryService.Contract
	masterData           masterdataService.Contract
	aiQuery              aiqueryService.Contract
	conversation         convService.Contract
	purchaseInbound      piService.Contract
	purchaseReturn       prService.Contract
	salesOutbound        soService.Contract
	salesReturn          srService.Contract
	stockCount           scService.Contract
	stockAdjust          saService.Contract
	asset                assetService.Contract
	freight              fnService.Contract
	orderRequest         orService.Contract
	orgManagement        orgmanagementService.Contract
	storeTransfer        stService.Contract
	stockDamage          sdService.Contract
	adHocPurchase        ahpService.Contract
	shipment             shipService.Contract
	workflow             workflowdomain.Engine
	audit                auditService.Contract
	settlement           setService.Contract
	backup               backupService.Contract
	settlementAttachment setattachmentService.Contract
	userAdmin            useradminService.Contract
	wechatNotify         wechatnotifyService.Contract
	mcpSession           mcpsessionService.Contract
}

func newUsecaseSet(cfg *configs.Config, db *gorm.DB, repos repositorySet, jwtService *security.JWTService, wechatMiniProgram authService.WechatCodeExchanger, cache cacheinfra.Contract, settlementAttachmentStorage storagegateway.Contract) (usecaseSet, error) {
	auth := authService.New(repos.users)
	if srv, ok := auth.(*authService.Service); ok {
		srv.WithTokenIssuer(jwtService)
		srv.WithUserIdentityBindings(repos.userIdentities)
		srv.WithWechatCodeExchanger(wechatMiniProgram)
	}
	guard := domainai.NewVitessSQLGuard(nil)
	aiQuery := aiqueryService.New(repos.querier, nil, guard)
	if srv, ok := aiQuery.(*aiqueryService.Service); ok {
		srv.WithLLMResolver(func(ctx context.Context) (domainai.LLMClient, error) {
			settings, err := shared.LoadAISettings(ctx, repos.querier)
			if err != nil {
				return nil, err
			}
			effective := llmclient.Config{
				Provider: settings.Protocol,
				Endpoint: settings.BaseURL,
				Model:    settings.Model,
				APIKey:   settings.APIKey,
			}
			client, err := llmclient.NewClient(effective, nil)
			if err != nil {
				return nil, aiqueryService.ErrLLMNotConfigured
			}
			return client, nil
		})
	}
	adminConsole := adminconsoleService.New(repos.querier)
	if srv, ok := adminConsole.(*adminconsoleService.Service); ok {
		srv.WithAIModelLister(aiModelLister{})
	}
	dashboard := dashboardService.New(repos.querier, adminConsole)
	bi := biService.New(repos.querier)
	inventory := inventoryService.New(repos.querier, repos.warehouses, repos.stockMovements)
	masterData := masterdataService.New(repos.products, repos.productCategories, repos.suppliers, repos.supplierProducts, repos.customers)
	purchaseInbound := piService.New(repos.querier, repos.txManager, repos.purchaseInbounds, repos.stockMovements)
	purchaseReturn := prService.New(repos.querier, repos.txManager, repos.purchaseInbounds, repos.purchaseReturns, repos.stockMovements)
	salesOutbound := soService.New(repos.querier, repos.txManager, repos.salesOutbounds, repos.stockMovements)
	salesReturn := srService.New(repos.querier, repos.txManager, repos.salesOutbounds, repos.salesReturns, repos.stockMovements)
	stockCount := scService.New(repos.querier, repos.txManager, repos.stockCounts, repos.stockMovements)
	stockAdjust := saService.New(repos.querier, repos.txManager, repos.stockAdjusts, repos.stockMovements)
	asset := assetService.New(repos.querier, repos.txManager, repos.assetCategories, repos.assets, repos.assetEvents, repos.assetClaims, repos.assetRepairs, repos.assetScraps, repos.stores, repos.orgNodes, repos.users, repos.suppliers)
	orderRequest := orService.New(repos.querier, repos.orderRequests, repos.stores, repos.products, purchaseInbound)
	orgManagement := orgmanagementService.New(repos.querier, repos.txManager)
	storeTransfer := stService.New(repos.querier, repos.storeTransfers, repos.stores, repos.products, repos.stockMovements)
	stockDamage := sdService.New(repos.querier, repos.stockDamages, repos.stores, repos.products, repos.stockMovements)
	adHocPurchase := ahpService.New(repos.querier, repos.adHocPurchases, repos.stores, repos.products, repos.stockMovements, purchaseInbound)
	shipment := shipService.New(repos.querier, repos.shipments, repos.orderRequests, repos.storeTransfers, repos.stores, repos.products, repos.stockMovements, purchaseInbound)
	workflow := wfService.New(repos.workflowDefs, repos.workflowInsts, repos.workflowTasks, repos.orgNodes, repos.stores, repos.userMemberships)
	wechatNotify := wechatnotifyService.New(
		cfg.Wechat,
		cfg.Miniapp,
		tokenCacheAdapter{cache: cache},
		repos.users,
		repos.userIdentities,
		repos.orderRequests,
		repos.storeTransfers,
		repos.stockDamages,
		repos.adHocPurchases,
		repos.assetClaims,
		repos.assetRepairs,
		repos.assetScraps,
		repos.workflowTasks,
	)
	freight := fnService.New(
		repos.querier,
		repos.freightRecords,
		repos.notificationState,
		repos.users,
		repos.orderRequests,
		repos.storeTransfers,
		repos.stockDamages,
		repos.assetClaims,
		repos.assetRepairs,
		repos.assetScraps,
		repos.workflowInsts,
		workflow,
		cfg.Freight.OverdueThreshold,
	)
	bindWorkflowUsecases(workflow, shipment, orderRequest, storeTransfer, stockDamage, adHocPurchase, asset, wechatNotify)
	audit := auditService.New(repos.querier)
	settlement := setService.New(repos.querier, repos.txManager, repos.settlements)
	backup, settlementAttachment, err := newBackupUsecases(cfg, db, repos, settlementAttachmentStorage)
	if err != nil {
		return usecaseSet{}, err
	}
	userAdmin := useradminService.New(repos.users)
	if srv, ok := userAdmin.(*useradminService.Service); ok {
		srv.WithQuerier(repos.querier)
		srv.WithTxManager(repos.txManager)
		srv.WithUserIdentityBindings(repos.userIdentities)
		srv.WithStores(repos.stores)
	}
	conversation := convService.New(repos.querier, repos.txManager, purchaseInbound, purchaseReturn, salesOutbound, salesReturn, stockCount, stockAdjust)
	activation := activationService.New(repos.querier, activationService.Config{
		ActivationTimeout: cfg.Nexus.ActivationTimeout,
		HeartbeatInterval: cfg.Nexus.HeartbeatInterval,
	})
	mcpSession := mcpsessionService.New(auth, mcpTokenManager{jwt: jwtService}, mcpsessionmemory.NewStore())

	return usecaseSet{
		auth:                 auth,
		activation:           activation,
		adminConsole:         adminConsole,
		dashboard:            dashboard,
		bi:                   bi,
		inventory:            inventory,
		masterData:           masterData,
		aiQuery:              aiQuery,
		conversation:         conversation,
		purchaseInbound:      purchaseInbound,
		purchaseReturn:       purchaseReturn,
		salesOutbound:        salesOutbound,
		salesReturn:          salesReturn,
		stockCount:           stockCount,
		stockAdjust:          stockAdjust,
		asset:                asset,
		freight:              freight,
		orderRequest:         orderRequest,
		orgManagement:        orgManagement,
		storeTransfer:        storeTransfer,
		stockDamage:          stockDamage,
		adHocPurchase:        adHocPurchase,
		shipment:             shipment,
		workflow:             workflow,
		audit:                audit,
		settlement:           settlement,
		backup:               backup,
		settlementAttachment: settlementAttachment,
		userAdmin:            userAdmin,
		wechatNotify:         wechatNotify,
		mcpSession:           mcpSession,
	}, nil
}

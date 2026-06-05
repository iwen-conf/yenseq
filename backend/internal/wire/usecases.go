package wire

import (
	"context"

	"cloudpsi-backend/configs"
	domainai "cloudpsi-backend/internal/domain/aiquery"
	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	"cloudpsi-backend/internal/infrastructure/support/security"
	ahpService "cloudpsi-backend/internal/usecase/adhocpurchase"
	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	assetService "cloudpsi-backend/internal/usecase/asset"
	auditService "cloudpsi-backend/internal/usecase/auditlog"
	authService "cloudpsi-backend/internal/usecase/auth"
	biService "cloudpsi-backend/internal/usecase/bi"
	convService "cloudpsi-backend/internal/usecase/conversation"
	dashboardService "cloudpsi-backend/internal/usecase/dashboard"
	fnService "cloudpsi-backend/internal/usecase/freightnotification"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	orService "cloudpsi-backend/internal/usecase/orderrequest"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	setService "cloudpsi-backend/internal/usecase/settlement"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	sdService "cloudpsi-backend/internal/usecase/stockdamage"
	stService "cloudpsi-backend/internal/usecase/storetransfer"
	useradminService "cloudpsi-backend/internal/usecase/useradmin"
	wfService "cloudpsi-backend/internal/usecase/workflow"
)

type usecaseSet struct {
	authSvc          authService.Contract
	adminConsoleSvc  adminconsoleService.Contract
	dashboardSvc     dashboardService.Contract
	biSvc            biService.Contract
	inventorySvc     inventoryService.Contract
	masterDataSvc    masterdataService.Contract
	aiQuerySvc       aiqueryService.Contract
	convSvc          convService.Contract
	piSvc            piService.Contract
	prSvc            prService.Contract
	soSvc            soService.Contract
	srSvc            srService.Contract
	scSvc            scService.Contract
	saSvc            saService.Contract
	assetSvc         assetService.Contract
	freightSvc       fnService.Contract
	orderRequestSvc  orService.Contract
	storeTransferSvc stService.Contract
	stockDamageSvc   sdService.Contract
	adHocPurchaseSvc ahpService.Contract
	shipmentSvc      shipService.Contract
	workflowEngine   workflowdomain.Engine
	auditSvc         auditService.Contract
	settlementSvc    setService.Contract
	userAdminSvc     useradminService.Contract
}

func newUsecaseSet(cfg *configs.Config, repos repositorySet, tm *security.JWTService) usecaseSet {
	authSvc := authService.New(repos.users)
	if srv, ok := authSvc.(*authService.Service); ok {
		srv.WithJWTService(tm)
	}
	guard := domainai.NewVitessSQLGuard(nil)
	aiLLM, err := llmclient.NewClient(cfg.AIQuery.LLMConfig(), nil)
	if err != nil {
		aiLLM = nil
	}
	aiQuerySvc := aiqueryService.New(repos.querier, aiLLM, guard)
	adminConsoleSvc := adminconsoleService.New(repos.querier)
	dashboardSvc := dashboardService.New(repos.querier, adminConsoleSvc)
	biSvc := biService.New(repos.querier)
	inventorySvc := inventoryService.New(repos.querier, repos.warehouses, repos.stockMovements)
	masterDataSvc := masterdataService.New(repos.products, repos.productCategories, repos.suppliers, repos.customers)
	piSvc := piService.New(repos.querier, repos.txManager, repos.purchaseInbounds, repos.stockMovements)
	prSvc := prService.New(repos.querier, repos.txManager, repos.purchaseInbounds, repos.purchaseReturns, repos.stockMovements)
	soSvc := soService.New(repos.querier, repos.txManager, repos.salesOutbounds, repos.stockMovements)
	srSvc := srService.New(repos.querier, repos.txManager, repos.salesOutbounds, repos.salesReturns, repos.stockMovements)
	scSvc := scService.New(repos.querier, repos.txManager, repos.stockCounts, repos.stockMovements)
	saSvc := saService.New(repos.querier, repos.txManager, repos.stockAdjusts, repos.stockMovements)
	assetSvc := assetService.New(repos.querier, repos.txManager, repos.assetCategories, repos.assets, repos.assetEvents, repos.assetClaims, repos.assetRepairs, repos.assetScraps, repos.stores, repos.orgNodes, repos.users, repos.suppliers)
	orderRequestSvc := orService.New(repos.querier, repos.orderRequests, repos.stores, repos.products, piSvc)
	storeTransferSvc := stService.New(repos.querier, repos.storeTransfers, repos.stores, repos.products, repos.stockMovements)
	stockDamageSvc := sdService.New(repos.querier, repos.stockDamages, repos.stores, repos.products, repos.stockMovements)
	adHocPurchaseSvc := ahpService.New(repos.querier, repos.adHocPurchases, repos.stores, repos.products, repos.stockMovements, piSvc)
	shipmentSvc := shipService.New(repos.querier, repos.shipments, repos.orderRequests, repos.storeTransfers, repos.stores, repos.products, repos.stockMovements, piSvc)
	workflowEngine := wfService.New(repos.workflowDefs, repos.workflowInsts, repos.workflowTasks, repos.orgNodes, repos.stores, repos.userMemberships)
	freightSvc := fnService.New(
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
		workflowEngine,
		cfg.Freight.OverdueThreshold,
	)
	if srv, ok := workflowEngine.(*wfService.Service); ok {
		srv.WithCallbacks(
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				switch inst.BizType {
				case "order_request":
					return orderRequestSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "store_transfer":
					return storeTransferSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "stock_damage":
					return stockDamageSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "ad_hoc_purchase":
					return adHocPurchaseSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "asset_claim", "asset_repair", "asset_scrap":
					return assetSvc.HandleWorkflowApproved(ctx, inst.BizType, inst.BizID, actorID)
				default:
					return nil
				}
			},
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				switch inst.BizType {
				case "order_request":
					return orderRequestSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "store_transfer":
					return storeTransferSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "stock_damage":
					return stockDamageSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "ad_hoc_purchase":
					return adHocPurchaseSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "asset_claim", "asset_repair", "asset_scrap":
					return assetSvc.HandleWorkflowRejected(ctx, inst.BizType, inst.BizID, actorID)
				default:
					return nil
				}
			},
		)
	}
	if srv, ok := orderRequestSvc.(*orService.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := storeTransferSvc.(*stService.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := stockDamageSvc.(*sdService.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := adHocPurchaseSvc.(*ahpService.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := assetSvc.(*assetService.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	auditSvc := auditService.New(repos.querier)
	settlementSvc := setService.New(repos.querier, repos.txManager, repos.settlements)
	userAdminSvc := useradminService.New(repos.users)
	if srv, ok := userAdminSvc.(*useradminService.Service); ok {
		srv.WithQuerier(repos.querier)
		srv.WithTxManager(repos.txManager)
		srv.WithStores(repos.stores)
	}
	convSvc := convService.New(repos.querier, repos.txManager, piSvc, prSvc, soSvc, srSvc, scSvc, saSvc)

	return usecaseSet{
		authSvc:          authSvc,
		adminConsoleSvc:  adminConsoleSvc,
		dashboardSvc:     dashboardSvc,
		biSvc:            biSvc,
		inventorySvc:     inventorySvc,
		masterDataSvc:    masterDataSvc,
		aiQuerySvc:       aiQuerySvc,
		convSvc:          convSvc,
		piSvc:            piSvc,
		prSvc:            prSvc,
		soSvc:            soSvc,
		srSvc:            srSvc,
		scSvc:            scSvc,
		saSvc:            saSvc,
		assetSvc:         assetSvc,
		freightSvc:       freightSvc,
		orderRequestSvc:  orderRequestSvc,
		storeTransferSvc: storeTransferSvc,
		stockDamageSvc:   stockDamageSvc,
		adHocPurchaseSvc: adHocPurchaseSvc,
		shipmentSvc:      shipmentSvc,
		workflowEngine:   workflowEngine,
		auditSvc:         auditSvc,
		settlementSvc:    settlementSvc,
		userAdminSvc:     userAdminSvc,
	}
}

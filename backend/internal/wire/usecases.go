package wire

import (
	"context"

	"cloudpsi-backend/configs"
	domainai "cloudpsi-backend/internal/domain/aiquery"
	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	"cloudpsi-backend/internal/infrastructure/support/security"
	ahpUC "cloudpsi-backend/internal/usecase/adhocpurchase"
	adminconsoleUC "cloudpsi-backend/internal/usecase/adminconsole"
	aiqueryUC "cloudpsi-backend/internal/usecase/aiquery"
	assetUC "cloudpsi-backend/internal/usecase/asset"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	biUC "cloudpsi-backend/internal/usecase/bi"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	dashboardUC "cloudpsi-backend/internal/usecase/dashboard"
	fnUC "cloudpsi-backend/internal/usecase/freightnotification"
	inventoryUC "cloudpsi-backend/internal/usecase/inventory"
	masterdataUC "cloudpsi-backend/internal/usecase/masterdata"
	orUC "cloudpsi-backend/internal/usecase/orderrequest"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	prUC "cloudpsi-backend/internal/usecase/purchasereturn"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	srUC "cloudpsi-backend/internal/usecase/salesreturn"
	setUC "cloudpsi-backend/internal/usecase/settlement"
	shipUC "cloudpsi-backend/internal/usecase/shipment"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	sdUC "cloudpsi-backend/internal/usecase/stockdamage"
	stUC "cloudpsi-backend/internal/usecase/storetransfer"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	wfUC "cloudpsi-backend/internal/usecase/workflow"
	"gorm.io/gorm"
)

type usecaseSet struct {
	authSvc          authUC.Contract
	adminConsoleSvc  adminconsoleUC.Contract
	dashboardSvc     dashboardUC.Contract
	biSvc            biUC.Contract
	inventorySvc     inventoryUC.Contract
	masterDataSvc    masterdataUC.Contract
	aiQuerySvc       aiqueryUC.Contract
	convSvc          convUC.Contract
	piSvc            piUC.Contract
	prSvc            prUC.Contract
	soSvc            soUC.Contract
	srSvc            srUC.Contract
	scSvc            scUC.Contract
	saSvc            saUC.Contract
	assetSvc         assetUC.Contract
	freightSvc       fnUC.Contract
	orderRequestSvc  orUC.Contract
	storeTransferSvc stUC.Contract
	stockDamageSvc   sdUC.Contract
	adHocPurchaseSvc ahpUC.Contract
	shipmentSvc      shipUC.Contract
	workflowEngine   workflowdomain.Engine
	auditSvc         auditUC.Contract
	settlementSvc    setUC.Contract
	userAdminSvc     useradminUC.Contract
}

func provideUsecases(cfg *configs.Config, db *gorm.DB, repos Repos, tm *security.JWTService) usecaseSet {
	authSvc := authUC.NewService(repos.Users)
	if srv, ok := authSvc.(*authUC.Service); ok {
		srv.WithJWTService(tm)
	}
	guard := domainai.NewVitessSQLGuard(nil)
	aiLLM, err := llmclient.NewClient(cfg.AIQuery.LLMConfig(), nil)
	if err != nil {
		aiLLM = nil
	}
	aiQuerySvc := aiqueryUC.NewService(repos.Querier, aiLLM, guard)
	adminConsoleSvc := adminconsoleUC.NewService(repos.Querier)
	dashboardSvc := dashboardUC.NewService(repos.Querier, adminConsoleSvc)
	biSvc := biUC.NewService(repos.Querier)
	inventorySvc := inventoryUC.NewService(repos.Querier, repos.Warehouses, repos.StockMovements)
	masterDataSvc := masterdataUC.NewService(repos.Products, repos.ProductCategories, repos.Suppliers, repos.Customers)
	piSvc := piUC.NewService(repos.Querier, repos.TxManager, repos.PurchaseInbounds, repos.StockMovements)
	prSvc := prUC.NewService(repos.Querier, repos.TxManager, repos.PurchaseInbounds, repos.PurchaseReturns, repos.StockMovements)
	soSvc := soUC.NewService(repos.Querier, repos.TxManager, repos.SalesOutbounds, repos.StockMovements)
	srSvc := srUC.NewService(repos.Querier, repos.TxManager, repos.SalesOutbounds, repos.SalesReturns, repos.StockMovements)
	scSvc := scUC.NewService(repos.Querier, repos.TxManager, repos.StockCounts, repos.StockMovements)
	saSvc := saUC.NewService(repos.Querier, repos.TxManager, repos.StockAdjusts, repos.StockMovements)
	assetSvc := assetUC.NewService(db, repos.AssetCategories, repos.Assets, repos.AssetEvents, repos.AssetClaims, repos.AssetRepairs, repos.AssetScraps, repos.Stores, repos.OrgNodes, repos.Users, repos.Suppliers)
	orderRequestSvc := orUC.NewService(repos.Querier, repos.OrderRequests, repos.Stores, repos.Products, piSvc)
	storeTransferSvc := stUC.NewService(repos.Querier, repos.StoreTransfers, repos.Stores, repos.Products, repos.StockMovements)
	stockDamageSvc := sdUC.NewService(repos.Querier, repos.StockDamages, repos.Stores, repos.Products, repos.StockMovements)
	adHocPurchaseSvc := ahpUC.NewService(repos.Querier, repos.AdHocPurchases, repos.Stores, repos.Products, repos.StockMovements, piSvc)
	shipmentSvc := shipUC.NewService(repos.Querier, repos.Shipments, repos.OrderRequests, repos.StoreTransfers, repos.Stores, repos.Products, repos.StockMovements, piSvc)
	workflowEngine := wfUC.NewService(repos.WorkflowDefs, repos.WorkflowInsts, repos.WorkflowTasks, repos.OrgNodes, repos.Stores, repos.UserMemberships)
	freightSvc := fnUC.NewService(
		repos.Querier,
		repos.FreightRecords,
		repos.NotificationState,
		repos.Users,
		repos.OrderRequests,
		repos.StoreTransfers,
		repos.StockDamages,
		repos.AssetClaims,
		repos.AssetRepairs,
		repos.AssetScraps,
		repos.WorkflowInsts,
		workflowEngine,
		cfg.Freight.OverdueThreshold,
	)
	if srv, ok := workflowEngine.(*wfUC.Service); ok {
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
	if srv, ok := orderRequestSvc.(*orUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := storeTransferSvc.(*stUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := stockDamageSvc.(*sdUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := adHocPurchaseSvc.(*ahpUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := assetSvc.(*assetUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	auditSvc := auditUC.NewService(repos.Querier)
	settlementSvc := setUC.NewService(repos.Querier, repos.TxManager, repos.Settlements)
	userAdminSvc := useradminUC.NewService(repos.Users)
	if srv, ok := userAdminSvc.(*useradminUC.Service); ok {
		srv.WithQuerier(repos.Querier)
		srv.WithTxManager(repos.TxManager)
		srv.WithStores(repos.Stores)
	}
	convSvc := convUC.NewService(db, piSvc, prSvc, soSvc, srSvc, scSvc, saSvc)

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

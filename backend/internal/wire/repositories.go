package wire

import (
	"cloudpsi-backend/internal/domain/repositories"
	pgrepo "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type repositorySet struct {
	querier           repositories.Querier
	txManager         repositories.TxManager
	users             repositories.User
	userIdentities    repositories.UserIdentityBinding
	orgNodes          repositories.OrgNode
	stores            repositories.Store
	userMemberships   repositories.UserStoreMembership
	warehouses        repositories.Warehouse
	productCategories repositories.ProductCategory
	products          repositories.Product
	suppliers         repositories.Supplier
	supplierProducts  repositories.SupplierProduct
	customers         repositories.Customer
	assetCategories   repositories.AssetCategory
	assets            repositories.Asset
	assetEvents       repositories.AssetEvent
	assetClaims       repositories.AssetClaim
	assetRepairs      repositories.AssetRepair
	assetScraps       repositories.AssetScrap
	purchaseInbounds  repositories.PurchaseInbound
	purchaseReturns   repositories.PurchaseReturn
	salesOutbounds    repositories.SalesOutbound
	salesReturns      repositories.SalesReturn
	stockMovements    repositories.StockMovement
	stockCounts       repositories.StockCount
	stockAdjusts      repositories.StockAdjust
	orderRequests     repositories.OrderRequest
	storeTransfers    repositories.StoreTransfer
	stockDamages      repositories.StockDamage
	adHocPurchases    repositories.AdHocPurchase
	shipments         repositories.Shipment
	freightRecords    repositories.FreightRecord
	notificationState repositories.NotificationState
	settlements       repositories.Settlement
	workflowDefs      repositories.WorkflowDefinition
	workflowInsts     repositories.WorkflowInstance
	workflowTasks     repositories.WorkflowTask
}

func newSQLiteRepositorySet(db *gorm.DB) repositorySet {
	return repositorySet{
		querier:           sqlitepersist.NewGormQuerier(db),
		txManager:         sqlitepersist.NewGormTxManager(db),
		users:             repo.NewUserRepository(db),
		userIdentities:    repo.NewUserIdentityBindingRepository(db),
		orgNodes:          repo.NewOrgNodeRepository(db),
		stores:            repo.NewStoreRepository(db),
		userMemberships:   repo.NewUserStoreMembershipRepository(db),
		warehouses:        repo.NewWarehouseRepository(db),
		productCategories: repo.NewProductCategoryRepository(db),
		products:          repo.NewProductRepository(db),
		suppliers:         repo.NewSupplierRepository(db),
		supplierProducts:  repo.NewSupplierProductRepository(db),
		customers:         repo.NewCustomerRepository(db),
		assetCategories:   repo.NewAssetCategoryRepository(db),
		assets:            repo.NewAssetRepository(db),
		assetEvents:       repo.NewAssetEventRepository(db),
		assetClaims:       repo.NewAssetClaimRepository(db),
		assetRepairs:      repo.NewAssetRepairRepository(db),
		assetScraps:       repo.NewAssetScrapRepository(db),
		purchaseInbounds:  repo.NewPurchaseInboundRepository(db),
		purchaseReturns:   repo.NewPurchaseReturnRepository(db),
		salesOutbounds:    repo.NewSalesOutboundRepository(db),
		salesReturns:      repo.NewSalesReturnRepository(db),
		stockMovements:    repo.NewStockMovementRepository(db),
		stockCounts:       repo.NewStockCountRepository(db),
		stockAdjusts:      repo.NewStockAdjustRepository(db),
		orderRequests:     repo.NewOrderRequestRepository(db),
		storeTransfers:    repo.NewStoreTransferRepository(db),
		stockDamages:      repo.NewStockDamageRepository(db),
		adHocPurchases:    repo.NewAdHocPurchaseRepository(db),
		shipments:         repo.NewShipmentRepository(db),
		freightRecords:    repo.NewFreightRecordRepository(db),
		notificationState: repo.NewNotificationStateRepository(db),
		settlements:       repo.NewSettlementRepository(db),
		workflowDefs:      repo.NewWorkflowDefinitionRepository(db),
		workflowInsts:     repo.NewWorkflowInstanceRepository(db),
		workflowTasks:     repo.NewWorkflowTaskRepository(db),
	}
}

func newRepositorySet(db *gorm.DB, pool *pgxpool.Pool) repositorySet {
	if pool != nil {
		return newPostgresRepositorySet(pool)
	}
	return newSQLiteRepositorySet(db)
}

func newPostgresRepositorySet(pool *pgxpool.Pool) repositorySet {
	return repositorySet{
		querier:           pgrepo.NewPoolQuerier(pool),
		txManager:         pgrepo.NewTxManager(pool),
		users:             pgrepo.NewUserRepository(pool),
		userIdentities:    pgrepo.NewUserIdentityBindingRepository(pool),
		orgNodes:          pgrepo.NewOrgNodeRepository(pool),
		stores:            pgrepo.NewStoreRepository(pool),
		userMemberships:   pgrepo.NewUserStoreMembershipRepository(pool),
		warehouses:        pgrepo.NewWarehouseRepository(pool),
		productCategories: pgrepo.NewProductCategoryRepository(pool),
		products:          pgrepo.NewProductRepository(pool),
		suppliers:         pgrepo.NewSupplierRepository(pool),
		supplierProducts:  pgrepo.NewSupplierProductRepository(pool),
		customers:         pgrepo.NewCustomerRepository(pool),
		assetCategories:   pgrepo.NewAssetCategoryRepository(pool),
		assets:            pgrepo.NewAssetRepository(pool),
		assetEvents:       pgrepo.NewAssetEventRepository(pool),
		assetClaims:       pgrepo.NewAssetClaimRepository(pool),
		assetRepairs:      pgrepo.NewAssetRepairRepository(pool),
		assetScraps:       pgrepo.NewAssetScrapRepository(pool),
		purchaseInbounds:  pgrepo.NewPurchaseInboundRepository(pool),
		purchaseReturns:   pgrepo.NewPurchaseReturnRepository(pool),
		salesOutbounds:    pgrepo.NewSalesOutboundRepository(pool),
		salesReturns:      pgrepo.NewSalesReturnRepository(pool),
		stockMovements:    pgrepo.NewStockMovementRepository(pool),
		stockCounts:       pgrepo.NewStockCountRepository(pool),
		stockAdjusts:      pgrepo.NewStockAdjustRepository(pool),
		orderRequests:     pgrepo.NewOrderRequestRepository(pool),
		storeTransfers:    pgrepo.NewStoreTransferRepository(pool),
		stockDamages:      pgrepo.NewStockDamageRepository(pool),
		adHocPurchases:    pgrepo.NewAdHocPurchaseRepository(pool),
		shipments:         pgrepo.NewShipmentRepository(pool),
		freightRecords:    pgrepo.NewFreightRecordRepository(pool),
		notificationState: pgrepo.NewNotificationStateRepository(pool),
		settlements:       pgrepo.NewSettlementRepository(pool),
		workflowDefs:      pgrepo.NewWorkflowDefinitionRepository(pool),
		workflowInsts:     pgrepo.NewWorkflowInstanceRepository(pool),
		workflowTasks:     pgrepo.NewWorkflowTaskRepository(pool),
	}
}

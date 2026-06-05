package wire

import (
	"cloudpsi-backend/internal/domain/repositories"
	pgrepo "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Repos struct {
	Querier           repositories.Querier
	TxManager         repositories.TxManager
	Users             repositories.User
	OrgNodes          repositories.OrgNode
	Stores            repositories.Store
	UserMemberships   repositories.UserStoreMembership
	Warehouses        repositories.Warehouse
	ProductCategories repositories.ProductCategory
	Products          repositories.Product
	Suppliers         repositories.Supplier
	Customers         repositories.Customer
	AssetCategories   repositories.AssetCategory
	Assets            repositories.Asset
	AssetEvents       repositories.AssetEvent
	AssetClaims       repositories.AssetClaim
	AssetRepairs      repositories.AssetRepair
	AssetScraps       repositories.AssetScrap
	PurchaseInbounds  repositories.PurchaseInbound
	StockMovements    repositories.StockMovement
	OrderRequests     repositories.OrderRequest
	StoreTransfers    repositories.StoreTransfer
	StockDamages      repositories.StockDamage
	AdHocPurchases    repositories.AdHocPurchase
	Shipments         repositories.Shipment
	FreightRecords    repositories.FreightRecord
	NotificationState repositories.NotificationState
	WorkflowDefs      repositories.WorkflowDefinition
	WorkflowInsts     repositories.WorkflowInstance
	WorkflowTasks     repositories.WorkflowTask
}

func ProvideRepositories(db *gorm.DB) Repos {
	return provideRepositories(db, nil)
}

func ProvideRepositoriesWithPostgres(db *gorm.DB, pool *pgxpool.Pool) Repos {
	return provideRepositories(db, pool)
}

func provideRepositories(db *gorm.DB, pool *pgxpool.Pool) Repos {
	if pool != nil {
		return Repos{
			Querier:           pgrepo.NewPoolQuerier(pool),
			TxManager:         pgrepo.NewTxManager(pool),
			Users:             pgrepo.NewUserRepository(pool),
			OrgNodes:          pgrepo.NewOrgNodeRepository(pool),
			Stores:            pgrepo.NewStoreRepository(pool),
			UserMemberships:   pgrepo.NewUserStoreMembershipRepository(pool),
			Warehouses:        pgrepo.NewWarehouseRepository(pool),
			ProductCategories: pgrepo.NewProductCategoryRepository(pool),
			Products:          pgrepo.NewProductRepository(pool),
			Suppliers:         pgrepo.NewSupplierRepository(pool),
			Customers:         pgrepo.NewCustomerRepository(pool),
			AssetCategories:   repo.NewAssetCategoryRepository(db),
			Assets:            repo.NewAssetRepository(db),
			AssetEvents:       repo.NewAssetEventRepository(db),
			AssetClaims:       repo.NewAssetClaimRepository(db),
			AssetRepairs:      repo.NewAssetRepairRepository(db),
			AssetScraps:       repo.NewAssetScrapRepository(db),
			PurchaseInbounds:  pgrepo.NewPurchaseInboundRepository(pool),
			StockMovements:    pgrepo.NewStockMovementRepository(pool),
			OrderRequests:     pgrepo.NewOrderRequestRepository(pool),
			StoreTransfers:    pgrepo.NewStoreTransferRepository(pool),
			StockDamages:      pgrepo.NewStockDamageRepository(pool),
			AdHocPurchases:    pgrepo.NewAdHocPurchaseRepository(pool),
			Shipments:         pgrepo.NewShipmentRepository(pool),
			FreightRecords:    pgrepo.NewFreightRecordRepository(pool),
			NotificationState: pgrepo.NewNotificationStateRepository(pool),
			WorkflowDefs:      repo.NewWorkflowDefinitionRepository(db),
			WorkflowInsts:     repo.NewWorkflowInstanceRepository(db),
			WorkflowTasks:     repo.NewWorkflowTaskRepository(db),
		}
	}
	return Repos{
		Querier:           sqlitepersist.NewGormQuerier(db),
		Users:             repo.NewUserRepository(db),
		OrgNodes:          repo.NewOrgNodeRepository(db),
		Stores:            repo.NewStoreRepository(db),
		UserMemberships:   repo.NewUserStoreMembershipRepository(db),
		Warehouses:        repo.NewWarehouseRepository(db),
		ProductCategories: repo.NewProductCategoryRepository(db),
		Products:          repo.NewProductRepository(db),
		Suppliers:         repo.NewSupplierRepository(db),
		Customers:         repo.NewCustomerRepository(db),
		AssetCategories:   repo.NewAssetCategoryRepository(db),
		Assets:            repo.NewAssetRepository(db),
		AssetEvents:       repo.NewAssetEventRepository(db),
		AssetClaims:       repo.NewAssetClaimRepository(db),
		AssetRepairs:      repo.NewAssetRepairRepository(db),
		AssetScraps:       repo.NewAssetScrapRepository(db),
		PurchaseInbounds:  repo.NewPurchaseInboundRepository(db),
		StockMovements:    repo.NewStockMovementRepository(db),
		OrderRequests:     repo.NewOrderRequestRepository(db),
		StoreTransfers:    repo.NewStoreTransferRepository(db),
		StockDamages:      repo.NewStockDamageRepository(db),
		AdHocPurchases:    repo.NewAdHocPurchaseRepository(db),
		Shipments:         repo.NewShipmentRepository(db),
		FreightRecords:    repo.NewFreightRecordRepository(db),
		NotificationState: repo.NewNotificationStateRepository(db),
		WorkflowDefs:      repo.NewWorkflowDefinitionRepository(db),
		WorkflowInsts:     repo.NewWorkflowInstanceRepository(db),
		WorkflowTasks:     repo.NewWorkflowTaskRepository(db),
	}
}

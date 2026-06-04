package wire

import (
	"cloudpsi-backend/internal/domain/repositories"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"gorm.io/gorm"
)

type Repos struct {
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
	return Repos{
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

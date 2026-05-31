package controllers

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/interfaces/rest/livesync"
	ahpUC "cloudpsi-backend/internal/usecase/adhocpurchase"
	aiqueryUC "cloudpsi-backend/internal/usecase/aiquery"
	assetUC "cloudpsi-backend/internal/usecase/asset"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	fnUC "cloudpsi-backend/internal/usecase/freightnotification"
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
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
	"time"
)

type Controllers struct {
	authService             authUC.Contract
	aiQueryService          aiqueryUC.Contract
	convService             convUC.Contract
	piService               piUC.Contract
	prService               prUC.Contract
	soService               soUC.Contract
	srService               srUC.Contract
	scService               scUC.Contract
	saService               saUC.Contract
	assetService            assetUC.Contract
	freightService          fnUC.Contract
	orderRequestSvc         orUC.Contract
	storeTransferSvc        stUC.Contract
	stockDamageSvc          sdUC.Contract
	adHocPurchaseSvc        ahpUC.Contract
	shipmentSvc             shipUC.Contract
	workflowEngine          workflowdomain.Engine
	auditService            auditUC.Contract
	settlementService       setUC.Contract
	userAdminService        useradminUC.Contract
	tokenManager            *jwt.TokenManager
	oidcManager             *authUC.Manager
	db                      *gorm.DB
	uploadDir               string
	uploadMaxBytes          int64
	uploadOrphanTTL         time.Duration
	freightOverdueThreshold time.Duration
	liveSyncHub             livesync.Bus
	scopeResolver           authdomain.ScopeResolver
	repos                   Repos
}

type Repos struct {
	Users             repositories.UserRepository
	OrgNodes          repositories.OrgNodeRepository
	Stores            repositories.StoreRepository
	UserMemberships   repositories.UserStoreMembershipRepository
	Warehouses        repositories.WarehouseRepository
	ProductCategories repositories.ProductCategoryRepository
	Products          repositories.ProductRepository
	Suppliers         repositories.SupplierRepository
	Customers         repositories.CustomerRepository
	AssetCategories   repositories.AssetCategoryRepository
	Assets            repositories.AssetRepository
	AssetEvents       repositories.AssetEventRepository
	AssetClaims       repositories.AssetClaimRepository
	AssetRepairs      repositories.AssetRepairRepository
	AssetScraps       repositories.AssetScrapRepository
	PurchaseInbounds  repositories.PurchaseInboundRepository
	StockMovements    repositories.StockMovementRepository
	OrderRequests     repositories.OrderRequestRepository
	StoreTransfers    repositories.StoreTransferRepository
	StockDamages      repositories.StockDamageRepository
	AdHocPurchases    repositories.AdHocPurchaseRepository
	Shipments         repositories.ShipmentRepository
	FreightRecords    repositories.FreightRecordRepository
	NotificationState repositories.NotificationStateRepository
	WorkflowDefs      repositories.WorkflowDefinitionRepository
	WorkflowInsts     repositories.WorkflowInstanceRepository
	WorkflowTasks     repositories.WorkflowTaskRepository
}

func NewControllers(
	authSvc authUC.Contract,
	aiQuerySvc aiqueryUC.Contract,
	convSvc convUC.Contract,
	piSvc piUC.Contract,
	prSvc prUC.Contract,
	soSvc soUC.Contract,
	srSvc srUC.Contract,
	scSvc scUC.Contract,
	saSvc saUC.Contract,
	assetSvc assetUC.Contract,
	freightSvc fnUC.Contract,
	orderRequestSvc orUC.Contract,
	storeTransferSvc stUC.Contract,
	stockDamageSvc sdUC.Contract,
	adHocPurchaseSvc ahpUC.Contract,
	shipmentSvc shipUC.Contract,
	workflowEngine workflowdomain.Engine,
	auditSvc auditUC.Contract,
	settlementSvc setUC.Contract,
	userAdminSvc useradminUC.Contract,
	tm *jwt.TokenManager,
	oidcManager *authUC.Manager,
	db *gorm.DB,
	uploadDir string,
	uploadMaxBytes int64,
	uploadOrphanTTL time.Duration,
	freightOverdueThreshold time.Duration,
	liveSyncHub livesync.Bus,
	scopeResolver authdomain.ScopeResolver,
	repos Repos,
) *Controllers {
	return &Controllers{
		authService:             authSvc,
		aiQueryService:          aiQuerySvc,
		convService:             convSvc,
		piService:               piSvc,
		prService:               prSvc,
		soService:               soSvc,
		srService:               srSvc,
		scService:               scSvc,
		saService:               saSvc,
		assetService:            assetSvc,
		freightService:          freightSvc,
		orderRequestSvc:         orderRequestSvc,
		storeTransferSvc:        storeTransferSvc,
		stockDamageSvc:          stockDamageSvc,
		adHocPurchaseSvc:        adHocPurchaseSvc,
		shipmentSvc:             shipmentSvc,
		workflowEngine:          workflowEngine,
		auditService:            auditSvc,
		settlementService:       settlementSvc,
		userAdminService:        userAdminSvc,
		tokenManager:            tm,
		oidcManager:             oidcManager,
		db:                      db,
		uploadDir:               uploadDir,
		uploadMaxBytes:          uploadMaxBytes,
		uploadOrphanTTL:         uploadOrphanTTL,
		freightOverdueThreshold: freightOverdueThreshold,
		liveSyncHub:             liveSyncHub,
		scopeResolver:           scopeResolver,
		repos:                   repos,
	}
}

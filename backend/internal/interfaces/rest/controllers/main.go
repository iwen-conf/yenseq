package controllers

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interfaces/rest/livesync"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	prUC "cloudpsi-backend/internal/usecase/purchasereturn"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	srUC "cloudpsi-backend/internal/usecase/salesreturn"
	setUC "cloudpsi-backend/internal/usecase/settlement"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
	"time"
)

type Controllers struct {
	authService       authUC.Contract
	convService       convUC.Contract
	piService         piUC.Contract
	prService         prUC.Contract
	soService         soUC.Contract
	srService         srUC.Contract
	scService         scUC.Contract
	saService         saUC.Contract
	auditService      auditUC.Contract
	settlementService setUC.Contract
	userAdminService  useradminUC.Contract
	tokenManager      *jwt.TokenManager
	oidcManager       *authUC.Manager
	db                *gorm.DB
	uploadDir         string
	uploadMaxBytes    int64
	uploadOrphanTTL   time.Duration
	liveSyncHub       livesync.Bus
	repos             Repos
}

type Repos struct {
	Users            repositories.UserRepository
	Warehouses       repositories.WarehouseRepository
	Products         repositories.ProductRepository
	Suppliers        repositories.SupplierRepository
	Customers        repositories.CustomerRepository
	PurchaseInbounds repositories.PurchaseInboundRepository
	StockMovements   repositories.StockMovementRepository
}

func NewControllers(
	authSvc authUC.Contract,
	convSvc convUC.Contract,
	piSvc piUC.Contract,
	prSvc prUC.Contract,
	soSvc soUC.Contract,
	srSvc srUC.Contract,
	scSvc scUC.Contract,
	saSvc saUC.Contract,
	auditSvc auditUC.Contract,
	settlementSvc setUC.Contract,
	userAdminSvc useradminUC.Contract,
	tm *jwt.TokenManager,
	oidcManager *authUC.Manager,
	db *gorm.DB,
	uploadDir string,
	uploadMaxBytes int64,
	uploadOrphanTTL time.Duration,
	liveSyncHub livesync.Bus,
	repos Repos,
) *Controllers {
	return &Controllers{
		authService:       authSvc,
		convService:       convSvc,
		piService:         piSvc,
		prService:         prSvc,
		soService:         soSvc,
		srService:         srSvc,
		scService:         scSvc,
		saService:         saSvc,
		auditService:      auditSvc,
		settlementService: settlementSvc,
		userAdminService:  userAdminSvc,
		tokenManager:      tm,
		oidcManager:       oidcManager,
		db:                db,
		uploadDir:         uploadDir,
		uploadMaxBytes:    uploadMaxBytes,
		uploadOrphanTTL:   uploadOrphanTTL,
		liveSyncHub:       liveSyncHub,
		repos:             repos,
	}
}

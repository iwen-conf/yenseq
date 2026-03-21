package controllers

import (
	"cloudpsi-backend/internal/domain/repositories"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	setUC "cloudpsi-backend/internal/usecase/settlement"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
)

type Controllers struct {
	authService       authUC.Contract
	convService       convUC.Contract
	piService         piUC.Contract
	soService         soUC.Contract
	scService         scUC.Contract
	saService         saUC.Contract
	auditService      auditUC.Contract
	settlementService setUC.Contract
	userAdminService  useradminUC.Contract
	tokenManager      *jwt.TokenManager
	oidcManager       *authUC.Manager
	db                *gorm.DB
	repos             Repos
}

type Repos struct {
	Users            repositories.UserRepository
	Warehouses       repositories.WarehouseRepository
	Products         repositories.ProductRepository
	Suppliers        repositories.SupplierRepository
	PurchaseInbounds repositories.PurchaseInboundRepository
	StockMovements   repositories.StockMovementRepository
}

func NewControllers(
	authSvc authUC.Contract,
	convSvc convUC.Contract,
	piSvc piUC.Contract,
	soSvc soUC.Contract,
	scSvc scUC.Contract,
	saSvc saUC.Contract,
	auditSvc auditUC.Contract,
	settlementSvc setUC.Contract,
	userAdminSvc useradminUC.Contract,
	tm *jwt.TokenManager,
	oidcManager *authUC.Manager,
	db *gorm.DB,
	repos Repos,
) *Controllers {
	return &Controllers{
		authService:       authSvc,
		convService:       convSvc,
		piService:         piSvc,
		soService:         soSvc,
		scService:         scSvc,
		saService:         saSvc,
		auditService:      auditSvc,
		settlementService: settlementSvc,
		userAdminService:  userAdminSvc,
		tokenManager:      tm,
		oidcManager:       oidcManager,
		db:                db,
		repos:             repos,
	}
}

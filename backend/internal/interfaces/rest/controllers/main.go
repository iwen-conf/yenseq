package controllers

import (
	"cloudpsi-backend/internal/domain/repositories"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
)

type Controllers struct {
	authService  authUC.Contract
	convService  convUC.Contract
	piService    piUC.Contract
	tokenManager *jwt.TokenManager
	db           *gorm.DB
	repos        Repos
}

type Repos struct {
	Users            repositories.UserRepository
	Warehouses       repositories.WarehouseRepository
	Products         repositories.ProductRepository
	Suppliers        repositories.SupplierRepository
	PurchaseInbounds repositories.PurchaseInboundRepository
	StockMovements   repositories.StockMovementRepository
}

func NewControllers(authSvc authUC.Contract, convSvc convUC.Contract, piSvc piUC.Contract, tm *jwt.TokenManager, db *gorm.DB, repos Repos) *Controllers {
	return &Controllers{authService: authSvc, convService: convSvc, piService: piSvc, tokenManager: tm, db: db, repos: repos}
}

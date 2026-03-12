package controllers

import (
	"cloudpsi-backend/internal/domain/repositories"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"gorm.io/gorm"
)

type Controllers struct {
	authService  authUC.Contract
	convService  convUC.Contract
	tokenManager *jwt.TokenManager
	db           *gorm.DB
	repos        Repos
}

type Repos struct {
	Users repositories.UserRepository
}

func NewControllers(authSvc authUC.Contract, convSvc convUC.Contract, tm *jwt.TokenManager, db *gorm.DB, repos Repos) *Controllers {
	return &Controllers{authService: authSvc, convService: convSvc, tokenManager: tm, db: db, repos: repos}
}

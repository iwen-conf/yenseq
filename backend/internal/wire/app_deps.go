package wire

import (
	"context"
	"net/http"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	authorization "cloudpsi-backend/internal/infrastructure/support/authorization"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	appRouter "cloudpsi-backend/internal/interface/restful/router"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type applicationDeps struct {
	runBootstrap                   func(*configs.Config) error
	loadConfig                     func() *configs.Config
	newDB                          func(*configs.Config) (*gorm.DB, error)
	newLogger                      func() (loggerinfra.Contract, error)
	connectPostgres                func(context.Context, *configs.Config) (*pgxpool.Pool, error)
	applyPostgresMigrations        func(context.Context, *pgxpool.Pool) error
	newSettlementAttachmentStorage func(*configs.Config) (storagegateway.Contract, error)
	newJWT                         func(*configs.Config) (*security.JWTService, error)
	newOIDC                        func(context.Context, *configs.Config) (*authService.Manager, error)
	newWechatMiniProgram           func(*configs.Config) authService.WechatCodeExchanger
	newRepositorySet               func(*gorm.DB, *pgxpool.Pool) repositorySet
	newUsecaseSet                  func(*configs.Config, *gorm.DB, repositorySet, *security.JWTService, authService.WechatCodeExchanger, cacheinfra.Contract, storagegateway.Contract) (usecaseSet, error)
	newAuthz                       func(repositories.Querier) (authdomain.Contract, error)
	seedPolicies                   func(context.Context, authdomain.Contract) error
	newCache                       func(configs.CacheConfig) (cacheinfra.Contract, func() error, error)
	newLiveSyncBus                 func() livesync.Bus
	seedSupplyChain                func(context.Context, bootstrap.SupplyChainSeedRepos) error
	backfillLegacyData             func(context.Context, repositories.Querier) error
	newManager                     func(*http.Server, *controllers.Controllers, *security.JWTService, repositories.User, repositories.Querier, authdomain.ScopeResolver, authdomain.Contract, int64) managerSetup
}

func defaultApplicationDeps() applicationDeps {
	return applicationDeps{
		runBootstrap:                   bootstrap.Run,
		loadConfig:                     configs.Load,
		newDB:                          newDB,
		newLogger:                      newLogger,
		connectPostgres:                connectPostgres,
		applyPostgresMigrations:        applyPostgresMigrations,
		newSettlementAttachmentStorage: newSettlementAttachmentStorage,
		newJWT:                         newJWT,
		newOIDC:                        newOIDC,
		newWechatMiniProgram:           newWechatMiniProgram,
		newRepositorySet:               newRepositorySet,
		newUsecaseSet:                  newUsecaseSet,
		newAuthz:                       authorization.NewService,
		seedPolicies:                   authorization.SeedDefaultPolicies,
		newCache:                       newCacheService,
		newLiveSyncBus:                 newLiveSyncBus,
		seedSupplyChain:                bootstrap.SeedSupplyChainData,
		backfillLegacyData:             bootstrap.BackfillLegacyData,
		newManager: func(server *http.Server, ctrl *controllers.Controllers, jwtService *security.JWTService, userRepo repositories.User, querier repositories.Querier, scopeResolver authdomain.ScopeResolver, authorization authdomain.Contract, uploadMaxBytes int64) managerSetup {
			return appRouter.NewManager(server, ctrl, jwtService, userRepo, querier, scopeResolver, authorization, uploadMaxBytes)
		},
	}
}

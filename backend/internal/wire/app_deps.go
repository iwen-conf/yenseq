package wire

import (
	"context"
	"net/http"
	"strings"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	authorization "cloudpsi-backend/internal/infrastructure/support/authorization"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	cachememory "cloudpsi-backend/internal/infrastructure/support/cache/memory"
	cacheredis "cloudpsi-backend/internal/infrastructure/support/cache/redis"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	appRouter "cloudpsi-backend/internal/interface/restful/router"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type managerSetup interface {
	Setup() *http.Server
}

type applicationDeps struct {
	loadConfig                func() *configs.Config
	newDB                     func(*configs.Config) (*gorm.DB, error)
	newLogger                 func() (loggerinfra.Contract, error)
	newPostgresPool           func(context.Context, *configs.Config) (*pgxpool.Pool, error)
	newJWTService             func(*configs.Config) *security.JWTService
	newOIDCManager            func(context.Context, *configs.Config) (*authService.Manager, error)
	newRepositorySet          func(*gorm.DB, *pgxpool.Pool) repositorySet
	newUsecaseSet             func(*configs.Config, repositorySet, *security.JWTService) usecaseSet
	newAuthorization          func(repositories.Querier) (authdomain.Contract, error)
	seedAuthorizationPolicies func(context.Context, authdomain.Contract) error
	newCache                  func(configs.CacheConfig) (cacheinfra.Contract, func() error, error)
	newLiveSyncBus            func() livesync.Bus
	seedSupplyChainData       func(context.Context, bootstrap.SupplyChainSeedRepos) error
	newManager                func(*http.Server, *controllers.Controllers, *security.JWTService, repositories.User, repositories.Querier, authdomain.ScopeResolver, authdomain.Contract) managerSetup
}

func defaultApplicationDeps() applicationDeps {
	return applicationDeps{
		loadConfig:                configs.Load,
		newDB:                     newDB,
		newLogger:                 newLogger,
		newPostgresPool:           newPostgresPool,
		newJWTService:             newJWTService,
		newOIDCManager:            newOIDCManager,
		newRepositorySet:          newRepositorySet,
		newUsecaseSet:             newUsecaseSet,
		newAuthorization:          authorization.NewService,
		seedAuthorizationPolicies: authorization.SeedDefaultPolicies,
		newCache:                  newCacheService,
		newLiveSyncBus:            newLiveSyncBus,
		seedSupplyChainData:       bootstrap.SeedSupplyChainData,
		newManager: func(server *http.Server, ctrl *controllers.Controllers, tm *security.JWTService, userRepo repositories.User, querier repositories.Querier, scopeResolver authdomain.ScopeResolver, authorization authdomain.Contract) managerSetup {
			return appRouter.NewManager(server, ctrl, tm, userRepo, querier, scopeResolver, authorization)
		},
	}
}

func newCacheService(cfg configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
	defaultTTL := time.Duration(cfg.DefaultTTLSeconds) * time.Second
	namespace := strings.TrimSpace(cfg.Namespace)
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		service, err := cacheinfra.NewService(cachememory.NewEngine(time.Second), namespace, defaultTTL)
		if err != nil {
			return nil, nil, err
		}
		return service, service.Close, nil
	}
	engine := cacheredis.NewEngineFromConfig(cfg)
	service, err := cacheinfra.NewService(engine, namespace, defaultTTL)
	if err != nil {
		return nil, nil, err
	}
	return service, service.Close, nil
}

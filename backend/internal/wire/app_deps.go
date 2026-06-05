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
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type applicationDeps struct {
	loadConfig                func() *configs.Config
	provideDB                 func(*configs.Config) (*gorm.DB, error)
	provideLogger             func() (loggerinfra.Contract, error)
	providePostgresPool       func(context.Context, *configs.Config) (*pgxpool.Pool, error)
	provideJWTService         func(*configs.Config) *security.JWTService
	provideOIDCManager        func(context.Context, *configs.Config) (*authUC.Manager, error)
	provideRepositories       func(*gorm.DB, *pgxpool.Pool) Repos
	provideUsecases           func(*configs.Config, *gorm.DB, Repos, *security.JWTService) usecaseSet
	provideAuthorization      func(repositories.Querier) (authdomain.Contract, error)
	seedAuthorizationPolicies func(context.Context, authdomain.Contract) error
	provideCache              func(configs.CacheConfig) (cacheinfra.Contract, func() error, error)
	provideLiveSyncBus        func() livesync.Bus
	seedSupplyChainData       func(context.Context, bootstrap.SupplyChainSeedRepos) error
	provideHTTPServer         func(*http.Server, *configs.Config, usecaseSet, *security.JWTService, *authUC.Manager, *gorm.DB, Repos, livesync.Bus, authdomain.Contract) *http.Server
}

func defaultApplicationDeps() applicationDeps {
	return applicationDeps{
		loadConfig:                configs.Load,
		provideDB:                 ProvideDB,
		provideLogger:             ProvideLogger,
		providePostgresPool:       ProvidePostgresPool,
		provideJWTService:         ProvideJWTService,
		provideOIDCManager:        ProvideOIDCManager,
		provideRepositories:       ProvideRepositoriesWithPostgres,
		provideUsecases:           provideUsecases,
		provideAuthorization:      authorization.NewService,
		seedAuthorizationPolicies: authorization.SeedDefaultPolicies,
		provideCache:              newCacheService,
		provideLiveSyncBus:        ProvideLiveSyncBus,
		seedSupplyChainData:       bootstrap.SeedSupplyChainData,
		provideHTTPServer:         provideHTTPServer,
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

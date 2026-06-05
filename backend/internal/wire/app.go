package wire

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	authdomain "cloudpsi-backend/internal/domain/auth"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Application struct {
	Config      *configs.Config
	DB          *gorm.DB
	Token       *security.JWTService
	OIDCManager *authService.Manager

	LiveSyncBus   livesync.Bus
	Logger        loggerinfra.Contract
	Authorization authdomain.Contract
	Cache         cacheinfra.Contract
	Postgres      *pgxpool.Pool
	closeCache    func() error

	Server *http.Server
}

func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, error) {
	return newApplicationWithDeps(ctx, cfg, defaultApplicationDeps())
}

func newApplicationWithDeps(ctx context.Context, cfg *configs.Config, deps applicationDeps) (*Application, error) {
	if cfg == nil {
		cfg = deps.loadConfig()
	}
	db, err := deps.newDB(cfg)
	if err != nil {
		return nil, err
	}
	appLogger, err := deps.newLogger()
	if err != nil {
		return nil, err
	}
	pgPool, err := deps.newPostgresPool(ctx, cfg)
	if err != nil {
		return nil, err
	}
	tm := deps.newJWTService(cfg)
	oidcManager, err := deps.newOIDCManager(ctx, cfg)
	if err != nil {
		return nil, err
	}
	repos := deps.newRepositorySet(db, pgPool)
	authz, err := deps.newAuthorization(repos.querier)
	if err != nil {
		return nil, err
	}
	if err := deps.seedAuthorizationPolicies(ctx, authz); err != nil {
		return nil, err
	}
	cacheSvc, closeCache, err := deps.newCache(cfg.Cache)
	if err != nil {
		return nil, err
	}
	services := deps.newUsecaseSet(cfg, repos, tm)
	liveSyncBus := deps.newLiveSyncBus()
	if err := deps.seedSupplyChainData(ctx, supplyChainSeedRepos(repos)); err != nil {
		log.Printf("警告：供应链 seed 失败: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		ReadHeaderTimeout: 10 * time.Second,
	}
	scopeResolver := newScopeResolver(repos)
	ctrl := newControllers(cfg, services, tm, oidcManager, db, repos, liveSyncBus, scopeResolver)
	manager := deps.newManager(srv, ctrl, tm, repos.users, repos.querier, scopeResolver, authz)
	srv = manager.Setup()

	return &Application{
		Config:        cfg,
		DB:            db,
		Token:         tm,
		OIDCManager:   oidcManager,
		LiveSyncBus:   liveSyncBus,
		Logger:        appLogger,
		Authorization: authz,
		Cache:         cacheSvc,
		Postgres:      pgPool,
		closeCache:    closeCache,
		Server:        srv,
	}, nil
}

func supplyChainSeedRepos(repos repositorySet) bootstrap.SupplyChainSeedRepos {
	return bootstrap.SupplyChainSeedRepos{
		WorkflowDefs:    repos.workflowDefs,
		Warehouses:      repos.warehouses,
		Products:        repos.products,
		OrgNodes:        repos.orgNodes,
		Stores:          repos.stores,
		Users:           repos.users,
		UserMemberships: repos.userMemberships,
	}
}

func (a *Application) Start() error {
	log.Printf("HTTP 服务启动，监听 %s", a.Server.Addr)
	if err := a.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (a *Application) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result error
	if err := a.Server.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		result = err
	}
	if a.DB != nil {
		sqlDB, err := a.DB.DB()
		if err != nil {
			if result == nil {
				result = err
			}
		} else if err := sqlDB.Close(); err != nil && result == nil {
			result = err
		}
	}
	if a.Logger != nil {
		_ = a.Logger.Sync()
	}
	if a.Postgres != nil {
		postgres.Close(a.Postgres)
	}
	if a.closeCache != nil {
		if err := a.closeCache(); err != nil && result == nil {
			result = err
		}
	}
	return result
}

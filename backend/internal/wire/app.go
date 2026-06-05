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
	"cloudpsi-backend/internal/domain/repositories"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Application struct {
	Config      *configs.Config
	DB          *gorm.DB
	Token       *security.JWTService
	OIDCManager *authUC.Manager

	Users         repositories.User
	Repos         Repos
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
	db, err := deps.provideDB(cfg)
	if err != nil {
		return nil, err
	}
	appLogger, err := deps.provideLogger()
	if err != nil {
		return nil, err
	}
	pgPool, err := deps.providePostgresPool(ctx, cfg)
	if err != nil {
		return nil, err
	}
	tm := deps.provideJWTService(cfg)
	oidcManager, err := deps.provideOIDCManager(ctx, cfg)
	if err != nil {
		return nil, err
	}
	repos := deps.provideRepositories(db, pgPool)
	authz, err := deps.provideAuthorization(repos.Querier)
	if err != nil {
		return nil, err
	}
	if err := deps.seedAuthorizationPolicies(ctx, authz); err != nil {
		return nil, err
	}
	cacheSvc, closeCache, err := deps.provideCache(cfg.Cache)
	if err != nil {
		return nil, err
	}
	services := deps.provideUsecases(cfg, db, repos, tm)
	liveSyncBus := deps.provideLiveSyncBus()
	if err := deps.seedSupplyChainData(ctx, supplyChainSeedRepos(repos)); err != nil {
		log.Printf("警告：供应链 seed 失败: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		ReadHeaderTimeout: 10 * time.Second,
	}
	srv = deps.provideHTTPServer(
		srv,
		cfg,
		services,
		tm,
		oidcManager,
		db,
		repos,
		liveSyncBus,
		authz,
	)

	return &Application{
		Config:        cfg,
		DB:            db,
		Token:         tm,
		OIDCManager:   oidcManager,
		Users:         repos.Users,
		Repos:         repos,
		LiveSyncBus:   liveSyncBus,
		Logger:        appLogger,
		Authorization: authz,
		Cache:         cacheSvc,
		Postgres:      pgPool,
		closeCache:    closeCache,
		Server:        srv,
	}, nil
}

func supplyChainSeedRepos(repos Repos) bootstrap.SupplyChainSeedRepos {
	return bootstrap.SupplyChainSeedRepos{
		WorkflowDefs:    repos.WorkflowDefs,
		Warehouses:      repos.Warehouses,
		Products:        repos.Products,
		OrgNodes:        repos.OrgNodes,
		Stores:          repos.Stores,
		Users:           repos.Users,
		UserMemberships: repos.UserMemberships,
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

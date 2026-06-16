package wire

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"cloudpsi-backend/configs"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Application struct {
	Config   *configs.Config
	Server   *http.Server
	Database *pgxpool.Pool

	sqlite         *gorm.DB
	closeResources func() error
}

type managerSetup interface {
	Setup() *http.Server
}

func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, error) {
	return newApplicationWithDeps(ctx, cfg, defaultApplicationDeps())
}

func newApplicationWithDeps(ctx context.Context, cfg *configs.Config, deps applicationDeps) (*Application, error) {
	if cfg == nil {
		cfg = deps.loadConfig()
	}
	var startupClosers []func() error
	startupSucceeded := false
	defer func() {
		if !startupSucceeded {
			_ = combineClosers(startupClosers...)()
		}
	}()

	if err := deps.runBootstrap(cfg); err != nil {
		return nil, fmt.Errorf("bootstrap failed: %w", err)
	}
	var db *gorm.DB
	if !cfg.Database.PostgresEnabled() {
		var err error
		db, err = deps.newDB(cfg)
		if err != nil {
			return nil, fmt.Errorf("init sqlite database failed: %w", err)
		}
		startupClosers = append(startupClosers, func() error { return closeDatabase(db) })
	}

	appLogger, err := deps.newLogger()
	if err != nil {
		return nil, fmt.Errorf("init logger failed: %w", err)
	}
	startupClosers = append(startupClosers, closeLogger(appLogger))

	pgPool, err := deps.connectPostgres(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres failed: %w", err)
	}
	startupClosers = append(startupClosers, closePostgres(pgPool))
	if err := deps.applyPostgresMigrations(ctx, pgPool); err != nil {
		return nil, fmt.Errorf("apply postgres migrations failed: %w", err)
	}

	jwtService, err := deps.newJWT(cfg)
	if err != nil {
		return nil, fmt.Errorf("init jwt service failed: %w", err)
	}
	oidcManager, err := deps.newOIDC(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init oidc manager failed: %w", err)
	}
	wechatMiniProgram := deps.newWechatMiniProgram(cfg)
	repos := deps.newRepositorySet(db, pgPool)
	authz, err := deps.newAuthz(repos.querier)
	if err != nil {
		return nil, fmt.Errorf("init authorization service failed: %w", err)
	}
	if err := deps.seedPolicies(ctx, authz); err != nil {
		return nil, fmt.Errorf("seed authorization policies failed: %w", err)
	}
	cacheService, closeCache, err := deps.newCache(cfg.Cache)
	if err != nil {
		return nil, fmt.Errorf("init cache service failed: %w", err)
	}
	startupClosers = append(startupClosers, closeCache)

	settlementAttachmentStorage, err := deps.newSettlementAttachmentStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("init settlement attachment storage failed: %w", err)
	}

	services, err := deps.newUsecaseSet(cfg, db, repos, jwtService, wechatMiniProgram, cacheService, settlementAttachmentStorage)
	if err != nil {
		return nil, fmt.Errorf("init usecases failed: %w", err)
	}
	liveSyncBus := deps.newLiveSyncBus()
	if err := seedRuntimeData(ctx, deps, repos); err != nil {
		return nil, fmt.Errorf("seed runtime data failed: %w", err)
	}
	if err := deps.backfillLegacyData(ctx, repos.querier); err != nil {
		return nil, fmt.Errorf("backfill legacy data failed: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		ReadHeaderTimeout: 10 * time.Second,
	}
	scopeResolver := newScopeResolver(repos)
	ctrl := newControllers(cfg, services, jwtService, oidcManager, wechatMiniProgram, liveSyncBus, scopeResolver)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		return nil, fmt.Errorf("sweep settlement attachment storage failed: %w", err)
	}
	manager := deps.newManager(srv, ctrl, jwtService, repos.users, repos.querier, scopeResolver, authz, cfg.Upload.MaxSizeBytes)
	srv = manager.Setup()

	startupSucceeded = true
	return &Application{
		Config:   cfg,
		Server:   srv,
		Database: pgPool,
		sqlite:   db,
		closeResources: combineClosers(
			closeLogger(appLogger),
			closePostgres(pgPool),
			closeCache,
		),
	}, nil
}

func (a *Application) Start() error {
	log.Printf("HTTP 服务启动，监听 %s", a.Server.Addr)
	if err := a.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server start failed: %w", err)
	}
	return nil
}

func (a *Application) HealthCheck(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if a.Database != nil {
		if err := a.Database.Ping(ctx); err != nil {
			return fmt.Errorf("database health check failed: %w", err)
		}
		return nil
	}
	if a.sqlite != nil {
		sqlDB, err := a.sqlite.DB()
		if err != nil {
			return fmt.Errorf("database health check failed: %w", err)
		}
		if err := sqlDB.PingContext(ctx); err != nil {
			return fmt.Errorf("database health check failed: %w", err)
		}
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
	if err := closeDatabase(a.sqlite); err != nil && result == nil {
		result = err
	}
	if a.closeResources != nil {
		if err := a.closeResources(); err != nil && result == nil {
			result = err
		}
	}
	return result
}

func closeDatabase(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func closeLogger(logger loggerinfra.Contract) func() error {
	if logger == nil {
		return nil
	}
	return logger.Sync
}

func closePostgres(pool *pgxpool.Pool) func() error {
	if pool == nil {
		return nil
	}
	return func() error {
		postgres.Close(pool)
		return nil
	}
}

package wire

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	"cloudpsi-backend/internal/domain/repositories"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Application struct {
	Config      *configs.Config
	DB          *gorm.DB
	Token       *jwt.TokenManager
	OIDCManager *authUC.Manager

	Users       repositories.User
	Repos       Repos
	LiveSyncBus livesync.Bus
	Logger      loggerinfra.Contract
	Postgres    *pgxpool.Pool

	Engine *gin.Engine
	Server *http.Server
}

func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, error) {
	if cfg == nil {
		cfg = configs.Load()
	}
	db, err := ProvideDB(cfg)
	if err != nil {
		return nil, err
	}
	appLogger, err := ProvideLogger()
	if err != nil {
		return nil, err
	}
	pgPool, err := ProvidePostgresPool(ctx, cfg)
	if err != nil {
		return nil, err
	}
	tm := ProvideTokenManager(cfg)
	oidcManager, err := ProvideOIDCManager(ctx, cfg)
	if err != nil {
		return nil, err
	}
	repos := ProvideRepositories(db)
	services := provideUsecases(cfg, db, repos, tm)
	liveSyncBus := ProvideLiveSyncBus()
	if err := bootstrap.SeedSupplyChainData(db); err != nil {
		log.Printf("警告：供应链 seed 失败: %v", err)
	}

	engine := provideHTTPHandler(
		cfg,
		services,
		tm,
		oidcManager,
		db,
		repos,
		liveSyncBus,
	)

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return &Application{
		Config:      cfg,
		DB:          db,
		Token:       tm,
		OIDCManager: oidcManager,
		Users:       repos.Users,
		Repos:       repos,
		LiveSyncBus: liveSyncBus,
		Logger:      appLogger,
		Postgres:    pgPool,
		Engine:      engine,
		Server:      srv,
	}, nil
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
	return result
}

package wire

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	localstorage "cloudpsi-backend/internal/infrastructure/gateways/storage/local"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	cachememory "cloudpsi-backend/internal/infrastructure/support/cache/memory"
	cacheredis "cloudpsi-backend/internal/infrastructure/support/cache/redis"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	loggerzap "cloudpsi-backend/internal/infrastructure/support/logger/zap"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

func newLiveSyncBus() livesync.Bus {
	log.Printf("liveSync bus: in-memory")
	return livesync.NewHub()
}

func newLogger() (loggerinfra.Contract, error) {
	engine, err := loggerzap.NewEngine(loggerzap.Config{
		Level:    "info",
		Encoding: "console",
		Output:   "stdout",
	})
	if err != nil {
		return nil, err
	}
	return loggerinfra.NewService(engine)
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

func combineClosers(closers ...func() error) func() error {
	return func() error {
		var firstErr error
		for _, closer := range closers {
			if closer == nil {
				continue
			}
			if err := closer(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}
}

func connectPostgres(ctx context.Context, cfg *configs.Config) (*pgxpool.Pool, error) {
	if cfg == nil || !cfg.Database.PostgresEnabled() {
		return nil, nil
	}
	pool, err := postgres.Connect(ctx, postgres.ConnectConfig{
		DSN:               cfg.Database.PostgresDSN,
		Host:              cfg.Database.Host,
		Port:              cfg.Database.Port,
		User:              cfg.Database.User,
		Password:          cfg.Database.Password,
		Database:          cfg.Database.Name,
		SSLMode:           cfg.Database.SSLMode,
		MaxConns:          int32(cfg.Database.MaxConns),
		MinConns:          int32(cfg.Database.MinConns),
		MaxConnLifetime:   cfg.Database.MaxConnLifetime,
		MaxConnIdleTime:   cfg.Database.MaxConnIdleTime,
		HealthCheckPeriod: cfg.Database.HealthCheckPeriod,
	})
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func applyPostgresMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return nil
	}
	return postgres.ApplyMigrations(ctx, pool, postgres.DefaultMigrationsDir, postgres.MigrationUp)
}

func newSettlementAttachmentStorage(cfg *configs.Config) (storagegateway.Contract, error) {
	return storagegateway.NewService(localstorage.NewSettlementVoucherStorage(localstorage.SettlementVoucherConfig{
		UploadDir:    cfg.Upload.Dir,
		BackupDir:    cfg.Backup.Dir,
		MaxSizeBytes: cfg.Upload.MaxSizeBytes,
		OrphanTTL:    cfg.Upload.OrphanTTL,
	}))
}

type sqliteDBDeps struct {
	open                            func(string) (*gorm.DB, error)
	initSchema                      func(*gorm.DB) error
	backfillLegacyProductCategories func(context.Context, *gorm.DB) error
}

func newDB(cfg *configs.Config) (*gorm.DB, error) {
	return newDBWithDeps(cfg, sqliteDBDeps{
		open:       sqlite.OpenDB,
		initSchema: sqlite.InitSchema,
		backfillLegacyProductCategories: func(ctx context.Context, db *gorm.DB) error {
			return bootstrap.BackfillLegacyProductCategories(ctx, sqlite.NewGormQuerier(db))
		},
	})
}

func newDBWithDeps(cfg *configs.Config, deps sqliteDBDeps) (*gorm.DB, error) {
	db, err := deps.open(cfg.Database.SQLiteDSN)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		closeSQLiteDB(db)
		return nil, err
	}
	if err := deps.initSchema(db); err != nil {
		closeSQLiteDB(db)
		return nil, fmt.Errorf("init sqlite schema failed: %w", err)
	}
	if err := deps.backfillLegacyProductCategories(context.Background(), db); err != nil {
		closeSQLiteDB(db)
		return nil, fmt.Errorf("backfill legacy product categories failed: %w", err)
	}
	return db, nil
}

func closeSQLiteDB(db *gorm.DB) {
	_ = closeDatabase(db)
}

func newJWT(cfg *configs.Config) (*security.JWTService, error) {
	secret := ensureJWTSecret(cfg.JWT.Secret)
	if secret == "" {
		log.Printf("警告：未提供JWT密钥，使用默认密钥。请勿在生产环境使用！")
		secret = ensureJWTSecret("CloudPSI-Dev-Secret-ChangeMe-0123456789")
	}

	svc, err := security.NewJWTService(secret, 1*time.Hour, 30*24*time.Hour)
	if err != nil {
		return nil, err
	}
	return svc, nil
}

func newOIDC(ctx context.Context, cfg *configs.Config) (*authService.Manager, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return authService.NewOIDCManager(ctx, authService.OIDCConfig{
		IssuerURL:       cfg.OIDC.IssuerURL,
		ClientID:        cfg.OIDC.ClientID,
		ClientSecret:    cfg.OIDC.ClientSecret,
		RedirectURL:     cfg.OIDC.RedirectURL,
		Scopes:          cfg.OIDC.Scopes,
		FrontendBaseURL: cfg.OIDC.FrontendBaseURL,
	})
}

func newWechatMiniProgram(cfg *configs.Config) authService.WechatCodeExchanger {
	if cfg == nil {
		return authService.NewWechatMiniProgramManager(authService.WechatMiniProgramConfig{})
	}
	return authService.NewWechatMiniProgramManager(authService.WechatMiniProgramConfig{
		AppID:     cfg.Wechat.MiniProgramAppID,
		AppSecret: cfg.Wechat.MiniProgramAppSecret,
		Endpoint:  cfg.Wechat.Code2SessionEndpoint,
		Timeout:   cfg.Wechat.Code2SessionTimeout,
	})
}

func ensureJWTSecret(secret string) string {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return ""
	}
	return "CloudPSI!" + secret + "#A1"
}

package wire

import (
	"context"
	"log"
	"strings"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	loggerzap "cloudpsi-backend/internal/infrastructure/support/logger/zap"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

func ProvideLiveSyncBus() livesync.Bus {
	log.Printf("liveSync bus: in-memory")
	return livesync.NewHub()
}

func ProvideLogger() (loggerinfra.Contract, error) {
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

func ProvidePostgresPool(ctx context.Context, cfg *configs.Config) (*pgxpool.Pool, error) {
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
	if err := postgres.ApplyMigrations(ctx, pool, postgres.DefaultMigrationsDir, postgres.MigrationUp); err != nil {
		postgres.Close(pool)
		return nil, err
	}
	return pool, nil
}

func ProvideDB(cfg *configs.Config) (*gorm.DB, error) {
	db, err := sqlite.OpenDB(cfg.Database.SQLiteDSN)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}
	if err := sqlite.InitSchema(db); err != nil {
		log.Printf("警告：数据库模式初始化失败: %v", err)
	}
	if err := bootstrap.BackfillLegacyProductCategories(db); err != nil {
		log.Printf("警告：商品分类回填失败: %v", err)
	}
	return db, nil
}

func ProvideTokenManager(cfg *configs.Config) *jwt.TokenManager {
	secret := ensureJWTSecret(cfg.JWT.Secret)
	if secret == "" {
		log.Printf("警告：未提供JWT密钥，使用默认密钥。请勿在生产环境使用！")
		secret = ensureJWTSecret("CloudPSI-Dev-Secret-ChangeMe-0123456789")
	}

	opts := jwt.DefaultJWTOptions()
	opts.AccessTokenExpiry = 1 * time.Hour
	opts.RefreshTokenExpiry = 30 * 24 * time.Hour
	tm, err := jwt.NewTokenManager(secret, opts)
	if err != nil {
		log.Fatalf("创建Token管理器失败: %v", err)
	}
	return tm
}

func ProvideOIDCManager(ctx context.Context, cfg *configs.Config) (*authUC.Manager, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return authUC.NewOIDCManager(ctx, authUC.OIDCConfig{
		IssuerURL:       cfg.OIDC.IssuerURL,
		ClientID:        cfg.OIDC.ClientID,
		ClientSecret:    cfg.OIDC.ClientSecret,
		RedirectURL:     cfg.OIDC.RedirectURL,
		Scopes:          cfg.OIDC.Scopes,
		FrontendBaseURL: cfg.OIDC.FrontendBaseURL,
	})
}

func ensureJWTSecret(secret string) string {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return ""
	}
	return "CloudPSI!" + secret + "#A1"
}

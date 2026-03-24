package main

import (
	"context"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"cloudpsi-backend/internal/domain/repositories"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/livesync"
	appRouter "cloudpsi-backend/internal/interfaces/rest/router"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	prUC "cloudpsi-backend/internal/usecase/purchasereturn"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	srUC "cloudpsi-backend/internal/usecase/salesreturn"
	setUC "cloudpsi-backend/internal/usecase/settlement"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"github.com/pelletier/go-toml/v2"
	"gorm.io/gorm"
)

const (
	envAddr            = "ADDR"
	envSQLiteDSN       = "SQLITE_DSN"
	envJWTSecret       = "JWT_SECRET"
	envUploadDir       = "UPLOAD_DIR"
	envUploadMaxBytes  = "UPLOAD_MAX_BYTES"
	envUploadOrphanTTL = "UPLOAD_ORPHAN_TTL"

	defaultAddr            = ":8115"
	defaultSQLiteDSN       = "cloudpsi.db"
	defaultJWTSecret       = "CloudPSI-Dev-Secret-ChangeMe-0123456789" // >=32字符；生产环境请勿使用
	defaultUploadMaxBytes  = 200 << 20
	defaultUploadOrphanTTL = 24 * time.Hour
)

type AppConfig struct {
	Addr             string
	DBPath           string
	JWTSecret        string
	UploadDir        string
	UploadMaxBytes   int64
	UploadOrphanTTL  time.Duration
	FrontendBaseURL  string
	OIDCIssuerURL    string
	OIDCClientID     string
	OIDCClientSecret string
	OIDCRedirectURL  string
	OIDCScopes       []string
}

func loadConfig() *AppConfig {
	fileCfg, fileCfgOK := loadConfigFromToml()
	dbFlag := flag.String("db", "./cloudpsi.db", "SQLite数据库文件路径")
	addrFlag := flag.String("addr", "", "HTTP监听地址，例如 :8115")
	jwtFlag := flag.String("jwt-secret", "", "用于签名Token的JWT密钥")
	uploadDirFlag := flag.String("upload-dir", strings.TrimSpace(os.Getenv(envUploadDir)), "上传文件存储目录")
	uploadMaxBytesFlag := flag.Int64("upload-max-bytes", parseInt64WithDefault(os.Getenv(envUploadMaxBytes), defaultUploadMaxBytes), "上传目录最大容量，单位字节")
	uploadOrphanTTLFlag := flag.Duration("upload-orphan-ttl", parseDurationWithDefault(os.Getenv(envUploadOrphanTTL), defaultUploadOrphanTTL), "孤儿上传文件的清理宽限期")
	frontendBaseURLFlag := flag.String("frontend-base-url", strings.TrimSpace(os.Getenv("FRONTEND_BASE_URL")), "前端地址，用于 OIDC 回调后的页面跳转")
	oidcIssuerFlag := flag.String(
		"oidc-issuer-url",
		firstNonEmpty(
			os.Getenv("OIDC_ISSUER_URL"),
			os.Getenv("LAZYCAT_AUTH_OIDC_ISSUER_URI"),
			os.Getenv("LAZYCAT_AUTH_OIDC_ENDPOINT"),
		),
		"OIDC issuer 或 discovery 地址",
	)
	oidcClientIDFlag := flag.String(
		"oidc-client-id",
		firstNonEmpty(
			os.Getenv("OIDC_CLIENT_ID"),
			os.Getenv("LAZYCAT_AUTH_OIDC_CLIENT_ID"),
		),
		"OIDC client id",
	)
	oidcClientSecretFlag := flag.String(
		"oidc-client-secret",
		firstNonEmpty(
			os.Getenv("OIDC_CLIENT_SECRET"),
			os.Getenv("LAZYCAT_AUTH_OIDC_CLIENT_SECRET"),
		),
		"OIDC client secret",
	)
	oidcRedirectFlag := flag.String("oidc-redirect-url", strings.TrimSpace(os.Getenv("OIDC_REDIRECT_URL")), "显式指定 OIDC 回调地址")
	oidcScopesFlag := flag.String("oidc-scopes", firstNonEmpty(os.Getenv("OIDC_SCOPES"), "openid,profile,email"), "逗号分隔的 OIDC scopes")
	if !flag.Parsed() {
		flag.Parse()
	}

	addr := *addrFlag
	if addr == "" {
		addr = os.Getenv(envAddr)
		if addr == "" {
			if fileCfgOK && fileCfg.Addr != "" {
				addr = fileCfg.Addr
			} else {
				addr = defaultAddr
			}
		}
	}

	dbPath := *dbFlag
	if dbPath == "" {
		dbPath = os.Getenv(envSQLiteDSN)
		if dbPath == "" {
			if fileCfgOK && fileCfg.DBPath != "" {
				dbPath = fileCfg.DBPath
			} else {
				dbPath = defaultSQLiteDSN
			}
		}
	}

	secret := *jwtFlag
	if secret == "" {
		secret = os.Getenv(envJWTSecret)
		if secret == "" {
			if fileCfgOK && fileCfg.JWTSecret != "" {
				secret = fileCfg.JWTSecret
			} else {
				secret = defaultJWTSecret
			}
		}
	}

	return &AppConfig{
		Addr:             addr,
		DBPath:           dbPath,
		JWTSecret:        secret,
		UploadDir:        resolveUploadDir(*uploadDirFlag, dbPath),
		UploadMaxBytes:   maxInt64(*uploadMaxBytesFlag, defaultUploadMaxBytes),
		UploadOrphanTTL:  maxDuration(*uploadOrphanTTLFlag, defaultUploadOrphanTTL),
		FrontendBaseURL:  strings.TrimRight(strings.TrimSpace(*frontendBaseURLFlag), "/"),
		OIDCIssuerURL:    strings.TrimSpace(*oidcIssuerFlag),
		OIDCClientID:     strings.TrimSpace(*oidcClientIDFlag),
		OIDCClientSecret: strings.TrimSpace(*oidcClientSecretFlag),
		OIDCRedirectURL:  strings.TrimSpace(*oidcRedirectFlag),
		OIDCScopes:       splitAndTrim(*oidcScopesFlag),
	}
}

func loadConfigFromToml() (*AppConfig, bool) {
	paths := []string{"configs/config.toml", "config.toml"}
	var data []byte
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			data = b
			break
		} else if err != nil && !os.IsNotExist(err) {
			continue
		}
	}
	if len(data) == 0 {
		_ = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
			if data != nil {
				return fs.SkipAll
			}
			if err == nil && !d.IsDir() && filepath.Base(path) == "config.toml" {
				if b, e := os.ReadFile(path); e == nil {
					data = b
					return fs.SkipAll
				}
			}
			return nil
		})
		if len(data) == 0 {
			return &AppConfig{}, false
		}
	}

	type fileCfg struct {
		Server struct {
			Addr string `toml:"addr"`
		} `toml:"server"`
		Database struct {
			SQLite string `toml:"sqlite_dsn"`
		} `toml:"database"`
		JWT struct {
			Secret string `toml:"secret"`
		} `toml:"jwt"`
	}
	var fc fileCfg
	if err := toml.Unmarshal(data, &fc); err != nil {
		return &AppConfig{}, false
	}
	cfg := &AppConfig{}
	cfg.Addr = fc.Server.Addr
	cfg.DBPath = fc.Database.SQLite
	cfg.JWTSecret = fc.JWT.Secret
	return cfg, true
}

type Application struct {
	Config      *AppConfig
	DB          *gorm.DB
	Token       *jwt.TokenManager
	OIDCManager *authUC.Manager

	Users       repositories.UserRepository
	Repos       Repos
	LiveSyncBus livesync.Bus

	Engine *gin.Engine
	Server *http.Server
}

func ProvideLiveSyncBus() livesync.Bus {
	log.Printf("liveSync bus: in-memory")
	return livesync.NewHub()
}

func ProvideDB(cfg *AppConfig) (*gorm.DB, error) {
	db, err := sqlite.OpenDB(cfg.DBPath)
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
	return db, nil
}

func ProvideTokenManager(cfg *AppConfig) *jwt.TokenManager {
	secret := ensureJWTSecret(cfg.JWTSecret)
	if secret == "" {
		log.Printf("警告：未提供JWT密钥，使用默认密钥。请勿在生产环境使用！")
		secret = ensureJWTSecret(defaultJWTSecret)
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

func ProvideOIDCManager(cfg *AppConfig) (*authUC.Manager, error) {
	return authUC.NewOIDCManager(context.Background(), authUC.OIDCConfig{
		IssuerURL:       cfg.OIDCIssuerURL,
		ClientID:        cfg.OIDCClientID,
		ClientSecret:    cfg.OIDCClientSecret,
		RedirectURL:     cfg.OIDCRedirectURL,
		Scopes:          cfg.OIDCScopes,
		FrontendBaseURL: cfg.FrontendBaseURL,
	})
}

type Repos struct {
	Users            repositories.UserRepository
	Warehouses       repositories.WarehouseRepository
	Products         repositories.ProductRepository
	Suppliers        repositories.SupplierRepository
	Customers        repositories.CustomerRepository
	PurchaseInbounds repositories.PurchaseInboundRepository
	StockMovements   repositories.StockMovementRepository
}

func ProvideRepositories(db *gorm.DB) Repos {
	return Repos{
		Users:            repo.NewUserRepository(db),
		Warehouses:       repo.NewWarehouseRepository(db),
		Products:         repo.NewProductRepository(db),
		Suppliers:        repo.NewSupplierRepository(db),
		Customers:        repo.NewCustomerRepository(db),
		PurchaseInbounds: repo.NewPurchaseInboundRepository(db),
		StockMovements:   repo.NewStockMovementRepository(db),
	}
}

func BuildApplication() (*Application, error) {
	cfg := loadConfig()
	db, err := ProvideDB(cfg)
	if err != nil {
		return nil, err
	}
	tm := ProvideTokenManager(cfg)
	oidcManager, err := ProvideOIDCManager(cfg)
	if err != nil {
		return nil, err
	}
	repos := ProvideRepositories(db)

	authSvc := authUC.NewService(repos.Users)
	if srv, ok := authSvc.(*authUC.Service); ok {
		srv.WithTokenManager(tm)
	}
	piSvc := piUC.NewService(db)
	prSvc := prUC.NewService(db)
	soSvc := soUC.NewService(db)
	srSvc := srUC.NewService(db)
	scSvc := scUC.NewService(db)
	saSvc := saUC.NewService(db)
	auditSvc := auditUC.NewService(db)
	settlementSvc := setUC.NewService(db)
	userAdminSvc := useradminUC.NewService(repos.Users)
	if srv, ok := userAdminSvc.(*useradminUC.Service); ok {
		srv.WithDB(db)
	}
	convSvc := convUC.NewService(db, piSvc, prSvc, soSvc, srSvc, scSvc, saSvc)
	liveSyncBus := ProvideLiveSyncBus()

	ctrl := controllers.NewControllers(
		authSvc,
		convSvc,
		piSvc,
		prSvc,
		soSvc,
		srSvc,
		scSvc,
		saSvc,
		auditSvc,
		settlementSvc,
		userAdminSvc,
		tm,
		oidcManager,
		db,
		cfg.UploadDir,
		cfg.UploadMaxBytes,
		cfg.UploadOrphanTTL,
		liveSyncBus,
		controllers.Repos{
			Users:            repos.Users,
			Warehouses:       repos.Warehouses,
			Products:         repos.Products,
			Suppliers:        repos.Suppliers,
			Customers:        repos.Customers,
			PurchaseInbounds: repos.PurchaseInbounds,
			StockMovements:   repos.StockMovements,
		},
	)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		log.Printf("警告：启动时清理结算凭证目录失败: %v", err)
	}

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery(), gin.Logger())

	rm := appRouter.NewManager(ctrl, tm, repos.Users, db, engine)
	r := rm.SetupRoutes()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           r,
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
		Engine:      r,
		Server:      srv,
	}, nil
}

func (a *Application) Run() error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.Server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		log.Printf("收到信号 %s，准备退出...", sig.String())
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return a.Server.Shutdown(ctx)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func splitAndTrim(raw string) []string {
	parts := strings.Split(raw, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	if len(items) == 0 {
		return []string{"openid", "profile", "email"}
	}
	return items
}

func ensureJWTSecret(secret string) string {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return ""
	}
	return "CloudPSI!" + secret + "#A1"
}

func resolveUploadDir(raw, dbPath string) string {
	raw = strings.TrimSpace(raw)
	if raw != "" {
		return raw
	}
	baseDir := filepath.Dir(strings.TrimSpace(dbPath))
	if baseDir == "" || baseDir == "." {
		baseDir = "."
	}
	return filepath.Join(baseDir, "cloudpsi-uploads")
}

func parseInt64WithDefault(raw string, fallback int64) int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseDurationWithDefault(raw string, fallback time.Duration) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func maxInt64(value, fallback int64) int64 {
	if value <= 0 {
		return fallback
	}
	return value
}

func maxDuration(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}
	return value
}

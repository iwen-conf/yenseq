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
	"syscall"
	"time"

	"cloudpsi-backend/internal/domain/repositories"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	appRouter "cloudpsi-backend/internal/interfaces/rest/router"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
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
	envAddr      = "ADDR"
	envSQLiteDSN = "SQLITE_DSN"
	envJWTSecret = "JWT_SECRET"

	defaultAddr      = ":8115"
	defaultSQLiteDSN = "cloudpsi.db"
	defaultJWTSecret = "CloudPSI-Dev-Secret-ChangeMe-0123456789" // >=32字符；生产环境请勿使用
)

type AppConfig struct {
	Addr      string
	DBPath    string
	JWTSecret string
}

func loadConfig() *AppConfig {
	dbFlag := flag.String("db", "./cloudpsi.db", "SQLite数据库文件路径")
	addrFlag := flag.String("addr", "", "HTTP监听地址，例如 :8115")
	jwtFlag := flag.String("jwt-secret", "", "用于签名Token的JWT密钥")
	if !flag.Parsed() {
		flag.Parse()
	}

	addr := *addrFlag
	if addr == "" {
		addr = os.Getenv(envAddr)
		if addr == "" {
			if fcfg, ok := loadConfigFromToml(); ok && fcfg.Addr != "" {
				addr = fcfg.Addr
			} else {
				addr = defaultAddr
			}
		}
	}

	dbPath := *dbFlag
	if dbPath == "" {
		dbPath = os.Getenv(envSQLiteDSN)
		if dbPath == "" {
			if fcfg, ok := loadConfigFromToml(); ok && fcfg.DBPath != "" {
				dbPath = fcfg.DBPath
			} else {
				dbPath = defaultSQLiteDSN
			}
		}
	}

	secret := *jwtFlag
	if secret == "" {
		secret = os.Getenv(envJWTSecret)
		if secret == "" {
			if fcfg, ok := loadConfigFromToml(); ok && fcfg.JWTSecret != "" {
				secret = fcfg.JWTSecret
			} else {
				secret = defaultJWTSecret
			}
		}
	}

	return &AppConfig{Addr: addr, DBPath: dbPath, JWTSecret: secret}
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
	Config *AppConfig
	DB     *gorm.DB
	Token  *jwt.TokenManager

	Users repositories.UserRepository
	Repos Repos

	Engine *gin.Engine
	Server *http.Server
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
	secret := cfg.JWTSecret
	if secret == "" {
		log.Printf("警告：未提供JWT密钥，使用默认密钥。请勿在生产环境使用！")
		secret = defaultJWTSecret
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

type Repos struct {
	Users            repositories.UserRepository
	Warehouses       repositories.WarehouseRepository
	Products         repositories.ProductRepository
	Suppliers        repositories.SupplierRepository
	PurchaseInbounds repositories.PurchaseInboundRepository
	StockMovements   repositories.StockMovementRepository
}

func ProvideRepositories(db *gorm.DB) Repos {
	return Repos{
		Users:            repo.NewUserRepository(db),
		Warehouses:       repo.NewWarehouseRepository(db),
		Products:         repo.NewProductRepository(db),
		Suppliers:        repo.NewSupplierRepository(db),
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
	repos := ProvideRepositories(db)

	authSvc := authUC.NewService(repos.Users)
	if srv, ok := authSvc.(*authUC.Service); ok {
		srv.WithTokenManager(tm)
	}
	piSvc := piUC.NewService(db)
	soSvc := soUC.NewService(db)
	scSvc := scUC.NewService(db)
	saSvc := saUC.NewService(db)
	auditSvc := auditUC.NewService(db)
	settlementSvc := setUC.NewService(db)
	userAdminSvc := useradminUC.NewService(repos.Users)
	convSvc := convUC.NewService(piSvc, soSvc, scSvc, saSvc)

	ctrl := controllers.NewControllers(
		authSvc,
		convSvc,
		piSvc,
		soSvc,
		scSvc,
		saSvc,
		auditSvc,
		settlementSvc,
		userAdminSvc,
		tm,
		db,
		controllers.Repos{
			Users:            repos.Users,
			Warehouses:       repos.Warehouses,
			Products:         repos.Products,
			Suppliers:        repos.Suppliers,
			PurchaseInbounds: repos.PurchaseInbounds,
			StockMovements:   repos.StockMovements,
		},
	)

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery(), gin.Logger())

	rm := appRouter.NewManager(ctrl, tm, repos.Users, engine)
	r := rm.SetupRoutes()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return &Application{
		Config: cfg,
		DB:     db,
		Token:  tm,
		Users:  repos.Users,
		Repos:  repos,
		Engine: r,
		Server: srv,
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

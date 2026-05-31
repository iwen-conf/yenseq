package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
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

	domainai "cloudpsi-backend/internal/domain/aiquery"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	llmclient "cloudpsi-backend/internal/infrastructure/llm"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/livesync"
	appRouter "cloudpsi-backend/internal/interfaces/rest/router"
	ahpUC "cloudpsi-backend/internal/usecase/adhocpurchase"
	aiqueryUC "cloudpsi-backend/internal/usecase/aiquery"
	assetUC "cloudpsi-backend/internal/usecase/asset"
	auditUC "cloudpsi-backend/internal/usecase/auditlog"
	authUC "cloudpsi-backend/internal/usecase/auth"
	convUC "cloudpsi-backend/internal/usecase/conversation"
	fnUC "cloudpsi-backend/internal/usecase/freightnotification"
	orUC "cloudpsi-backend/internal/usecase/orderrequest"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	prUC "cloudpsi-backend/internal/usecase/purchasereturn"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	srUC "cloudpsi-backend/internal/usecase/salesreturn"
	setUC "cloudpsi-backend/internal/usecase/settlement"
	shipUC "cloudpsi-backend/internal/usecase/shipment"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
	sdUC "cloudpsi-backend/internal/usecase/stockdamage"
	stUC "cloudpsi-backend/internal/usecase/storetransfer"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	wfUC "cloudpsi-backend/internal/usecase/workflow"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"github.com/pelletier/go-toml/v2"
	"gorm.io/gorm"
)

const (
	envAddr                    = "ADDR"
	envSQLiteDSN               = "SQLITE_DSN"
	envJWTSecret               = "JWT_SECRET"
	envUploadDir               = "UPLOAD_DIR"
	envUploadMaxBytes          = "UPLOAD_MAX_BYTES"
	envUploadOrphanTTL         = "UPLOAD_ORPHAN_TTL"
	envFreightOverdueThreshold = "FREIGHT_OVERDUE_THRESHOLD"
	envAIQueryProvider         = "AI_QUERY_LLM_PROVIDER"
	envAIQueryEndpoint         = "AI_QUERY_LLM_ENDPOINT"
	envAIQueryModel            = "AI_QUERY_LLM_MODEL"
	envAIQueryAPIKey           = "AI_QUERY_LLM_API_KEY"

	defaultAddr                    = ":8115"
	defaultSQLiteDSN               = "cloudpsi.db"
	defaultJWTSecret               = "CloudPSI-Dev-Secret-ChangeMe-0123456789" // >=32字符；生产环境请勿使用
	defaultUploadMaxBytes          = 200 << 20
	defaultUploadOrphanTTL         = 24 * time.Hour
	defaultFreightOverdueThreshold = 72 * time.Hour
)

type AppConfig struct {
	Addr                    string
	DBPath                  string
	JWTSecret               string
	UploadDir               string
	UploadMaxBytes          int64
	UploadOrphanTTL         time.Duration
	FreightOverdueThreshold time.Duration
	FrontendBaseURL         string
	OIDCIssuerURL           string
	OIDCClientID            string
	OIDCClientSecret        string
	OIDCRedirectURL         string
	OIDCScopes              []string
	AIQueryLLM              llmclient.Config
}

func loadConfig() *AppConfig {
	fileCfg, fileCfgOK := loadConfigFromToml()
	dbFlag := flag.String("db", "./cloudpsi.db", "SQLite数据库文件路径")
	addrFlag := flag.String("addr", "", "HTTP监听地址，例如 :8115")
	jwtFlag := flag.String("jwt-secret", "", "用于签名Token的JWT密钥")
	uploadDirFlag := flag.String("upload-dir", strings.TrimSpace(os.Getenv(envUploadDir)), "上传文件存储目录")
	uploadMaxBytesFlag := flag.Int64("upload-max-bytes", parseInt64WithDefault(os.Getenv(envUploadMaxBytes), defaultUploadMaxBytes), "上传目录最大容量，单位字节")
	uploadOrphanTTLFlag := flag.Duration("upload-orphan-ttl", parseDurationWithDefault(os.Getenv(envUploadOrphanTTL), defaultUploadOrphanTTL), "孤儿上传文件的清理宽限期")
	freightOverdueThresholdFlag := flag.Duration("freight-overdue-threshold", parseDurationWithDefault(os.Getenv(envFreightOverdueThreshold), defaultFreightOverdueThreshold), "运费逾期提醒阈值")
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
	aiQueryProviderFlag := flag.String("ai-query-llm-provider", strings.TrimSpace(os.Getenv(envAIQueryProvider)), "AI query LLM provider")
	aiQueryEndpointFlag := flag.String("ai-query-llm-endpoint", strings.TrimSpace(os.Getenv(envAIQueryEndpoint)), "AI query LLM endpoint")
	aiQueryModelFlag := flag.String("ai-query-llm-model", strings.TrimSpace(os.Getenv(envAIQueryModel)), "AI query LLM model")
	aiQueryAPIKeyFlag := flag.String("ai-query-llm-api-key", strings.TrimSpace(os.Getenv(envAIQueryAPIKey)), "AI query LLM api key")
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
		Addr:                    addr,
		DBPath:                  dbPath,
		JWTSecret:               secret,
		UploadDir:               resolveUploadDir(*uploadDirFlag, dbPath),
		UploadMaxBytes:          maxInt64(*uploadMaxBytesFlag, defaultUploadMaxBytes),
		UploadOrphanTTL:         maxDuration(*uploadOrphanTTLFlag, defaultUploadOrphanTTL),
		FreightOverdueThreshold: maxDuration(*freightOverdueThresholdFlag, defaultFreightOverdueThreshold),
		FrontendBaseURL:         strings.TrimRight(strings.TrimSpace(*frontendBaseURLFlag), "/"),
		OIDCIssuerURL:           strings.TrimSpace(*oidcIssuerFlag),
		OIDCClientID:            strings.TrimSpace(*oidcClientIDFlag),
		OIDCClientSecret:        strings.TrimSpace(*oidcClientSecretFlag),
		OIDCRedirectURL:         strings.TrimSpace(*oidcRedirectFlag),
		OIDCScopes:              splitAndTrim(*oidcScopesFlag),
		AIQueryLLM: llmclient.Config{
			Provider: strings.TrimSpace(*aiQueryProviderFlag),
			Endpoint: strings.TrimSpace(*aiQueryEndpointFlag),
			Model:    strings.TrimSpace(*aiQueryModelFlag),
			APIKey:   strings.TrimSpace(*aiQueryAPIKeyFlag),
		},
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
		AIQuery struct {
			Provider string `toml:"llm_provider"`
			Endpoint string `toml:"llm_endpoint"`
			Model    string `toml:"llm_model"`
			APIKey   string `toml:"llm_api_key"`
		} `toml:"ai_query"`
	}
	var fc fileCfg
	if err := toml.Unmarshal(data, &fc); err != nil {
		return &AppConfig{}, false
	}
	cfg := &AppConfig{}
	cfg.Addr = fc.Server.Addr
	cfg.DBPath = fc.Database.SQLite
	cfg.JWTSecret = fc.JWT.Secret
	cfg.AIQueryLLM = llmclient.Config{
		Provider: strings.TrimSpace(fc.AIQuery.Provider),
		Endpoint: strings.TrimSpace(fc.AIQuery.Endpoint),
		Model:    strings.TrimSpace(fc.AIQuery.Model),
		APIKey:   strings.TrimSpace(fc.AIQuery.APIKey),
	}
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
	if err := backfillLegacyProductCategories(db); err != nil {
		log.Printf("警告：商品分类回填失败: %v", err)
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
	Users             repositories.UserRepository
	OrgNodes          repositories.OrgNodeRepository
	Stores            repositories.StoreRepository
	UserMemberships   repositories.UserStoreMembershipRepository
	Warehouses        repositories.WarehouseRepository
	ProductCategories repositories.ProductCategoryRepository
	Products          repositories.ProductRepository
	Suppliers         repositories.SupplierRepository
	Customers         repositories.CustomerRepository
	AssetCategories   repositories.AssetCategoryRepository
	Assets            repositories.AssetRepository
	AssetEvents       repositories.AssetEventRepository
	AssetClaims       repositories.AssetClaimRepository
	AssetRepairs      repositories.AssetRepairRepository
	AssetScraps       repositories.AssetScrapRepository
	PurchaseInbounds  repositories.PurchaseInboundRepository
	StockMovements    repositories.StockMovementRepository
	OrderRequests     repositories.OrderRequestRepository
	StoreTransfers    repositories.StoreTransferRepository
	StockDamages      repositories.StockDamageRepository
	AdHocPurchases    repositories.AdHocPurchaseRepository
	Shipments         repositories.ShipmentRepository
	FreightRecords    repositories.FreightRecordRepository
	NotificationState repositories.NotificationStateRepository
	WorkflowDefs      repositories.WorkflowDefinitionRepository
	WorkflowInsts     repositories.WorkflowInstanceRepository
	WorkflowTasks     repositories.WorkflowTaskRepository
}

func ProvideRepositories(db *gorm.DB) Repos {
	return Repos{
		Users:             repo.NewUserRepository(db),
		OrgNodes:          repo.NewOrgNodeRepository(db),
		Stores:            repo.NewStoreRepository(db),
		UserMemberships:   repo.NewUserStoreMembershipRepository(db),
		Warehouses:        repo.NewWarehouseRepository(db),
		ProductCategories: repo.NewProductCategoryRepository(db),
		Products:          repo.NewProductRepository(db),
		Suppliers:         repo.NewSupplierRepository(db),
		Customers:         repo.NewCustomerRepository(db),
		AssetCategories:   repo.NewAssetCategoryRepository(db),
		Assets:            repo.NewAssetRepository(db),
		AssetEvents:       repo.NewAssetEventRepository(db),
		AssetClaims:       repo.NewAssetClaimRepository(db),
		AssetRepairs:      repo.NewAssetRepairRepository(db),
		AssetScraps:       repo.NewAssetScrapRepository(db),
		PurchaseInbounds:  repo.NewPurchaseInboundRepository(db),
		StockMovements:    repo.NewStockMovementRepository(db),
		OrderRequests:     repo.NewOrderRequestRepository(db),
		StoreTransfers:    repo.NewStoreTransferRepository(db),
		StockDamages:      repo.NewStockDamageRepository(db),
		AdHocPurchases:    repo.NewAdHocPurchaseRepository(db),
		Shipments:         repo.NewShipmentRepository(db),
		FreightRecords:    repo.NewFreightRecordRepository(db),
		NotificationState: repo.NewNotificationStateRepository(db),
		WorkflowDefs:      repo.NewWorkflowDefinitionRepository(db),
		WorkflowInsts:     repo.NewWorkflowInstanceRepository(db),
		WorkflowTasks:     repo.NewWorkflowTaskRepository(db),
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
	scopeResolver := sqlite.NewScopeResolver(repos.Users, repos.OrgNodes, repos.Stores, repos.UserMemberships)

	authSvc := authUC.NewService(repos.Users)
	if srv, ok := authSvc.(*authUC.Service); ok {
		srv.WithTokenManager(tm)
	}
	guard := domainai.NewVitessSQLGuard(nil)
	aiLLM, err := llmclient.NewClient(cfg.AIQueryLLM, nil)
	if err != nil {
		aiLLM = nil
	}
	aiQuerySvc := aiqueryUC.NewService(db, aiLLM, guard)
	piSvc := piUC.NewService(db)
	prSvc := prUC.NewService(db)
	soSvc := soUC.NewService(db)
	srSvc := srUC.NewService(db)
	scSvc := scUC.NewService(db)
	saSvc := saUC.NewService(db)
	assetSvc := assetUC.NewService(db, repos.AssetCategories, repos.Assets, repos.AssetEvents, repos.AssetClaims, repos.AssetRepairs, repos.AssetScraps, repos.Stores, repos.OrgNodes, repos.Users, repos.Suppliers)
	orderRequestSvc := orUC.NewService(db, repos.OrderRequests, repos.Stores, repos.Products, piSvc)
	storeTransferSvc := stUC.NewService(db, repos.StoreTransfers, repos.Stores, repos.Products, repos.StockMovements)
	stockDamageSvc := sdUC.NewService(db, repos.StockDamages, repos.Stores, repos.Products, repos.StockMovements)
	adHocPurchaseSvc := ahpUC.NewService(db, repos.AdHocPurchases, repos.Stores, repos.Products, repos.StockMovements, piSvc)
	shipmentSvc := shipUC.NewService(db, repos.Shipments, repos.OrderRequests, repos.StoreTransfers, repos.Stores, repos.Products, repos.StockMovements, piSvc)
	workflowEngine := wfUC.NewService(repos.WorkflowDefs, repos.WorkflowInsts, repos.WorkflowTasks, repos.OrgNodes, repos.Stores, repos.UserMemberships)
	freightSvc := fnUC.NewService(
		db,
		repos.FreightRecords,
		repos.NotificationState,
		repos.Users,
		repos.OrderRequests,
		repos.StoreTransfers,
		repos.StockDamages,
		repos.AssetClaims,
		repos.AssetRepairs,
		repos.AssetScraps,
		repos.WorkflowInsts,
		workflowEngine,
		cfg.FreightOverdueThreshold,
	)
	if srv, ok := workflowEngine.(*wfUC.Service); ok {
		srv.WithCallbacks(
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				switch inst.BizType {
				case "order_request":
					return orderRequestSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "store_transfer":
					return storeTransferSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "stock_damage":
					return stockDamageSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "ad_hoc_purchase":
					return adHocPurchaseSvc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
				case "asset_claim", "asset_repair", "asset_scrap":
					return assetSvc.HandleWorkflowApproved(ctx, inst.BizType, inst.BizID, actorID)
				default:
					return nil
				}
			},
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				switch inst.BizType {
				case "order_request":
					return orderRequestSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "store_transfer":
					return storeTransferSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "stock_damage":
					return stockDamageSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "ad_hoc_purchase":
					return adHocPurchaseSvc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
				case "asset_claim", "asset_repair", "asset_scrap":
					return assetSvc.HandleWorkflowRejected(ctx, inst.BizType, inst.BizID, actorID)
				default:
					return nil
				}
			},
		)
	}
	if srv, ok := orderRequestSvc.(*orUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := storeTransferSvc.(*stUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
		srv.WithShipmentService(shipmentSvc)
	}
	if srv, ok := stockDamageSvc.(*sdUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := adHocPurchaseSvc.(*ahpUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	if srv, ok := assetSvc.(*assetUC.Service); ok {
		srv.WithWorkflowEngine(workflowEngine)
	}
	auditSvc := auditUC.NewService(db)
	settlementSvc := setUC.NewService(db)
	userAdminSvc := useradminUC.NewService(repos.Users)
	if srv, ok := userAdminSvc.(*useradminUC.Service); ok {
		srv.WithDB(db)
	}
	convSvc := convUC.NewService(db, piSvc, prSvc, soSvc, srSvc, scSvc, saSvc)
	liveSyncBus := ProvideLiveSyncBus()
	if err := seedSupplyChainData(db, repos); err != nil {
		log.Printf("警告：供应链 seed 失败: %v", err)
	}

	ctrl := controllers.NewControllers(
		authSvc,
		aiQuerySvc,
		convSvc,
		piSvc,
		prSvc,
		soSvc,
		srSvc,
		scSvc,
		saSvc,
		assetSvc,
		freightSvc,
		orderRequestSvc,
		storeTransferSvc,
		stockDamageSvc,
		adHocPurchaseSvc,
		shipmentSvc,
		workflowEngine,
		auditSvc,
		settlementSvc,
		userAdminSvc,
		tm,
		oidcManager,
		db,
		cfg.UploadDir,
		cfg.UploadMaxBytes,
		cfg.UploadOrphanTTL,
		cfg.FreightOverdueThreshold,
		liveSyncBus,
		scopeResolver,
		controllers.Repos{
			Users:             repos.Users,
			OrgNodes:          repos.OrgNodes,
			Stores:            repos.Stores,
			UserMemberships:   repos.UserMemberships,
			Warehouses:        repos.Warehouses,
			ProductCategories: repos.ProductCategories,
			Products:          repos.Products,
			Suppliers:         repos.Suppliers,
			Customers:         repos.Customers,
			AssetCategories:   repos.AssetCategories,
			Assets:            repos.Assets,
			AssetEvents:       repos.AssetEvents,
			AssetClaims:       repos.AssetClaims,
			AssetRepairs:      repos.AssetRepairs,
			AssetScraps:       repos.AssetScraps,
			PurchaseInbounds:  repos.PurchaseInbounds,
			StockMovements:    repos.StockMovements,
			OrderRequests:     repos.OrderRequests,
			StoreTransfers:    repos.StoreTransfers,
			StockDamages:      repos.StockDamages,
			AdHocPurchases:    repos.AdHocPurchases,
			Shipments:         repos.Shipments,
			FreightRecords:    repos.FreightRecords,
			NotificationState: repos.NotificationState,
			WorkflowDefs:      repos.WorkflowDefs,
			WorkflowInsts:     repos.WorkflowInsts,
			WorkflowTasks:     repos.WorkflowTasks,
		},
	)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		log.Printf("警告：启动时清理结算凭证目录失败: %v", err)
	}

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Recovery(), gin.Logger())

	rm := appRouter.NewManager(ctrl, tm, repos.Users, scopeResolver, db, engine)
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

func backfillLegacyProductCategories(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	type legacyRow struct {
		CategoryName string
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var rows []legacyRow
		if err := tx.Model(&entities.Product{}).
			Select("DISTINCT category_name").
			Where("category_name IS NOT NULL AND trim(category_name) <> ''").
			Scan(&rows).Error; err != nil {
			return err
		}

		for _, row := range rows {
			name := strings.TrimSpace(row.CategoryName)
			if name == "" {
				continue
			}
			category, err := ensureLegacyRootProductCategory(tx, name)
			if err != nil {
				return err
			}
			if err := tx.Model(&entities.Product{}).
				Where("(category_id IS NULL OR trim(category_id) = '') AND category_name = ?", name).
				Update("category_id", category.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ensureLegacyRootProductCategory(tx *gorm.DB, name string) (*entities.ProductCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("empty category name")
	}

	var item entities.ProductCategory
	err := tx.Where("parent_id IS NULL AND name = ?", name).
		First(&item).Error
	if err == nil {
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	item = entities.ProductCategory{
		ID:           uuid.NewString(),
		Code:         slugifyCategoryCode(name),
		Name:         name,
		Path:         "/" + slugifyCategoryCode(name),
		Depth:        0,
		CodingPrefix: slugifyCategoryCode(name),
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	var existed entities.ProductCategory
	if err := tx.Where("parent_id IS NULL AND code = ?", item.Code).First(&existed).Error; err == nil {
		if existed.Name == "" {
			existed.Name = name
			existed.UpdatedAt = now
			if saveErr := tx.Save(&existed).Error; saveErr != nil {
				return nil, saveErr
			}
		}
		return &existed, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func slugifyCategoryCode(name string) string {
	name = strings.TrimSpace(strings.ToUpper(name))
	if name == "" {
		return "CATEGORY"
	}
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	code := strings.Trim(b.String(), "-")
	if code == "" {
		return "CATEGORY"
	}
	return code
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

func seedSupplyChainData(db *gorm.DB, repos Repos) error {
	if db == nil {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		workflowDefs := repo.NewWorkflowDefinitionRepository(tx)
		if existing, err := workflowDefs.GetActiveByCode(context.Background(), "order_request"); err != nil {
			return err
		} else if existing == nil {
			body := entities.JSONValue{
				"code":       "order_request",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{
						"id":   "store_manager_review",
						"name": "店长初审",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "store_manager",
							"scope": "same_store",
						},
						"next": "biz_review",
					},
					{
						"id":   "biz_review",
						"name": "产品或运营业务审",
						"assignee": map[string]any{
							"type":      "role_based",
							"roles":     []string{"product_lead", "operations_lead"},
							"scope":     "global",
							"join_mode": "or",
						},
						"routes": []map[string]any{
							{"when": "context.total_amount_cents > 1000000", "to": "owner_approve"},
							{"when": "default", "to": "supply_chain_execute"},
						},
					},
					{
						"id":   "owner_approve",
						"name": "金额超阈值升级老板审",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "owner",
							"scope": "global",
						},
						"next": "supply_chain_execute",
					},
					{
						"id":   "supply_chain_execute",
						"name": "供应链执行",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "supply_chain_lead",
							"scope": "global",
						},
						"next": "__end__",
					},
				},
			}
			if err := workflowDefs.Create(context.Background(), &entities.WorkflowDefinition{
				ID:        uuid.NewString(),
				Code:      "order_request",
				Version:   1,
				Name:      "订货需求审批 v1",
				BodyJSON:  body,
				Status:    "active",
				CreatedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		for _, code := range []string{"store_transfer", "stock_damage", "ad_hoc_purchase"} {
			if existing, err := workflowDefs.GetActiveByCode(context.Background(), code); err != nil {
				return err
			} else if existing == nil {
				if err := workflowDefs.Create(context.Background(), &entities.WorkflowDefinition{
					ID:      uuid.NewString(),
					Code:    code,
					Version: 1,
					Name:    fmt.Sprintf("%s 审批 v1", code),
					BodyJSON: entities.JSONValue{
						"code":       code,
						"version":    1,
						"start_node": "store_manager_review",
						"nodes": []map[string]any{
							{
								"id":   "store_manager_review",
								"name": "店长初审",
								"assignee": map[string]any{
									"type":  "role_based",
									"role":  "store_manager",
									"scope": "same_store",
								},
								"next": "supply_chain_execute",
							},
							{
								"id":   "supply_chain_execute",
								"name": "供应链执行",
								"assignee": map[string]any{
									"type":  "role_based",
									"role":  "supply_chain_lead",
									"scope": "global",
								},
								"next": "__end__",
							},
						},
					},
					Status:    "active",
					CreatedAt: time.Now().UTC(),
				}); err != nil {
					return err
				}
			}
		}
		assetDefs := []entities.WorkflowDefinition{
			{
				ID:        uuid.NewString(),
				Code:      "asset_claim",
				Version:   1,
				Name:      "固定资产领用审批 v1",
				Status:    "active",
				CreatedAt: time.Now().UTC(),
				BodyJSON: entities.JSONValue{
					"code":       "asset_claim",
					"version":    1,
					"start_node": "store_manager_review",
					"nodes": []map[string]any{
						{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
						{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
					},
				},
			},
			{
				ID:        uuid.NewString(),
				Code:      "asset_repair",
				Version:   1,
				Name:      "固定资产维修审批 v1",
				Status:    "active",
				CreatedAt: time.Now().UTC(),
				BodyJSON: entities.JSONValue{
					"code":       "asset_repair",
					"version":    1,
					"start_node": "store_manager_review",
					"nodes": []map[string]any{
						{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "routes": []map[string]any{{"when": "context.estimated_cost_cents > 100000", "to": "admin_review"}, {"when": "default", "to": "__end__"}}},
						{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
					},
				},
			},
			{
				ID:        uuid.NewString(),
				Code:      "asset_scrap",
				Version:   1,
				Name:      "固定资产报废审批 v1",
				Status:    "active",
				CreatedAt: time.Now().UTC(),
				BodyJSON: entities.JSONValue{
					"code":       "asset_scrap",
					"version":    1,
					"start_node": "store_manager_review",
					"nodes": []map[string]any{
						{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
						{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "owner_approve"},
						{"id": "owner_approve", "name": "老板审批", "assignee": map[string]any{"type": "role_based", "role": "owner", "scope": "global"}, "next": "__end__"},
					},
				},
			},
		}
		for _, def := range assetDefs {
			if existing, err := workflowDefs.GetActiveByCode(context.Background(), def.Code); err != nil {
				return err
			} else if existing == nil {
				item := def
				if err := workflowDefs.Create(context.Background(), &item); err != nil {
					return err
				}
			}
		}

		warehouseRepo := repo.NewWarehouseRepository(tx)
		productRepo := repo.NewProductRepository(tx)
		orgRepo := repo.NewOrgNodeRepository(tx)
		storeRepo := repo.NewStoreRepository(tx)
		userRepo := repo.NewUserRepository(tx)
		membershipRepo := repo.NewUserStoreMembershipRepository(tx)

		warehouses := []entities.Warehouse{
			{ID: "wh_hq", Status: "active", Name: "总部中仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "wh_store_a", Status: "active", Name: "门店A仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "wh_store_b", Status: "active", Name: "门店B仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, wh := range warehouses {
			if got, err := warehouseRepo.GetByName(context.Background(), wh.Name); err != nil {
				return err
			} else if got == nil {
				item := wh
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		products := []entities.Product{
			{ID: "prod_supply_cola", Status: "active", Name: "供应链可乐", SKUCode: "SC-COLA", DefaultPurchasePriceCents: 320, DefaultSalePriceCents: 450, TaxMode: "EXCLUSIVE", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "prod_supply_water", Status: "active", Name: "供应链矿泉水", SKUCode: "SC-WATER", DefaultPurchasePriceCents: 180, DefaultSalePriceCents: 300, TaxMode: "EXCLUSIVE", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, product := range products {
			if got, err := productRepo.GetByID(context.Background(), product.ID); err != nil {
				return err
			} else if got == nil {
				item := product
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		orgNodes := []entities.OrgNode{
			{ID: "org_company", Kind: "company", Code: "company", Name: "CloudPSI 公司", Path: "/company", Depth: 0, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_region_east", ParentID: stringPtr("org_company"), Kind: "region", Code: "region-east", Name: "华东大区", Path: "/company/region-east", Depth: 1, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_store_a", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-a", Name: "门店A", Path: "/company/region-east/store-a", Depth: 2, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_store_b", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-b", Name: "门店B", Path: "/company/region-east/store-b", Depth: 2, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, node := range orgNodes {
			if got, err := orgRepo.GetByID(context.Background(), node.ID); err != nil {
				return err
			} else if got == nil {
				item := node
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		stores := []entities.Store{
			{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_store_a", Contact: "店A", Address: "Shanghai", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_store_b", Contact: "店B", Address: "Hangzhou", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, store := range stores {
			if got, err := storeRepo.GetByID(context.Background(), store.ID); err != nil {
				return err
			} else if got == nil {
				item := store
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		users := []entities.User{
			{ID: "owner_a", Status: "active", Email: "owner_a@cloudpsi.local", Nickname: "Owner A", Role: "owner", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "store_manager_a", Status: "active", Email: "store_manager_a@cloudpsi.local", Nickname: "Store Manager A", Role: "store_manager", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "store_clerk_a", Status: "active", Email: "store_clerk_a@cloudpsi.local", Nickname: "Store Clerk A", Role: "store_clerk", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "product_lead_a", Status: "active", Email: "product_lead_a@cloudpsi.local", Nickname: "Product Lead A", Role: "product_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "operations_lead_a", Status: "active", Email: "operations_lead_a@cloudpsi.local", Nickname: "Operations Lead A", Role: "operations_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "supply_chain_lead_a", Status: "active", Email: "supply_chain_lead_a@cloudpsi.local", Nickname: "Supply Chain Lead A", Role: "supply_chain_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
		}
		for _, user := range users {
			if got, err := userRepo.GetByID(context.Background(), user.ID); err != nil {
				return err
			} else if got == nil {
				item := user
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		memberships := []entities.UserStoreMembership{
			{ID: "usm_manager_store_a", UserID: "store_manager_a", OrgNodeID: "org_store_a", Role: "store_manager", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_clerk_store_a", UserID: "store_clerk_a", OrgNodeID: "org_store_a", Role: "store_clerk", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_manager_store_b", UserID: "store_manager_a", OrgNodeID: "org_store_b", Role: "store_manager", IsPrimary: false, CreatedAt: time.Now().UTC()},
			{ID: "usm_owner_company", UserID: "owner_a", OrgNodeID: "org_company", Role: "owner", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_product_company", UserID: "product_lead_a", OrgNodeID: "org_company", Role: "product_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_operations_company", UserID: "operations_lead_a", OrgNodeID: "org_company", Role: "operations_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_supply_company", UserID: "supply_chain_lead_a", OrgNodeID: "org_company", Role: "supply_chain_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
		}
		for _, membership := range memberships {
			if list, err := membershipRepo.ListByUserID(context.Background(), membership.UserID); err != nil {
				return err
			} else {
				found := false
				for _, item := range list {
					if item.OrgNodeID == membership.OrgNodeID && item.Role == membership.Role {
						found = true
						break
					}
				}
				if !found {
					item := membership
					if err := tx.Create(&item).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func stringPtr(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

var _ workflowdomain.Engine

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

package wire

import (
	"log"
	"net/http"

	"cloudpsi-backend/configs"
	authdomain "cloudpsi-backend/internal/domain/auth"
	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	sqlitebackup "cloudpsi-backend/internal/infrastructure/gateways/backup/sqlite"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	localstorage "cloudpsi-backend/internal/infrastructure/gateways/storage/local"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	appRouter "cloudpsi-backend/internal/interface/restful/router"
	authUC "cloudpsi-backend/internal/usecase/auth"
	backupUC "cloudpsi-backend/internal/usecase/backup"
	setattachmentUC "cloudpsi-backend/internal/usecase/settlementattachment"
	"gorm.io/gorm"
)

func provideHTTPServer(
	server *http.Server,
	cfg *configs.Config,
	services usecaseSet,
	tm *security.JWTService,
	oidcManager *authUC.Manager,
	db *gorm.DB,
	repos Repos,
	liveSyncBus livesync.Bus,
	authorization authdomain.Contract,
) *http.Server {
	scopeResolver := sqlite.NewScopeResolver(repos.Users, repos.OrgNodes, repos.Stores, repos.UserMemberships)
	fileStorage, err := storagegateway.NewService(localstorage.NewSettlementVoucherStorage(localstorage.SettlementVoucherConfig{
		UploadDir:    cfg.Upload.Dir,
		BackupDir:    cfg.Backup.Dir,
		MaxSizeBytes: cfg.Upload.MaxSizeBytes,
		OrphanTTL:    cfg.Upload.OrphanTTL,
	}))
	if err != nil {
		log.Printf("警告：文件存储初始化失败: %v", err)
	}
	backupEngine, err := sqlitebackup.NewEngine(db)
	if err != nil {
		log.Printf("警告：备份网关初始化失败: %v", err)
	}
	backupGateway, err := backupgateway.NewService(backupEngine)
	if err != nil {
		log.Printf("警告：备份服务初始化失败: %v", err)
	}
	backupService := backupUC.NewService(repos.Querier, backupGateway, fileStorage)
	settlementAttachmentService := setattachmentUC.NewService(fileStorage, backupService)

	ctrl := controllers.NewControllers(
		services.authSvc,
		services.aiQuerySvc,
		services.convSvc,
		services.piSvc,
		services.prSvc,
		services.soSvc,
		services.srSvc,
		services.scSvc,
		services.saSvc,
		services.assetSvc,
		services.freightSvc,
		services.orderRequestSvc,
		services.storeTransferSvc,
		services.stockDamageSvc,
		services.adHocPurchaseSvc,
		services.shipmentSvc,
		services.workflowEngine,
		services.auditSvc,
		services.settlementSvc,
		services.userAdminSvc,
		tm,
		oidcManager,
		db,
		cfg.Freight.OverdueThreshold,
		liveSyncBus,
		services.adminConsoleSvc,
		services.dashboardSvc,
		services.biSvc,
		services.inventorySvc,
		services.masterDataSvc,
		backupService,
		settlementAttachmentService,
		scopeResolver,
	)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		log.Printf("警告：启动时清理结算凭证目录失败: %v", err)
	}

	rm := appRouter.NewManager(server, ctrl, tm, repos.Users, repos.Querier, scopeResolver, authorization)
	return rm.Setup()
}

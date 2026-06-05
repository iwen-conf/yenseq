package wire

import (
	"log"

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
	authService "cloudpsi-backend/internal/usecase/auth"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"gorm.io/gorm"
)

func newScopeResolver(repos repositorySet) authdomain.ScopeResolver {
	return sqlite.NewScopeResolver(repos.users, repos.orgNodes, repos.stores, repos.userMemberships)
}

func newControllers(
	cfg *configs.Config,
	services usecaseSet,
	tm *security.JWTService,
	oidcManager *authService.Manager,
	db *gorm.DB,
	repos repositorySet,
	liveSyncBus livesync.Bus,
	scopeResolver authdomain.ScopeResolver,
) *controllers.Controllers {
	fileStorage, err := storagegateway.NewService(localstorage.NewSettlementVoucherStorage(localstorage.SettlementVoucherConfig{
		UploadDir:    cfg.Upload.Dir,
		BackupDir:    cfg.Backup.Dir,
		MaxSizeBytes: cfg.Upload.MaxSizeBytes,
		OrphanTTL:    cfg.Upload.OrphanTTL,
	}))
	if err != nil {
		log.Printf("警告：文件存储初始化失败: %v", err)
	}
	var backupGateway backupgateway.Contract
	if db == nil {
		log.Printf("警告：备份数据库连接未配置")
	} else {
		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("警告：备份数据库连接初始化失败: %v", err)
		} else {
			backupEngine, err := sqlitebackup.NewEngine(sqlDB, cfg.Database.SQLiteDSN)
			if err != nil {
				log.Printf("警告：备份网关初始化失败: %v", err)
			} else {
				backupGateway, err = backupgateway.NewService(backupEngine)
				if err != nil {
					log.Printf("警告：备份服务初始化失败: %v", err)
				}
			}
		}
	}
	backupSvc := backupService.New(repos.querier, backupGateway, fileStorage)
	settlementAttachmentSvc := setattachmentService.New(fileStorage, backupSvc)

	ctrl := controllers.New(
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
		cfg.Freight.OverdueThreshold,
		liveSyncBus,
		services.adminConsoleSvc,
		services.dashboardSvc,
		services.biSvc,
		services.inventorySvc,
		services.masterDataSvc,
		backupSvc,
		settlementAttachmentSvc,
		scopeResolver,
	)
	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		log.Printf("警告：启动时清理结算凭证目录失败: %v", err)
	}

	return ctrl
}

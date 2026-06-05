package wire

import (
	"errors"
	"fmt"

	"cloudpsi-backend/configs"
	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	sqlitebackup "cloudpsi-backend/internal/infrastructure/gateways/backup/sqlite"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"gorm.io/gorm"
)

func newBackupUsecases(cfg *configs.Config, db *gorm.DB, repos repositorySet, fileStorage storagegateway.Contract) (backupService.Contract, setattachmentService.Contract, error) {
	if fileStorage == nil {
		return nil, nil, errors.New("settlement attachment storage not configured")
	}
	if cfg.Database.PostgresEnabled() {
		backupSvc := backupService.New(repos.querier, nil, fileStorage)
		return backupSvc, setattachmentService.New(fileStorage, backupSvc), nil
	}
	if db == nil {
		return nil, nil, errors.New("backup database connection not configured")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("init backup database connection failed: %w", err)
	}
	backupEngine, err := sqlitebackup.NewEngine(sqlDB, cfg.Database.SQLiteDSN)
	if err != nil {
		return nil, nil, fmt.Errorf("init backup gateway failed: %w", err)
	}
	backupGateway, err := backupgateway.NewService(backupEngine)
	if err != nil {
		return nil, nil, fmt.Errorf("init backup service failed: %w", err)
	}
	backupSvc := backupService.New(repos.querier, backupGateway, fileStorage)
	return backupSvc, setattachmentService.New(fileStorage, backupSvc), nil
}

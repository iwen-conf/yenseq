package wire

import (
	"context"
	"errors"
	"time"

	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"cloudpsi-backend/internal/usecase/shared"
	wechatnotifyService "cloudpsi-backend/internal/usecase/wechatnotify"
)

type aiModelLister struct{}

func (aiModelLister) ListModels(ctx context.Context, settings shared.AISettings) ([]string, error) {
	return llmclient.ListModels(ctx, llmclient.Config{
		Provider: settings.Protocol,
		Endpoint: settings.BaseURL,
		Model:    settings.Model,
		APIKey:   settings.APIKey,
	}, nil)
}

type tokenCacheAdapter struct {
	cache cacheinfra.Contract
}

func (a tokenCacheAdapter) GetJSON(ctx context.Context, key string, dst any) error {
	if a.cache == nil {
		return wechatnotifyService.ErrTokenCacheMiss
	}
	err := a.cache.GetJSON(ctx, key, dst)
	if errors.Is(err, cacheinfra.ErrCacheMiss) {
		return wechatnotifyService.ErrTokenCacheMiss
	}
	return err
}

func (a tokenCacheAdapter) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	if a.cache == nil {
		return nil
	}
	return a.cache.SetJSON(ctx, key, value, ttl)
}

func (a tokenCacheAdapter) Delete(ctx context.Context, keys ...string) error {
	if a.cache == nil {
		return nil
	}
	return a.cache.Delete(ctx, keys...)
}

type backupGatewayAdapter struct {
	gateway backupgateway.Contract
}

func (a backupGatewayAdapter) Info(ctx context.Context) (*backupService.DatabaseInfo, error) {
	info, err := a.gateway.Info(ctx)
	if err != nil || info == nil {
		return nil, err
	}
	return &backupService.DatabaseInfo{
		Path:        info.Path,
		DisplayPath: info.DisplayPath,
		SizeBytes:   info.SizeBytes,
		DriverName:  info.DriverName,
	}, nil
}

func (a backupGatewayAdapter) Snapshot(ctx context.Context, targetPath string) error {
	return a.gateway.Snapshot(ctx, targetPath)
}

type storageGatewayAdapter struct {
	gateway storagegateway.Contract
}

func (a storageGatewayAdapter) SettlementVoucherDir() string {
	return a.gateway.SettlementVoucherDir()
}

func (a storageGatewayAdapter) BackupDir() string {
	return a.gateway.BackupDir()
}

func (a storageGatewayAdapter) CreateBackupWorkspace(ctx context.Context) (*backupService.BackupWorkspace, error) {
	workspace, err := a.gateway.CreateBackupWorkspace(ctx)
	if err != nil || workspace == nil {
		return nil, err
	}
	return &backupService.BackupWorkspace{Path: workspace.Path}, nil
}

func (a storageGatewayAdapter) RemoveBackupWorkspace(ctx context.Context, path string) error {
	return a.gateway.RemoveBackupWorkspace(ctx, path)
}

func (a storageGatewayAdapter) SaveBackupArchive(ctx context.Context, req backupService.SaveBackupArchiveRequest) (*backupService.SavedBackupArchiveFile, error) {
	saved, err := a.gateway.SaveBackupArchive(ctx, storagegateway.SaveBackupArchiveRequest{
		SourcePath: req.SourcePath,
		Filename:   req.Filename,
	})
	if errors.Is(err, storagegateway.ErrBackupDirNotConfigured) {
		return nil, backupService.ErrBackupDirNotConfigured
	}
	if err != nil || saved == nil {
		return nil, err
	}
	return &backupService.SavedBackupArchiveFile{
		Path:      saved.Path,
		Filename:  saved.Filename,
		SizeBytes: saved.SizeBytes,
	}, nil
}

func (a storageGatewayAdapter) StoreSettlementVoucher(ctx context.Context, req setattachmentService.StoreSettlementVoucherRequest) (*setattachmentService.StoredSettlementVoucher, error) {
	stored, err := a.gateway.StoreSettlementVoucher(ctx, storagegateway.StoreSettlementVoucherRequest{
		Header:       req.Header,
		OriginalName: req.OriginalName,
		Extension:    req.Extension,
	})
	if errors.Is(err, storagegateway.ErrCapacityExceeded) {
		return nil, setattachmentService.ErrStorageCapacityExceeded
	}
	if err != nil || stored == nil {
		return nil, err
	}
	return &setattachmentService.StoredSettlementVoucher{
		StoredName: stored.StoredName,
		Path:       stored.Path,
		SizeBytes:  stored.SizeBytes,
	}, nil
}

func (a storageGatewayAdapter) GetSettlementVoucher(ctx context.Context, storedName string) (*setattachmentService.SettlementVoucherFile, error) {
	file, err := a.gateway.GetSettlementVoucher(ctx, storedName)
	if errors.Is(err, storagegateway.ErrNotFound) {
		return nil, setattachmentService.ErrAttachmentNotFound
	}
	if err != nil || file == nil {
		return nil, err
	}
	return &setattachmentService.SettlementVoucherFile{
		StoredName: file.StoredName,
		Path:       file.Path,
		SizeBytes:  file.SizeBytes,
	}, nil
}

func (a storageGatewayAdapter) SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error {
	return a.gateway.SweepSettlementVouchers(ctx, now, referenced)
}

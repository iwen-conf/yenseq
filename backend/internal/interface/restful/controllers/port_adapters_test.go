package controllers

import (
	"context"
	"errors"
	"time"

	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
)

type testBackupGatewayAdapter struct {
	gateway backupgateway.Contract
}

func (a testBackupGatewayAdapter) Info(ctx context.Context) (*backupService.DatabaseInfo, error) {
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

func (a testBackupGatewayAdapter) Snapshot(ctx context.Context, targetPath string) error {
	return a.gateway.Snapshot(ctx, targetPath)
}

type testStorageGatewayAdapter struct {
	gateway storagegateway.Contract
}

func (a testStorageGatewayAdapter) SettlementVoucherDir() string {
	return a.gateway.SettlementVoucherDir()
}

func (a testStorageGatewayAdapter) BackupDir() string {
	return a.gateway.BackupDir()
}

func (a testStorageGatewayAdapter) CreateBackupWorkspace(ctx context.Context) (*backupService.BackupWorkspace, error) {
	workspace, err := a.gateway.CreateBackupWorkspace(ctx)
	if err != nil || workspace == nil {
		return nil, err
	}
	return &backupService.BackupWorkspace{Path: workspace.Path}, nil
}

func (a testStorageGatewayAdapter) RemoveBackupWorkspace(ctx context.Context, path string) error {
	return a.gateway.RemoveBackupWorkspace(ctx, path)
}

func (a testStorageGatewayAdapter) SaveBackupArchive(ctx context.Context, req backupService.SaveBackupArchiveRequest) (*backupService.SavedBackupArchiveFile, error) {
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

func (a testStorageGatewayAdapter) StoreSettlementVoucher(ctx context.Context, req setattachmentService.StoreSettlementVoucherRequest) (*setattachmentService.StoredSettlementVoucher, error) {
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

func (a testStorageGatewayAdapter) GetSettlementVoucher(ctx context.Context, storedName string) (*setattachmentService.SettlementVoucherFile, error) {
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

func (a testStorageGatewayAdapter) SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error {
	return a.gateway.SweepSettlementVouchers(ctx, now, referenced)
}

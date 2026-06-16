package backup

import (
	"context"
	"errors"
)

var ErrBackupDirNotConfigured = errors.New("backup directory not configured")

type DatabaseInfo struct {
	Path        string
	DisplayPath string
	SizeBytes   int64
	DriverName  string
}

type BackupGateway interface {
	Info(context.Context) (*DatabaseInfo, error)
	Snapshot(context.Context, string) error
}

type BackupWorkspace struct {
	Path string
}

type SaveBackupArchiveRequest struct {
	SourcePath string
	Filename   string
}

type SavedBackupArchiveFile struct {
	Path      string
	Filename  string
	SizeBytes int64
}

type StorageGateway interface {
	SettlementVoucherDir() string
	BackupDir() string
	CreateBackupWorkspace(ctx context.Context) (*BackupWorkspace, error)
	RemoveBackupWorkspace(ctx context.Context, path string) error
	SaveBackupArchive(ctx context.Context, req SaveBackupArchiveRequest) (*SavedBackupArchiveFile, error)
}

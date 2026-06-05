package storage

import (
	"context"
	"errors"
	"mime/multipart"
	"time"
)

var (
	ErrInvalidFile            = errors.New("invalid file")
	ErrCapacityExceeded       = errors.New("storage capacity exceeded")
	ErrNotFound               = errors.New("file not found")
	ErrBackupDirNotConfigured = errors.New("backup directory not configured")
)

type StoreSettlementVoucherRequest struct {
	Header       *multipart.FileHeader
	OriginalName string
	Extension    string
}

type StoredSettlementVoucher struct {
	StoredName string
	Path       string
	SizeBytes  int64
}

type SettlementVoucherFile struct {
	StoredName string
	Path       string
	SizeBytes  int64
}

type BackupWorkspace struct {
	Path string
}

type SaveBackupArchiveRequest struct {
	SourcePath string
	Filename   string
}

type SavedBackupArchive struct {
	Path      string
	Filename  string
	SizeBytes int64
}

type Contract interface {
	SettlementVoucherDir() string
	StoreSettlementVoucher(ctx context.Context, req StoreSettlementVoucherRequest) (*StoredSettlementVoucher, error)
	GetSettlementVoucher(ctx context.Context, storedName string) (*SettlementVoucherFile, error)
	SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error
	BackupDir() string
	CreateBackupWorkspace(ctx context.Context) (*BackupWorkspace, error)
	RemoveBackupWorkspace(ctx context.Context, path string) error
	SaveBackupArchive(ctx context.Context, req SaveBackupArchiveRequest) (*SavedBackupArchive, error)
}

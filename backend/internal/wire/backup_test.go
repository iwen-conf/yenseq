package wire

import (
	"context"
	"errors"
	"testing"

	"cloudpsi-backend/configs"
	backupService "cloudpsi-backend/internal/usecase/backup"
)

func TestNewBackupUsecasesRequiresDatabase(t *testing.T) {
	cfg := &configs.Config{
		Upload: configs.UploadConfig{
			Dir:          t.TempDir(),
			MaxSizeBytes: 1024,
		},
		Backup: configs.BackupConfig{
			Dir: t.TempDir(),
		},
	}

	storage, err := newSettlementAttachmentStorage(cfg)
	if err != nil {
		t.Fatalf("init storage: %v", err)
	}

	_, _, err = newBackupUsecases(cfg, nil, repositorySet{}, storage)
	if err == nil {
		t.Fatal("expected missing database error")
	}
	if err.Error() != "backup database connection not configured" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewBackupUsecasesRequiresAttachmentStorage(t *testing.T) {
	cfg := &configs.Config{}

	_, _, err := newBackupUsecases(cfg, nil, repositorySet{}, nil)
	if err == nil {
		t.Fatal("expected missing storage error")
	}
	if err.Error() != "settlement attachment storage not configured" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewBackupUsecasesPostgresKeepsAttachmentStorageWithoutSQLiteBackup(t *testing.T) {
	cfg := &configs.Config{
		Database: configs.DatabaseConfig{
			PostgresDSN: "postgres://cloudpsi@example.com/cloudpsi",
		},
		Upload: configs.UploadConfig{
			Dir:          t.TempDir(),
			MaxSizeBytes: 1024,
		},
		Backup: configs.BackupConfig{
			Dir: t.TempDir(),
		},
	}

	storage, err := newSettlementAttachmentStorage(cfg)
	if err != nil {
		t.Fatalf("init storage: %v", err)
	}

	backup, attachments, err := newBackupUsecases(cfg, nil, repositorySet{}, storage)
	if err != nil {
		t.Fatalf("expected postgres backup wiring to succeed without sqlite db, got %v", err)
	}
	if backup == nil {
		t.Fatal("expected backup service facade to be initialized")
	}
	if attachments == nil || attachments.Directory() == "" {
		t.Fatalf("expected settlement attachment storage to be initialized, got %#v", attachments)
	}
	if _, err := backup.Manifest(context.Background()); !errors.Is(err, backupService.ErrBackupUnavailable) {
		t.Fatalf("expected unavailable backup error, got %v", err)
	}
	if referenced, err := backup.ReferencedAttachmentFiles(context.Background()); err != nil || len(referenced) != 0 {
		t.Fatalf("expected empty referenced files without repository querier, got %v, %v", referenced, err)
	}
}

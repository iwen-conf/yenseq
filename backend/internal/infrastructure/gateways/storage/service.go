package storage

import (
	"context"
	"time"
)

func (s *Service) SettlementVoucherDir() string {
	return s.engine.SettlementVoucherDir()
}

func (s *Service) StoreSettlementVoucher(ctx context.Context, req StoreSettlementVoucherRequest) (*StoredSettlementVoucher, error) {
	return s.engine.StoreSettlementVoucher(ctx, req)
}

func (s *Service) GetSettlementVoucher(ctx context.Context, storedName string) (*SettlementVoucherFile, error) {
	return s.engine.GetSettlementVoucher(ctx, storedName)
}

func (s *Service) SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error {
	return s.engine.SweepSettlementVouchers(ctx, now, referenced)
}

func (s *Service) BackupDir() string {
	return s.engine.BackupDir()
}

func (s *Service) CreateBackupWorkspace(ctx context.Context) (*BackupWorkspace, error) {
	return s.engine.CreateBackupWorkspace(ctx)
}

func (s *Service) RemoveBackupWorkspace(ctx context.Context, path string) error {
	return s.engine.RemoveBackupWorkspace(ctx, path)
}

func (s *Service) SaveBackupArchive(ctx context.Context, req SaveBackupArchiveRequest) (*SavedBackupArchive, error) {
	return s.engine.SaveBackupArchive(ctx, req)
}

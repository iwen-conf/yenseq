package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloudpsi-backend/internal/infrastructure/gateways/storage"
	"github.com/google/uuid"
)

const (
	defaultRootDir     = "cloudpsi-uploads"
	voucherSubdir      = "settlement-vouchers"
	defaultMaxBytes    = 200 << 20
	defaultOrphanTTL   = 24 * time.Hour
	voucherFilePattern = "voucher-%s%s"
	backupWorkPrefix   = "cloudpsi-backup-"
)

type SettlementVoucherConfig struct {
	UploadDir    string
	BackupDir    string
	MaxSizeBytes int64
	OrphanTTL    time.Duration
}

type SettlementVoucherStorage struct {
	rootDir    string
	backupDir  string
	maxBytes   int64
	orphanTTL  time.Duration
	voucherDir string
}

var _ storage.Engine = (*SettlementVoucherStorage)(nil)

func NewSettlementVoucherStorage(cfg SettlementVoucherConfig) *SettlementVoucherStorage {
	rootDir := strings.TrimSpace(cfg.UploadDir)
	if rootDir == "" {
		rootDir = filepath.Join(os.TempDir(), defaultRootDir)
	}
	backupDir := strings.TrimSpace(cfg.BackupDir)
	if backupDir != "" {
		backupDir = filepath.Clean(backupDir)
	}
	maxBytes := cfg.MaxSizeBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxBytes
	}
	orphanTTL := cfg.OrphanTTL
	if orphanTTL <= 0 {
		orphanTTL = defaultOrphanTTL
	}
	return &SettlementVoucherStorage{
		rootDir:    filepath.Clean(rootDir),
		backupDir:  backupDir,
		maxBytes:   maxBytes,
		orphanTTL:  orphanTTL,
		voucherDir: filepath.Join(filepath.Clean(rootDir), voucherSubdir),
	}
}

func (s *SettlementVoucherStorage) SettlementVoucherDir() string {
	if s == nil {
		return filepath.Join(os.TempDir(), defaultRootDir, voucherSubdir)
	}
	return s.voucherDir
}

func (s *SettlementVoucherStorage) StoreSettlementVoucher(ctx context.Context, req storage.StoreSettlementVoucherRequest) (*storage.StoredSettlementVoucher, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s == nil || req.Header == nil || req.Header.Size <= 0 {
		return nil, storage.ErrInvalidFile
	}
	ext := strings.ToLower(strings.TrimSpace(req.Extension))
	if ext == "" {
		ext = strings.ToLower(filepath.Ext(req.OriginalName))
	}
	if ext == "" || strings.ContainsAny(ext, `/\`) {
		return nil, storage.ErrInvalidFile
	}

	targetDir := s.SettlementVoucherDir()
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	if exceeds, err := s.exceedsCapacity(req.Header.Size); err != nil {
		return nil, err
	} else if exceeds {
		return nil, storage.ErrCapacityExceeded
	}

	src, err := req.Header.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()

	storedName := fmt.Sprintf(voucherFilePattern, uuid.NewString(), ext)
	targetPath := filepath.Join(targetDir, storedName)
	dst, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	written, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(targetPath)
		return nil, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(targetPath)
		return nil, closeErr
	}
	return &storage.StoredSettlementVoucher{
		StoredName: storedName,
		Path:       targetPath,
		SizeBytes:  written,
	}, nil
}

func (s *SettlementVoucherStorage) GetSettlementVoucher(ctx context.Context, storedName string) (*storage.SettlementVoucherFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	storedName = filepath.Base(strings.TrimSpace(storedName))
	if s == nil || storedName == "" || storedName == "." {
		return nil, storage.ErrNotFound
	}
	targetPath := filepath.Join(s.SettlementVoucherDir(), storedName)
	info, err := os.Stat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, storage.ErrNotFound
		}
		return nil, err
	}
	if info.IsDir() {
		return nil, storage.ErrNotFound
	}
	return &storage.SettlementVoucherFile{
		StoredName: storedName,
		Path:       targetPath,
		SizeBytes:  info.Size(),
	}, nil
}

func (s *SettlementVoucherStorage) SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s == nil {
		return nil
	}
	entries, err := os.ReadDir(s.SettlementVoucherDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, ok := referenced[name]; ok {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if now.Sub(info.ModTime()) < s.orphanTTL {
			continue
		}
		if err := os.Remove(filepath.Join(s.SettlementVoucherDir(), name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *SettlementVoucherStorage) BackupDir() string {
	if s == nil {
		return ""
	}
	return s.backupDir
}

func (s *SettlementVoucherStorage) CreateBackupWorkspace(ctx context.Context) (*storage.BackupWorkspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	baseDir := s.root()
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	path, err := os.MkdirTemp(baseDir, backupWorkPrefix)
	if err != nil {
		return nil, err
	}
	return &storage.BackupWorkspace{Path: path}, nil
}

func (s *SettlementVoucherStorage) RemoveBackupWorkspace(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path = filepath.Clean(strings.TrimSpace(path))
	if path == "" || path == "." {
		return nil
	}
	baseDir := s.root()
	if !strings.HasPrefix(filepath.Base(path), backupWorkPrefix) {
		return nil
	}
	if err := ensureInsideDir(baseDir, path); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *SettlementVoucherStorage) SaveBackupArchive(ctx context.Context, req storage.SaveBackupArchiveRequest) (*storage.SavedBackupArchive, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	backupDir := strings.TrimSpace(s.BackupDir())
	if backupDir == "" || backupDir == "." {
		return nil, storage.ErrBackupDirNotConfigured
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return nil, err
	}

	filename := filepath.Base(strings.TrimSpace(req.Filename))
	if filename == "" || filename == "." {
		filename = buildBackupArchiveFilename(time.Now().UTC())
	}

	source, err := os.Open(req.SourcePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = source.Close() }()

	tmpFile, err := os.CreateTemp(backupDir, "."+backupWorkPrefix+"*.tmp")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	sizeBytes, copyErr := io.Copy(tmpFile, source)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	_ = os.Chmod(tmpPath, 0o644)

	var lastErr error
	for attempt := 0; attempt < 100; attempt++ {
		candidate := backupArchiveFilenameCandidate(filename, attempt)
		targetPath := filepath.Join(backupDir, candidate)
		if err := os.Link(tmpPath, targetPath); err == nil {
			return &storage.SavedBackupArchive{
				Path:      targetPath,
				Filename:  candidate,
				SizeBytes: sizeBytes,
			}, nil
		} else if errors.Is(err, os.ErrExist) {
			lastErr = err
			continue
		} else {
			return nil, err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("backup filename exhausted: %s", filename)
	}
	return nil, lastErr
}

func (s *SettlementVoucherStorage) exceedsCapacity(incomingSize int64) (bool, error) {
	if s == nil || s.maxBytes <= 0 {
		return false, nil
	}
	var total int64
	entries, err := os.ReadDir(s.SettlementVoucherDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return incomingSize > s.maxBytes, nil
		}
		return false, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return false, err
		}
		total += info.Size()
	}
	return total+incomingSize > s.maxBytes, nil
}

func (s *SettlementVoucherStorage) root() string {
	if s == nil || strings.TrimSpace(s.rootDir) == "" {
		return filepath.Join(os.TempDir(), defaultRootDir)
	}
	return s.rootDir
}

func ensureInsideDir(baseDir string, targetPath string) error {
	base, err := filepath.Abs(baseDir)
	if err != nil {
		return err
	}
	target, err := filepath.Abs(targetPath)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return err
	}
	if rel == "." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return fmt.Errorf("path %q escapes %q", targetPath, baseDir)
	}
	return nil
}

func buildBackupArchiveFilename(now time.Time) string {
	return fmt.Sprintf("cloudpsi-backup-%s.zip", now.UTC().Format("20060102T150405Z"))
}

func backupArchiveFilenameCandidate(filename string, attempt int) string {
	if attempt <= 0 {
		return filename
	}
	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s-%02d%s", stem, attempt, ext)
}

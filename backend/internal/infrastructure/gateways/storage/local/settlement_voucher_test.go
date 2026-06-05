package local

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/infrastructure/gateways/storage"
)

func voucherFileHeader(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest("POST", "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(int64(body.Len() + 1024)); err != nil {
		t.Fatalf("parse multipart form: %v", err)
	}
	files := req.MultipartForm.File["file"]
	if len(files) != 1 {
		t.Fatalf("expected one file, got %d", len(files))
	}
	return files[0]
}

func TestSettlementVoucherStorageStoreAndGet(t *testing.T) {
	t.Parallel()

	store := NewSettlementVoucherStorage(SettlementVoucherConfig{
		UploadDir:    t.TempDir(),
		MaxSizeBytes: 1024,
		OrphanTTL:    time.Hour,
	})

	content := []byte("voucher-content")
	stored, err := store.StoreSettlementVoucher(context.Background(), storage.StoreSettlementVoucherRequest{
		Header:       voucherFileHeader(t, "proof.pdf", content),
		OriginalName: "proof.pdf",
		Extension:    ".pdf",
	})
	if err != nil {
		t.Fatalf("store voucher: %v", err)
	}
	if !strings.HasPrefix(stored.StoredName, "voucher-") || !strings.HasSuffix(stored.StoredName, ".pdf") {
		t.Fatalf("unexpected stored name %q", stored.StoredName)
	}
	if filepath.Dir(stored.Path) != store.SettlementVoucherDir() {
		t.Fatalf("expected stored path inside voucher dir, got %q", stored.Path)
	}
	if stored.SizeBytes != int64(len(content)) {
		t.Fatalf("expected size %d, got %d", len(content), stored.SizeBytes)
	}

	reloaded, err := store.GetSettlementVoucher(context.Background(), stored.StoredName)
	if err != nil {
		t.Fatalf("get voucher: %v", err)
	}
	if reloaded.Path != stored.Path || reloaded.SizeBytes != stored.SizeBytes {
		t.Fatalf("unexpected reloaded voucher: %+v", reloaded)
	}
	body, err := os.ReadFile(reloaded.Path)
	if err != nil {
		t.Fatalf("read stored voucher: %v", err)
	}
	if !bytes.Equal(body, content) {
		t.Fatalf("unexpected stored body %q", string(body))
	}
}

func TestSettlementVoucherStorageRejectsCapacityExceeded(t *testing.T) {
	t.Parallel()

	store := NewSettlementVoucherStorage(SettlementVoucherConfig{
		UploadDir:    t.TempDir(),
		MaxSizeBytes: 4,
	})

	_, err := store.StoreSettlementVoucher(context.Background(), storage.StoreSettlementVoucherRequest{
		Header:       voucherFileHeader(t, "proof.pdf", []byte("too-large")),
		OriginalName: "proof.pdf",
		Extension:    ".pdf",
	})
	if !errors.Is(err, storage.ErrCapacityExceeded) {
		t.Fatalf("expected capacity error, got %v", err)
	}
}

func TestSettlementVoucherStorageGetMissing(t *testing.T) {
	t.Parallel()

	store := NewSettlementVoucherStorage(SettlementVoucherConfig{UploadDir: t.TempDir()})

	if _, err := store.GetSettlementVoucher(context.Background(), "missing.pdf"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestSettlementVoucherStorageSweepOrphans(t *testing.T) {
	t.Parallel()

	store := NewSettlementVoucherStorage(SettlementVoucherConfig{
		UploadDir: t.TempDir(),
		OrphanTTL: time.Hour,
	})
	if err := os.MkdirAll(store.SettlementVoucherDir(), 0o755); err != nil {
		t.Fatalf("mkdir voucher dir: %v", err)
	}

	oldOrphan := filepath.Join(store.SettlementVoucherDir(), "voucher-old-orphan.pdf")
	oldReferenced := filepath.Join(store.SettlementVoucherDir(), "voucher-old-referenced.pdf")
	recent := filepath.Join(store.SettlementVoucherDir(), "voucher-recent.pdf")
	for _, path := range []string{oldOrphan, oldReferenced, recent} {
		if err := os.WriteFile(path, []byte("voucher"), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	oldTime := time.Now().Add(-2 * time.Hour)
	for _, path := range []string{oldOrphan, oldReferenced} {
		if err := os.Chtimes(path, oldTime, oldTime); err != nil {
			t.Fatalf("set old time for %s: %v", path, err)
		}
	}

	err := store.SweepSettlementVouchers(context.Background(), time.Now(), map[string]struct{}{
		filepath.Base(oldReferenced): {},
	})
	if err != nil {
		t.Fatalf("sweep vouchers: %v", err)
	}
	if _, err := os.Stat(oldOrphan); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected old orphan removed, stat err=%v", err)
	}
	for _, path := range []string{oldReferenced, recent} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s to remain: %v", path, err)
		}
	}
}

func TestSettlementVoucherStorageCreatesAndRemovesBackupWorkspace(t *testing.T) {
	t.Parallel()

	uploadDir := t.TempDir()
	store := NewSettlementVoucherStorage(SettlementVoucherConfig{UploadDir: uploadDir})

	workspace, err := store.CreateBackupWorkspace(context.Background())
	if err != nil {
		t.Fatalf("create backup workspace: %v", err)
	}
	if filepath.Dir(workspace.Path) != uploadDir || !strings.HasPrefix(filepath.Base(workspace.Path), backupWorkPrefix) {
		t.Fatalf("unexpected workspace path %q", workspace.Path)
	}
	if err := os.WriteFile(filepath.Join(workspace.Path, "archive.zip"), []byte("archive"), 0o644); err != nil {
		t.Fatalf("write workspace file: %v", err)
	}

	if err := store.RemoveBackupWorkspace(context.Background(), workspace.Path); err != nil {
		t.Fatalf("remove backup workspace: %v", err)
	}
	if _, err := os.Stat(workspace.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected workspace removed, stat err=%v", err)
	}
}

func TestSettlementVoucherStorageSavesBackupArchiveWithCollisionSuffix(t *testing.T) {
	t.Parallel()

	backupDir := t.TempDir()
	store := NewSettlementVoucherStorage(SettlementVoucherConfig{
		UploadDir: t.TempDir(),
		BackupDir: backupDir,
	})
	sourcePath := filepath.Join(t.TempDir(), "source.zip")
	content := []byte("archive-content")
	if err := os.WriteFile(sourcePath, content, 0o644); err != nil {
		t.Fatalf("write source archive: %v", err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, "cloudpsi-backup-test.zip"), []byte("existing"), 0o644); err != nil {
		t.Fatalf("write existing archive: %v", err)
	}

	saved, err := store.SaveBackupArchive(context.Background(), storage.SaveBackupArchiveRequest{
		SourcePath: sourcePath,
		Filename:   "cloudpsi-backup-test.zip",
	})
	if err != nil {
		t.Fatalf("save backup archive: %v", err)
	}
	if saved.Filename != "cloudpsi-backup-test-01.zip" {
		t.Fatalf("unexpected saved filename %q", saved.Filename)
	}
	if filepath.Dir(saved.Path) != backupDir {
		t.Fatalf("expected saved path inside %q, got %q", backupDir, saved.Path)
	}
	if saved.SizeBytes != int64(len(content)) {
		t.Fatalf("expected saved size %d, got %d", len(content), saved.SizeBytes)
	}
	body, err := os.ReadFile(saved.Path)
	if err != nil {
		t.Fatalf("read saved archive: %v", err)
	}
	if !bytes.Equal(body, content) {
		t.Fatalf("unexpected saved body %q", string(body))
	}
}

func TestSettlementVoucherStorageRequiresBackupDir(t *testing.T) {
	t.Parallel()

	store := NewSettlementVoucherStorage(SettlementVoucherConfig{UploadDir: t.TempDir()})
	_, err := store.SaveBackupArchive(context.Background(), storage.SaveBackupArchiveRequest{
		SourcePath: filepath.Join(t.TempDir(), "missing.zip"),
		Filename:   "cloudpsi-backup.zip",
	})
	if !errors.Is(err, storage.ErrBackupDirNotConfigured) {
		t.Fatalf("expected backup dir error, got %v", err)
	}
}

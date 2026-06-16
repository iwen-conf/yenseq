package controllers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	sqlitebackup "cloudpsi-backend/internal/infrastructure/gateways/backup/sqlite"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	localstorage "cloudpsi-backend/internal/infrastructure/gateways/storage/local"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setService "cloudpsi-backend/internal/usecase/settlement"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func openFileControllerTestDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "cloudpsi-backup-test.db")
	db, err := openSQLiteFileDB(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return db, dbPath
}

func TestPreviewBackupRestoreReturnsManifest(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	body, contentType := multipartBackupArchive(t, "cloudpsi-backup.zip", true)
	ctrl := &Controllers{}
	router := gin.New()
	router.POST("/admin/backups/restore-preview", ctrl.PreviewBackupRestore)

	req := httptest.NewRequest(http.MethodPost, "/admin/backups/restore-preview", body)
	req.Header.Set("Content-Type", contentType)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Data backupRestorePreview `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !payload.Data.Ready || payload.Data.AttachmentCount != 1 || payload.Data.Database.EntryName != backupService.DatabaseEntryName {
		t.Fatalf("unexpected restore preview: %+v", payload.Data)
	}
}

func TestPreviewBackupRestoreRejectsArchiveWithoutDatabase(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	body, contentType := multipartBackupArchive(t, "cloudpsi-backup.zip", false)
	ctrl := &Controllers{}
	router := gin.New()
	router.POST("/admin/backups/restore-preview", ctrl.PreviewBackupRestore)

	req := httptest.NewRequest(http.MethodPost, "/admin/backups/restore-preview", body)
	req.Header.Set("Content-Type", contentType)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "database.sqlite3") {
		t.Fatalf("expected missing database message, got %s", resp.Body.String())
	}
}

func multipartBackupArchive(t *testing.T, filename string, includeDatabase bool) (*bytes.Buffer, string) {
	t.Helper()

	var archive bytes.Buffer
	zipWriter := zip.NewWriter(&archive)
	manifestWriter, err := zipWriter.Create(backupService.ManifestEntryName)
	if err != nil {
		t.Fatalf("create manifest: %v", err)
	}
	manifest := backupService.ArchiveManifest{
		GeneratedAt: time.Now().UTC(),
		Database: backupService.ArchiveDatabase{
			EntryName:  backupService.DatabaseEntryName,
			SizeBytes:  4,
			DriverName: "sqlite",
		},
		Attachments: []backupService.ArchiveManifestItem{
			{StoredName: "voucher.pdf", ArchivePath: "attachments/voucher.pdf", SizeBytes: 9},
		},
	}
	if err := json.NewEncoder(manifestWriter).Encode(manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if includeDatabase {
		dbWriter, err := zipWriter.Create(backupService.DatabaseEntryName)
		if err != nil {
			t.Fatalf("create database entry: %v", err)
		}
		if _, err := dbWriter.Write([]byte("data")); err != nil {
			t.Fatalf("write database entry: %v", err)
		}
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create multipart file: %v", err)
	}
	if _, err := part.Write(archive.Bytes()); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	return &body, writer.FormDataContentType()
}

func openSQLiteFileDB(path string) (*gorm.DB, error) {
	db, err := sqlite.OpenDB(path)
	if err != nil {
		return nil, err
	}
	if err := sqlite.InitSchema(db); err != nil {
		return nil, err
	}
	return db, nil
}

func newBackupController(t *testing.T, db *gorm.DB, uploadDir string) *Controllers {
	t.Helper()

	return newBackupControllerWithBackupDir(t, db, uploadDir, filepath.Join(uploadDir, "backups"))
}

func newBackupControllerWithBackupDir(t *testing.T, db *gorm.DB, uploadDir string, backupDir string) *Controllers {
	t.Helper()

	backupGatewaySvc := newBackupGateway(t, db)
	fileStorage, err := storagegateway.NewService(localstorage.NewSettlementVoucherStorage(localstorage.SettlementVoucherConfig{
		UploadDir: uploadDir,
		BackupDir: backupDir,
	}))
	if err != nil {
		t.Fatalf("new storage service: %v", err)
	}
	fileStoragePort := testStorageGatewayAdapter{gateway: fileStorage}
	backupSvc := backupService.New(sqlite.NewGormQuerier(db), testBackupGatewayAdapter{gateway: backupGatewaySvc}, fileStoragePort)
	return &Controllers{
		settlementService:           newDocumentExportSettlementService(db),
		backupService:               backupSvc,
		settlementAttachmentService: setattachmentService.New(fileStoragePort, backupSvc),
	}
}

func newBackupGateway(t *testing.T, db *gorm.DB) backupgateway.Contract {
	t.Helper()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("open sql db: %v", err)
	}
	backupEngine, err := sqlitebackup.NewEngine(sqlDB, "")
	if err != nil {
		t.Fatalf("new backup engine: %v", err)
	}
	backupSvc, err := backupgateway.NewService(backupEngine)
	if err != nil {
		t.Fatalf("new backup service: %v", err)
	}
	return backupSvc
}

type unavailableBackupService struct{}

func (unavailableBackupService) Manifest(context.Context) (*backupService.ManifestPreview, error) {
	return nil, backupService.ErrBackupUnavailable
}

func (unavailableBackupService) PrepareArchive(context.Context) (*backupService.PreparedArchive, func(), error) {
	return nil, nil, backupService.ErrBackupUnavailable
}

func (unavailableBackupService) SaveArchive(context.Context) (*backupService.SavedArchive, error) {
	return nil, backupService.ErrBackupUnavailable
}

func (unavailableBackupService) ReferencedAttachmentFiles(context.Context) (map[string]struct{}, error) {
	return map[string]struct{}{}, nil
}

func seedOwnerAndSeller(t *testing.T, db *gorm.DB) {
	t.Helper()

	userRepo := repo.NewUserRepository(db)
	now := time.Now().UTC()
	for _, user := range []entities.User{
		{ID: "owner-1", Status: "active", Email: "owner@example.com", Nickname: "Owner", Role: "owner", CreatedAt: now},
		{ID: "seller-1", Status: "active", Email: "seller@example.com", Nickname: "Seller", Role: "seller", CreatedAt: now},
	} {
		if err := userRepo.Create(context.Background(), &user); err != nil {
			t.Fatalf("seed user %s: %v", user.ID, err)
		}
	}
}

func seedReferencedSettlementAttachment(t *testing.T, db *gorm.DB, uploadDir string) (string, string) {
	t.Helper()

	ctrl := newSettlementAttachmentController(db, uploadDir)
	targetDir := ctrl.settlementAttachmentDir()
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}
	storedName := "voucher-backup-proof.pdf"
	targetPath := filepath.Join(targetDir, storedName)
	content := []byte("backup-attachment-content")
	if err := os.WriteFile(targetPath, content, 0o644); err != nil {
		t.Fatalf("write attachment: %v", err)
	}

	service := newDocumentExportSettlementService(db)
	ledgerID := "ledger-backup-1"
	if err := db.Create(&entities.SettlementLedger{
		ID:                     ledgerID,
		Direction:              shared.SettlementDirectionReceivable,
		CounterpartyType:       shared.SettlementCounterpartyCustomer,
		CounterpartyID:         "customer-1",
		CounterpartyName:       "客户A",
		SourceDocType:          "SalesOutbound",
		SourceDocID:            "so-1",
		SourceDocNo:            "SO-1",
		Currency:               "CNY",
		AmountDueCents:         1000,
		AmountSettledCents:     0,
		AmountOutstandingCents: 1000,
		Status:                 "open",
		DueAt:                  time.Now().UTC(),
		OccurredAt:             time.Now().UTC(),
		CreatedBy:              "owner-1",
		CreatedAt:              time.Now().UTC(),
		UpdatedAt:              time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("create settlement ledger: %v", err)
	}

	attachmentURL := fmt.Sprintf("/api/v1/settlements/attachments/%s?name=%s", storedName, "proof-original.pdf")
	if _, err := service.RegisterReceipt(context.Background(), setService.RegisterTxParams{
		LedgerID:       ledgerID,
		AmountCents:    500,
		OccurredAt:     nil,
		Remark:         "backup attachment",
		Attachments:    []string{attachmentURL},
		CreatedBy:      "owner-1",
		ActorRole:      "owner",
		IdempotencyKey: "backup-receipt-1",
	}); err != nil {
		t.Fatalf("register receipt: %v", err)
	}

	return storedName, string(content)
}

func seedReferencedOrderRequestEvidence(t *testing.T, db *gorm.DB, uploadDir string) (string, string) {
	t.Helper()

	ctrl := newSettlementAttachmentController(db, uploadDir)
	targetDir := ctrl.settlementAttachmentDir()
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}
	storedName := "voucher-order-evidence.pdf"
	targetPath := filepath.Join(targetDir, storedName)
	content := []byte("order-evidence-content")
	if err := os.WriteFile(targetPath, content, 0o644); err != nil {
		t.Fatalf("write attachment: %v", err)
	}

	now := time.Now().UTC()
	attachmentURL := fmt.Sprintf("/api/v1/settlements/attachments/%s?name=%s", storedName, "order-evidence.pdf")
	if err := db.Create(&entities.OrderRequest{
		ID:                  "order-request-evidence-1",
		No:                  "OR-EVIDENCE-1",
		StoreID:             "store-1",
		OrgNodeID:           "org-1",
		Status:              "submitted",
		EvidenceAttachments: entities.StringList{attachmentURL},
		CreatedBy:           "owner-1",
		CreatedAt:           now,
		UpdatedAt:           now,
	}).Error; err != nil {
		t.Fatalf("create order request: %v", err)
	}

	return storedName, string(content)
}

func TestBackupHandlersReturnNotImplementedWhenBackupUnavailable(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{backupService: unavailableBackupService{}}
	cases := []struct {
		name   string
		method string
		path   string
		route  func(*gin.Engine)
	}{
		{
			name:   "manifest",
			method: http.MethodGet,
			path:   "/admin/backups/manifest",
			route: func(router *gin.Engine) {
				router.GET("/admin/backups/manifest", ctrl.GetBackupManifest)
			},
		},
		{
			name:   "export",
			method: http.MethodPost,
			path:   "/admin/backups",
			route: func(router *gin.Engine) {
				router.POST("/admin/backups", ctrl.ExportBackupArchive)
			},
		},
		{
			name:   "save",
			method: http.MethodPost,
			path:   "/admin/backups/save",
			route: func(router *gin.Engine) {
				router.POST("/admin/backups/save", ctrl.SaveBackupArchive)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			tc.route(router)

			req := httptest.NewRequest(tc.method, tc.path, nil)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			if resp.Code != http.StatusNotImplemented {
				t.Fatalf("expected 501, got %d, body=%s", resp.Code, resp.Body.String())
			}
			var payload struct {
				Code  string `json:"code"`
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if payload.Code != "BACKUP_NOT_CONFIGURED" || payload.Error.Code != "BACKUP_NOT_CONFIGURED" {
				t.Fatalf("unexpected error payload: %+v", payload)
			}
		})
	}
}

func TestGetBackupManifestReturnsCountsAndSizes(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, dbPath := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	storedName, content := seedReferencedSettlementAttachment(t, db, uploadDir)
	ctrl := newBackupController(t, db, uploadDir)
	backupSvc := newBackupGateway(t, db)
	info, err := backupSvc.Info(context.Background())
	if err != nil {
		t.Fatalf("load backup info: %v", err)
	}
	if info.DisplayPath != filepath.Base(dbPath) {
		t.Fatalf("unexpected backuper display path: %+v", info)
	}
	manifest, err := ctrl.backupService.Manifest(context.Background())
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	if manifest.AttachmentCount != 1 {
		t.Fatalf("expected 1 attachment item, got %+v", manifest)
	}

	router := gin.New()
	router.GET("/admin/backups/manifest", ctrl.GetBackupManifest)

	req := httptest.NewRequest(http.MethodGet, "/admin/backups/manifest", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data backupService.ManifestPreview `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.DBPath != filepath.Base(dbPath) {
		t.Fatalf("expected db path %q, got %q", filepath.Base(dbPath), payload.Data.DBPath)
	}
	if payload.Data.DBSizeBytes <= 0 {
		t.Fatalf("expected db size > 0, got %d", payload.Data.DBSizeBytes)
	}
	if payload.Data.AttachmentCount != 1 {
		t.Fatalf("expected attachment count 1, got %d", payload.Data.AttachmentCount)
	}
	if payload.Data.AttachmentTotalBytes != int64(len(content)) {
		t.Fatalf("expected attachment bytes %d, got %d", len(content), payload.Data.AttachmentTotalBytes)
	}
	if storedName == "" || payload.Data.GeneratedAt.IsZero() {
		t.Fatalf("expected generated_at and storedName, got %+v", payload.Data)
	}
}

func TestExportBackupArchiveContainsSnapshotAndManifest(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	storedName, content := seedReferencedSettlementAttachment(t, db, uploadDir)
	ctrl := newBackupController(t, db, uploadDir)
	backupSvc := newBackupGateway(t, db)
	if _, err := backupSvc.Info(context.Background()); err != nil {
		t.Fatalf("load backup info: %v", err)
	}
	probeSnapshot := filepath.Join(t.TempDir(), "probe.sqlite3")
	if err := backupSvc.Snapshot(context.Background(), probeSnapshot); err != nil {
		t.Fatalf("snapshot probe: %v", err)
	}
	if err := validateSQLiteSnapshot(probeSnapshot); err != nil {
		t.Fatalf("validate snapshot probe: %v", err)
	}

	router := gin.New()
	router.POST("/admin/backups", ctrl.ExportBackupArchive)

	req := httptest.NewRequest(http.MethodPost, "/admin/backups", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Disposition"); !strings.Contains(got, "cloudpsi-backup-") {
		t.Fatalf("unexpected content disposition: %s", got)
	}

	reader, err := zip.NewReader(bytes.NewReader(resp.Body.Bytes()), int64(resp.Body.Len()))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}

	entries := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		entries[file.Name] = file
	}
	if _, ok := entries[backupService.DatabaseEntryName]; !ok {
		t.Fatalf("zip missing %s", backupService.DatabaseEntryName)
	}
	if _, ok := entries[backupService.ManifestEntryName]; !ok {
		t.Fatalf("zip missing %s", backupService.ManifestEntryName)
	}
	attachmentEntry := filepath.ToSlash(filepath.Join("attachments", storedName))
	if _, ok := entries[attachmentEntry]; !ok {
		t.Fatalf("zip missing attachment %s", attachmentEntry)
	}

	manifestData := readZipEntry(t, entries[backupService.ManifestEntryName])
	var manifest backupService.ArchiveManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.Database.EntryName != backupService.DatabaseEntryName || manifest.Database.DriverName != "sqlite" {
		t.Fatalf("unexpected database manifest: %+v", manifest.Database)
	}
	if len(manifest.Attachments) != 1 {
		t.Fatalf("expected 1 manifest attachment, got %+v", manifest.Attachments)
	}
	if manifest.Attachments[0].StoredName != storedName || manifest.Attachments[0].OriginalName != "proof-original.pdf" {
		t.Fatalf("unexpected manifest attachment: %+v", manifest.Attachments[0])
	}

	attachmentData := readZipEntry(t, entries[attachmentEntry])
	if string(attachmentData) != content {
		t.Fatalf("unexpected attachment content: %s", string(attachmentData))
	}

	snapshotBytes := readZipEntry(t, entries[backupService.DatabaseEntryName])
	snapshotPath := filepath.Join(t.TempDir(), "snapshot.sqlite3")
	if err := os.WriteFile(snapshotPath, snapshotBytes, 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	if err := validateSQLiteSnapshot(snapshotPath); err != nil {
		t.Fatalf("invalid sqlite snapshot: %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(uploadDir, "cloudpsi-backup-*"))
	if err != nil {
		t.Fatalf("glob backup workspace: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected temp backup workspace removed, got %v", matches)
	}
}

func TestExportBackupArchiveIncludesBusinessEvidenceAttachments(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	storedName, content := seedReferencedOrderRequestEvidence(t, db, uploadDir)
	ctrl := newBackupController(t, db, uploadDir)

	router := gin.New()
	router.POST("/admin/backups", ctrl.ExportBackupArchive)

	req := httptest.NewRequest(http.MethodPost, "/admin/backups", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	reader, err := zip.NewReader(bytes.NewReader(resp.Body.Bytes()), int64(resp.Body.Len()))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	entries := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		entries[file.Name] = file
	}
	attachmentEntry := filepath.ToSlash(filepath.Join("attachments", storedName))
	if _, ok := entries[attachmentEntry]; !ok {
		t.Fatalf("zip missing attachment %s", attachmentEntry)
	}

	manifestData := readZipEntry(t, entries[backupService.ManifestEntryName])
	var manifest backupService.ArchiveManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if len(manifest.Attachments) != 1 {
		t.Fatalf("expected 1 manifest attachment, got %+v", manifest.Attachments)
	}
	item := manifest.Attachments[0]
	if item.StoredName != storedName || item.OriginalName != "order-evidence.pdf" {
		t.Fatalf("unexpected manifest attachment: %+v", item)
	}
	if len(item.BizReferences) != 1 || item.BizReferences[0].BizType != "order_request" || item.BizReferences[0].BizID != "order-request-evidence-1" {
		t.Fatalf("unexpected business refs: %+v", item.BizReferences)
	}
	if got := string(readZipEntry(t, entries[attachmentEntry])); got != content {
		t.Fatalf("unexpected attachment content: %s", got)
	}
}

func TestSaveBackupArchiveWritesConfiguredArchive(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "cloudpsi-backups")
	seedOwnerAndSeller(t, db)
	storedName, content := seedReferencedOrderRequestEvidence(t, db, uploadDir)
	ctrl := newBackupControllerWithBackupDir(t, db, uploadDir, backupDir)

	router := gin.New()
	router.POST("/admin/backups/save", ctrl.SaveBackupArchive)

	req := httptest.NewRequest(http.MethodPost, "/admin/backups/save", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data backupService.SavedArchive `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.Path == "" || filepath.Dir(payload.Data.Path) != backupDir {
		t.Fatalf("expected saved path inside %q, got %+v", backupDir, payload.Data)
	}
	if payload.Data.Filename == "" || !strings.HasPrefix(payload.Data.Filename, "cloudpsi-backup-") {
		t.Fatalf("unexpected filename: %+v", payload.Data)
	}
	if payload.Data.SizeBytes <= 0 {
		t.Fatalf("expected archive size > 0, got %+v", payload.Data)
	}
	if payload.Data.AttachmentCount != 1 || payload.Data.AttachmentTotalBytes != int64(len(content)) {
		t.Fatalf("unexpected attachment metadata: %+v", payload.Data)
	}

	file, err := os.Open(payload.Data.Path)
	if err != nil {
		t.Fatalf("open saved archive: %v", err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		t.Fatalf("stat saved archive: %v", err)
	}
	reader, err := zip.NewReader(file, info.Size())
	if err != nil {
		t.Fatalf("open saved zip: %v", err)
	}
	entries := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		entries[file.Name] = file
	}
	if _, ok := entries[backupService.DatabaseEntryName]; !ok {
		t.Fatalf("zip missing %s", backupService.DatabaseEntryName)
	}
	if _, ok := entries[backupService.ManifestEntryName]; !ok {
		t.Fatalf("zip missing %s", backupService.ManifestEntryName)
	}
	attachmentEntry := filepath.ToSlash(filepath.Join("attachments", storedName))
	if _, ok := entries[attachmentEntry]; !ok {
		t.Fatalf("zip missing attachment %s", attachmentEntry)
	}
	if got := string(readZipEntry(t, entries[attachmentEntry])); got != content {
		t.Fatalf("unexpected attachment content: %s", got)
	}

	matches, err := filepath.Glob(filepath.Join(uploadDir, "cloudpsi-backup-*"))
	if err != nil {
		t.Fatalf("glob backup workspace: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected temp backup workspace removed, got %v", matches)
	}
}

func TestBackupRoutesRejectNonAdmin(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	ctrl := newBackupController(t, db, uploadDir)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "seller-1", "seller")
		c.Next()
	})
	protected := engine.Group("/api/v1/admin/backups")
	protected.Use(middlewares.RequireRoles("owner", "admin"))
	protected.GET("/manifest", ctrl.GetBackupManifest)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/backups/manifest", nil)
	resp := httptest.NewRecorder()
	engine.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d, body=%s", resp.Code, resp.Body.String())
	}
}

func readZipEntry(t *testing.T, file *zip.File) []byte {
	t.Helper()

	reader, err := file.Open()
	if err != nil {
		t.Fatalf("open zip entry %s: %v", file.Name, err)
	}
	defer func() { _ = reader.Close() }()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read zip entry %s: %v", file.Name, err)
	}
	return data
}

func validateSQLiteSnapshot(path string) error {
	db, err := sqlite.OpenDB(path)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	var name string
	if err := db.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", "users").Scan(&name).Error; err != nil {
		return err
	}
	if name != "users" {
		return fmt.Errorf("unexpected table name %q", name)
	}
	return nil
}

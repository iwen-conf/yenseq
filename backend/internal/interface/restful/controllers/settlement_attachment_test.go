package controllers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	localstorage "cloudpsi-backend/internal/infrastructure/gateways/storage/local"
	backupService "cloudpsi-backend/internal/usecase/backup"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newSettlementAttachmentController(db *gorm.DB, uploadDir string) *Controllers {
	return newSettlementAttachmentControllerWithConfig(db, uploadDir, 0, 0)
}

func newSettlementAttachmentControllerWithConfig(db *gorm.DB, uploadDir string, maxBytes int64, orphanTTL time.Duration) *Controllers {
	ctrl := newSettlementController(db)
	storageSvc, err := storagegateway.NewService(localstorage.NewSettlementVoucherStorage(localstorage.SettlementVoucherConfig{
		UploadDir:    uploadDir,
		MaxSizeBytes: maxBytes,
		OrphanTTL:    orphanTTL,
	}))
	if err != nil {
		panic(err)
	}
	storagePort := testStorageGatewayAdapter{gateway: storageSvc}
	references := backupService.New(sqlite.NewGormQuerier(db), nil, storagePort)
	ctrl.settlementAttachmentService = setattachmentService.New(storagePort, references)
	return ctrl
}

func TestUploadAndDownloadSettlementAttachment(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementAttachmentController(db, t.TempDir())

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "receipt-proof.pdf")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("fake-pdf-content")); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/api/v1/settlements/attachments", ctrl.UploadSettlementAttachment)
	router.GET("/api/v1/settlements/attachments/:file_name", ctrl.DownloadSettlementAttachment)

	uploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/settlements/attachments", &body)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResp := httptest.NewRecorder()
	router.ServeHTTP(uploadResp, uploadReq)

	if uploadResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", uploadResp.Code, uploadResp.Body.String())
	}

	var payload struct {
		Data struct {
			URL  string `json:"url"`
			Name string `json:"name"`
			Size int64  `json:"size"`
		} `json:"data"`
	}
	if err := json.Unmarshal(uploadResp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}
	if payload.Data.Name != "receipt-proof.pdf" || !strings.Contains(payload.Data.URL, "/api/v1/settlements/attachments/") {
		t.Fatalf("unexpected upload payload: %+v", payload.Data)
	}

	downloadReq := httptest.NewRequest(http.MethodGet, payload.Data.URL, nil)
	downloadResp := httptest.NewRecorder()
	router.ServeHTTP(downloadResp, downloadReq)

	if downloadResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", downloadResp.Code, downloadResp.Body.String())
	}
	if got := downloadResp.Header().Get("Content-Disposition"); !strings.Contains(got, "receipt-proof.pdf") {
		t.Fatalf("unexpected content disposition: %s", got)
	}
	if got := downloadResp.Body.String(); got != "fake-pdf-content" {
		t.Fatalf("unexpected download body: %s", got)
	}
}

func TestUploadSettlementAttachmentRejectsUnsupportedType(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementAttachmentController(db, t.TempDir())

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "proof.exe")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("fake")); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/api/v1/settlements/attachments", ctrl.UploadSettlementAttachment)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/settlements/attachments", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body=%s", resp.Code, resp.Body.String())
	}
}

func TestUploadSettlementAttachmentCleansExpiredOrphansBeforeCapacityCheck(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementAttachmentControllerWithConfig(db, t.TempDir(), 20, time.Hour)

	targetDir := ctrl.settlementAttachmentDir()
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}
	orphanPath := filepath.Join(targetDir, "voucher-orphan.pdf")
	if err := os.WriteFile(orphanPath, []byte("old-orphan-file"), 0o644); err != nil {
		t.Fatalf("write orphan file: %v", err)
	}
	oldTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(orphanPath, oldTime, oldTime); err != nil {
		t.Fatalf("set orphan time: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "fresh-proof.pdf")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("fresh-proof-file")); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/api/v1/settlements/attachments", ctrl.UploadSettlementAttachment)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/settlements/attachments", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if _, err := os.Stat(orphanPath); !os.IsNotExist(err) {
		t.Fatalf("expected orphan file removed, stat err=%v", err)
	}
}

func TestSweepSettlementAttachmentStorageKeepsBusinessEvidence(t *testing.T) {
	t.Parallel()

	db := openControllerTestDB(t)
	uploadDir := t.TempDir()
	ctrl := newSettlementAttachmentControllerWithConfig(db, uploadDir, 0, time.Hour)
	storedName, _ := seedReferencedOrderRequestEvidence(t, db, uploadDir)
	targetPath := filepath.Join(ctrl.settlementAttachmentDir(), storedName)
	oldTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(targetPath, oldTime, oldTime); err != nil {
		t.Fatalf("set evidence time: %v", err)
	}

	if err := ctrl.SweepSettlementAttachmentStorage(); err != nil {
		t.Fatalf("sweep storage: %v", err)
	}
	if _, err := os.Stat(targetPath); err != nil {
		t.Fatalf("expected referenced evidence file to remain, stat err=%v", err)
	}
}

func TestUploadSettlementAttachmentRejectsWhenStorageLimitExceeded(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newSettlementAttachmentControllerWithConfig(db, t.TempDir(), 20, 24*time.Hour)

	targetDir := ctrl.settlementAttachmentDir()
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}
	recentPath := filepath.Join(targetDir, "voucher-recent.pdf")
	if err := os.WriteFile(recentPath, []byte("recent-proof-file"), 0o644); err != nil {
		t.Fatalf("write recent file: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "next-proof.pdf")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("next-proof-file")); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	router := gin.New()
	router.POST("/api/v1/settlements/attachments", ctrl.UploadSettlementAttachment)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/settlements/attachments", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d, body=%s", resp.Code, resp.Body.String())
	}
}

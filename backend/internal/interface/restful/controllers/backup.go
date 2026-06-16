package controllers

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	backupService "cloudpsi-backend/internal/usecase/backup"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) GetBackupManifest(ctx *gin.Context) {
	service, err := c.backupServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	manifest, err := service.Manifest(ctx.Request.Context())
	if errors.Is(err, backupService.ErrBackupUnavailable) {
		responses.NotImplemented(ctx, "BACKUP_NOT_CONFIGURED", "当前数据库暂不支持备份")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, manifest)
}

func (c *Controllers) ExportBackupArchive(ctx *gin.Context) {
	service, err := c.backupServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	archive, cleanup, err := service.PrepareArchive(ctx.Request.Context())
	if errors.Is(err, backupService.ErrBackupUnavailable) {
		responses.NotImplemented(ctx, "BACKUP_NOT_CONFIGURED", "当前数据库暂不支持备份")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if cleanup != nil {
		defer cleanup()
	}

	file, err := os.Open(archive.Path)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	defer func() { _ = file.Close() }()

	ctx.Header("Content-Type", backupService.ArchiveContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, archive.Filename))
	ctx.DataFromReader(http.StatusOK, archive.SizeBytes, backupService.ArchiveContentType, file, nil)
}

func (c *Controllers) SaveBackupArchive(ctx *gin.Context) {
	service, err := c.backupServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	saved, err := service.SaveArchive(ctx.Request.Context())
	if errors.Is(err, backupService.ErrBackupUnavailable) {
		responses.NotImplemented(ctx, "BACKUP_NOT_CONFIGURED", "当前数据库暂不支持备份")
		return
	}
	if errors.Is(err, backupService.ErrBackupDirNotConfigured) {
		responses.InternalServerError(ctx, "BACKUP_DIR_NOT_CONFIGURED", "备份目录未配置")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "BACKUP_STORE_FAILED", "暂时无法保存备份归档")
		return
	}

	responses.Success(ctx, saved)
}

func (c *Controllers) PreviewBackupRestore(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		responses.BadRequest(ctx, "FILE_REQUIRED", "请上传备份归档")
		return
	}
	if fileHeader.Size <= 0 {
		responses.BadRequest(ctx, "EMPTY_FILE", "备份归档不能为空")
		return
	}
	if ext := strings.ToLower(filepath.Ext(fileHeader.Filename)); ext != ".zip" && ext != ".cloudpsi" {
		responses.BadRequest(ctx, "UNSUPPORTED_BACKUP_FILE", "仅支持 .zip 或 .cloudpsi 备份归档")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		responses.BadRequest(ctx, "INVALID_BACKUP_FILE", "无法读取备份归档")
		return
	}
	defer func() { _ = file.Close() }()

	tmp, err := os.CreateTemp("", "cloudpsi-restore-*.zip")
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if _, err := io.Copy(tmp, file); err != nil {
		_ = tmp.Close()
		responses.BadRequest(ctx, "INVALID_BACKUP_FILE", "无法读取备份归档")
		return
	}
	if err := tmp.Close(); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	preview, err := readBackupRestorePreview(tmpPath, sanitizeUploadedFilename(fileHeader.Filename), fileHeader.Size)
	if err != nil {
		responses.BadRequest(ctx, "INVALID_BACKUP_ARCHIVE", err.Error())
		return
	}
	responses.Success(ctx, preview)
}

type backupRestorePreview struct {
	Filename             string                        `json:"filename"`
	SizeBytes            int64                         `json:"size_bytes"`
	GeneratedAt          string                        `json:"generated_at"`
	Database             backupService.ArchiveDatabase `json:"database"`
	AttachmentCount      int                           `json:"attachment_count"`
	AttachmentTotalBytes int64                         `json:"attachment_total_bytes"`
	Ready                bool                          `json:"ready"`
}

func readBackupRestorePreview(path string, filename string, sizeBytes int64) (*backupRestorePreview, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, errors.New("备份归档格式无效")
	}
	defer func() { _ = archive.Close() }()

	var manifest *backupService.ArchiveManifest
	hasDatabase := false
	for _, entry := range archive.File {
		switch entry.Name {
		case backupService.ManifestEntryName:
			decoded, err := decodeBackupArchiveManifest(entry)
			if err != nil {
				return nil, err
			}
			manifest = decoded
		case backupService.DatabaseEntryName:
			hasDatabase = true
		}
	}
	if manifest == nil {
		return nil, errors.New("备份归档缺少 manifest.json")
	}
	if !hasDatabase {
		return nil, errors.New("备份归档缺少 database.sqlite3")
	}
	if strings.TrimSpace(manifest.Database.EntryName) != backupService.DatabaseEntryName {
		return nil, errors.New("备份清单中的数据库入口无效")
	}

	var attachmentBytes int64
	for _, item := range manifest.Attachments {
		attachmentBytes += item.SizeBytes
	}
	return &backupRestorePreview{
		Filename:             filename,
		SizeBytes:            sizeBytes,
		GeneratedAt:          manifest.GeneratedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		Database:             manifest.Database,
		AttachmentCount:      len(manifest.Attachments),
		AttachmentTotalBytes: attachmentBytes,
		Ready:                true,
	}, nil
}

func decodeBackupArchiveManifest(entry *zip.File) (*backupService.ArchiveManifest, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, errors.New("无法读取备份清单")
	}
	defer func() { _ = reader.Close() }()

	var manifest backupService.ArchiveManifest
	if err := json.NewDecoder(reader).Decode(&manifest); err != nil {
		return nil, errors.New("备份清单格式无效")
	}
	return &manifest, nil
}

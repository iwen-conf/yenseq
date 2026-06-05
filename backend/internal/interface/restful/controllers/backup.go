package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	backupService "cloudpsi-backend/internal/usecase/backup"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) GetBackupManifest(ctx *gin.Context) {
	if c.backupService == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	manifest, err := c.backupService.Manifest(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, manifest)
}

func (c *Controllers) ExportBackupArchive(ctx *gin.Context) {
	if c.backupService == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	archive, cleanup, err := c.backupService.PrepareArchive(ctx.Request.Context())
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
	if c.backupService == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	saved, err := c.backupService.SaveArchive(ctx.Request.Context())
	if errors.Is(err, storagegateway.ErrBackupDirNotConfigured) {
		responses.InternalServerError(ctx, "BACKUP_DIR_NOT_CONFIGURED", "备份目录未配置")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "BACKUP_STORE_FAILED", "暂时无法保存备份归档")
		return
	}

	responses.Success(ctx, saved)
}

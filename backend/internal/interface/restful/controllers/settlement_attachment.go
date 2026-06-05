package controllers

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/url"
	"path/filepath"
	"strings"

	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"github.com/gin-gonic/gin"
)

const maxSettlementAttachmentSize = 10 << 20

var allowedSettlementAttachmentExts = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".webp": {},
	".pdf":  {},
}

func (c *Controllers) UploadSettlementAttachment(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		responses.BadRequest(ctx, "FILE_REQUIRED", "请上传凭证文件")
		return
	}
	if fileHeader.Size <= 0 {
		responses.BadRequest(ctx, "EMPTY_FILE", "凭证文件不能为空")
		return
	}
	if fileHeader.Size > maxSettlementAttachmentSize {
		responses.BadRequest(ctx, "FILE_TOO_LARGE", "凭证文件不能超过 10 MB")
		return
	}

	originalName := sanitizeUploadedFilename(fileHeader.Filename)
	if originalName == "" {
		responses.BadRequest(ctx, "INVALID_FILE_NAME", "凭证文件名无效")
		return
	}
	ext := strings.ToLower(filepath.Ext(originalName))
	if _, ok := allowedSettlementAttachmentExts[ext]; !ok {
		responses.BadRequest(ctx, "UNSUPPORTED_FILE_TYPE", "仅支持上传 JPG、PNG、WEBP 或 PDF 凭证")
		return
	}

	service, err := c.settlementAttachmentServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}
	stored, err := service.Store(ctx.Request.Context(), setattachmentService.StoreParams{
		Header:       fileHeader,
		OriginalName: originalName,
		Extension:    ext,
	})
	if errors.Is(err, storagegateway.ErrCapacityExceeded) {
		responses.Conflict(ctx, "ATTACHMENT_STORAGE_LIMIT_EXCEEDED", "凭证目录空间不足，请稍后清理后再试")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}

	basePath := strings.TrimSuffix(ctx.FullPath(), "/attachments")
	attachmentURL := fmt.Sprintf("%s/attachments/%s?name=%s", basePath, stored.StoredName, url.QueryEscape(originalName))
	responses.Success(ctx, gin.H{
		"url":  attachmentURL,
		"name": originalName,
		"size": stored.SizeBytes,
	})
}

func (c *Controllers) DownloadSettlementAttachment(ctx *gin.Context) {
	fileName := filepath.Base(strings.TrimSpace(ctx.Param("file_name")))
	if fileName == "" || fileName == "." {
		responses.NotFound(ctx, "NOT_FOUND", "凭证文件不存在")
		return
	}

	service, err := c.settlementAttachmentServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	file, err := service.Get(ctx.Request.Context(), fileName)
	if errors.Is(err, storagegateway.ErrNotFound) {
		responses.NotFound(ctx, "NOT_FOUND", "凭证文件不存在")
		return
	}
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	displayName := sanitizeUploadedFilename(ctx.Query("name"))
	if displayName == "" {
		displayName = file.StoredName
	}
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(file.StoredName)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	ctx.Header("Content-Type", contentType)
	ctx.Header("Content-Disposition", buildInlineDisposition(displayName))
	ctx.File(file.Path)
}

func (c *Controllers) settlementAttachmentDir() string {
	service, err := c.settlementAttachmentServiceOrError()
	if err != nil {
		return ""
	}
	return service.Directory()
}

func (c *Controllers) SweepSettlementAttachmentStorage() error {
	service, err := c.settlementAttachmentServiceOrError()
	if err != nil {
		return err
	}
	return service.Sweep(context.Background())
}

func sanitizeUploadedFilename(name string) string {
	name = strings.TrimSpace(filepath.Base(name))
	name = strings.ReplaceAll(name, "\x00", "")
	if name == "." || name == "/" {
		return ""
	}
	return name
}

func buildInlineDisposition(filename string) string {
	safeName := strings.ReplaceAll(filename, `"`, `'`)
	return fmt.Sprintf(`inline; filename="%s"; filename*=UTF-8''%s`, safeName, url.QueryEscape(filename))
}

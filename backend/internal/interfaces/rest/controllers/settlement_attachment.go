package controllers

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const maxSettlementAttachmentSize = 10 << 20
const defaultSettlementAttachmentStorageMaxBytes int64 = 200 << 20
const defaultSettlementAttachmentOrphanTTL = 24 * time.Hour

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

	src, err := fileHeader.Open()
	if err != nil {
		responses.BadRequest(ctx, "FILE_OPEN_FAILED", "凭证文件无法读取")
		return
	}
	defer func() { _ = src.Close() }()

	targetDir := c.settlementAttachmentDir()
	if err := c.cleanupSettlementAttachmentStorage(ctx, time.Now().UTC()); err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法整理凭证目录")
		return
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}
	if exceeds, err := c.exceedsSettlementAttachmentCapacity(targetDir, fileHeader.Size); err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法检查凭证目录容量")
		return
	} else if exceeds {
		responses.Conflict(ctx, "ATTACHMENT_STORAGE_LIMIT_EXCEEDED", "凭证目录空间不足，请稍后清理后再试")
		return
	}

	storedName := fmt.Sprintf("voucher-%s%s", uuid.NewString(), ext)
	targetPath := filepath.Join(targetDir, storedName)
	dst, err := os.Create(targetPath)
	if err != nil {
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(targetPath)
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(targetPath)
		responses.InternalServerError(ctx, "ATTACHMENT_STORE_FAILED", "暂时无法保存凭证文件")
		return
	}

	basePath := strings.TrimSuffix(ctx.FullPath(), "/attachments")
	attachmentURL := fmt.Sprintf("%s/attachments/%s?name=%s", basePath, storedName, url.QueryEscape(originalName))
	responses.Success(ctx, gin.H{
		"url":  attachmentURL,
		"name": originalName,
		"size": fileHeader.Size,
	})
}

func (c *Controllers) DownloadSettlementAttachment(ctx *gin.Context) {
	fileName := filepath.Base(strings.TrimSpace(ctx.Param("file_name")))
	if fileName == "" || fileName == "." {
		responses.NotFound(ctx, "NOT_FOUND", "凭证文件不存在")
		return
	}

	targetPath := filepath.Join(c.settlementAttachmentDir(), fileName)
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		responses.NotFound(ctx, "NOT_FOUND", "凭证文件不存在")
		return
	}

	displayName := sanitizeUploadedFilename(ctx.Query("name"))
	if displayName == "" {
		displayName = fileName
	}
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(fileName)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	ctx.Header("Content-Type", contentType)
	ctx.Header("Content-Disposition", buildInlineDisposition(displayName))
	ctx.File(targetPath)
}

func (c *Controllers) settlementAttachmentDir() string {
	baseDir := strings.TrimSpace(c.uploadDir)
	if baseDir == "" {
		baseDir = filepath.Join(os.TempDir(), "cloudpsi-uploads")
	}
	return filepath.Join(baseDir, "settlement-vouchers")
}

func (c *Controllers) settlementAttachmentMaxBytes() int64 {
	if c.uploadMaxBytes > 0 {
		return c.uploadMaxBytes
	}
	return defaultSettlementAttachmentStorageMaxBytes
}

func (c *Controllers) settlementAttachmentOrphanTTL() time.Duration {
	if c.uploadOrphanTTL > 0 {
		return c.uploadOrphanTTL
	}
	return defaultSettlementAttachmentOrphanTTL
}

func (c *Controllers) SweepSettlementAttachmentStorage() error {
	return c.cleanupSettlementAttachmentStorage(context.Background(), time.Now().UTC())
}

func (c *Controllers) cleanupSettlementAttachmentStorage(ctx context.Context, now time.Time) error {
	targetDir := c.settlementAttachmentDir()
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	referenced, err := c.listReferencedSettlementAttachmentFiles(ctx)
	if err != nil {
		return err
	}
	ttl := c.settlementAttachmentOrphanTTL()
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
		if now.Sub(info.ModTime()) < ttl {
			continue
		}
		if err := os.Remove(filepath.Join(targetDir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (c *Controllers) exceedsSettlementAttachmentCapacity(targetDir string, incomingSize int64) (bool, error) {
	limit := c.settlementAttachmentMaxBytes()
	if limit <= 0 {
		return false, nil
	}
	var total int64
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return incomingSize > limit, nil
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
	return total+incomingSize > limit, nil
}

func (c *Controllers) listReferencedSettlementAttachmentFiles(ctx context.Context) (map[string]struct{}, error) {
	referenced := make(map[string]struct{})
	if c.db == nil {
		return referenced, nil
	}
	var items []entities.SettlementTransaction
	if err := c.db.WithContext(ctx).Select("attachments").Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		for _, attachment := range item.Attachments {
			if name, ok := settlementAttachmentStoredName(attachment); ok {
				referenced[name] = struct{}{}
			}
		}
	}
	return referenced, nil
}

func settlementAttachmentStoredName(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	target := raw
	if !strings.HasPrefix(target, "/") {
		parsed, err := url.Parse(target)
		if err != nil {
			return "", false
		}
		target = parsed.Path
	}
	const marker = "/settlements/attachments/"
	idx := strings.Index(target, marker)
	if idx < 0 {
		return "", false
	}
	name := filepath.Base(target[idx+len(marker):])
	if name == "" || name == "." {
		return "", false
	}
	return name, true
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

package controllers

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
	glebarezsqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const (
	backupArchiveContentType = "application/zip"
	backupDatabaseEntryName  = "database.sqlite3"
	backupManifestEntryName  = "manifest.json"
)

type databaseBackuper interface {
	Info(context.Context) (*backupDatabaseInfo, error)
	Snapshot(context.Context, string) error
}

type backupDatabaseInfo struct {
	Path        string
	DisplayPath string
	SizeBytes   int64
}

type backupManifestPreview struct {
	DBPath               string    `json:"db_path"`
	DBSizeBytes          int64     `json:"db_size_bytes"`
	AttachmentCount      int       `json:"attachment_count"`
	AttachmentTotalBytes int64     `json:"attachment_total_bytes"`
	GeneratedAt          time.Time `json:"generated_at"`
}

type backupArchiveManifest struct {
	GeneratedAt time.Time                   `json:"generated_at"`
	Database    backupArchiveDatabase       `json:"database"`
	Attachments []backupArchiveManifestItem `json:"attachments"`
}

type backupArchiveDatabase struct {
	Path       string `json:"path"`
	EntryName  string `json:"entry_name"`
	SizeBytes  int64  `json:"size_bytes"`
	DriverName string `json:"driver_name"`
}

type backupArchiveManifestItem struct {
	StoredName    string                      `json:"stored_name"`
	OriginalName  string                      `json:"original_name"`
	ArchivePath   string                      `json:"archive_path"`
	SizeBytes     int64                       `json:"size_bytes"`
	BizReferences []backupAttachmentReference `json:"biz_references"`
	SourcePath    string                      `json:"-"`
}

type backupAttachmentReference struct {
	BizType  string `json:"biz_type"`
	BizID    string `json:"biz_id"`
	LedgerID string `json:"ledger_id,omitempty"`
}

type backupReferencedAttachment struct {
	StoredName   string
	OriginalName string
	Reference    backupAttachmentReference
}

type backupAttachmentCollection struct {
	Items      []backupArchiveManifestItem
	TotalBytes int64
}

type sqliteBackuper struct {
	db  *gorm.DB
	dsn string
}

func (c *Controllers) GetBackupManifest(ctx *gin.Context) {
	backuper, err := resolveDatabaseBackuper(c.db)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	dbInfo, err := backuper.Info(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	attachments, err := c.collectBackupAttachments(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	now := time.Now().UTC()
	responses.Success(ctx, backupManifestPreview{
		DBPath:               dbInfo.DisplayPath,
		DBSizeBytes:          dbInfo.SizeBytes,
		AttachmentCount:      len(attachments.Items),
		AttachmentTotalBytes: attachments.TotalBytes,
		GeneratedAt:          now,
	})
}

func (c *Controllers) ExportBackupArchive(ctx *gin.Context) {
	backuper, err := resolveDatabaseBackuper(c.db)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	dbInfo, err := backuper.Info(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	attachments, err := c.collectBackupAttachments(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	workDir, err := c.createBackupWorkspace()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	now := time.Now().UTC()
	snapshotPath := filepath.Join(workDir, "snapshot.sqlite3")
	if err := backuper.Snapshot(ctx.Request.Context(), snapshotPath); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if info, err := os.Stat(snapshotPath); err == nil {
		dbInfo.SizeBytes = info.Size()
	}

	filename := buildBackupArchiveFilename(now)
	archivePath := filepath.Join(workDir, filename)
	if err := writeBackupArchive(archivePath, dbInfo, snapshotPath, attachments, now); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	file, err := os.Open(archivePath)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	ctx.Header("Content-Type", backupArchiveContentType)
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	ctx.DataFromReader(http.StatusOK, info.Size(), backupArchiveContentType, file, nil)
}

func resolveDatabaseBackuper(db *gorm.DB) (databaseBackuper, error) {
	if db == nil || db.Dialector == nil {
		return nil, errors.New("missing database")
	}
	if db.Dialector.Name() != "sqlite" {
		return nil, fmt.Errorf("unsupported dialector: %s", db.Dialector.Name())
	}
	return &sqliteBackuper{db: db, dsn: sqliteDSNFromDialector(db.Dialector)}, nil
}

func (b *sqliteBackuper) Info(ctx context.Context) (*backupDatabaseInfo, error) {
	var info backupDatabaseInfo
	err := b.withConn(ctx, func(conn *sql.Conn) error {
		path, err := sqliteMainDatabasePath(ctx, conn)
		if err != nil {
			return err
		}
		info.Path = path
		info.DisplayPath = displaySQLitePath(path, b.dsn)
		if path != "" {
			stat, err := os.Stat(path)
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			if err == nil {
				info.SizeBytes = stat.Size()
			}
		}
		if info.SizeBytes == 0 {
			sizeBytes, err := sqliteEstimatedSize(ctx, conn)
			if err != nil {
				return err
			}
			info.SizeBytes = sizeBytes
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (b *sqliteBackuper) Snapshot(ctx context.Context, targetPath string) error {
	if strings.TrimSpace(targetPath) == "" {
		return errors.New("missing target path")
	}
	return b.withConn(ctx, func(conn *sql.Conn) error {
		escapedPath := strings.ReplaceAll(targetPath, `'`, `''`)
		_, err := conn.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escapedPath))
		return err
	})
}

func (b *sqliteBackuper) withConn(ctx context.Context, fn func(*sql.Conn) error) error {
	sqlDB, err := b.db.DB()
	if err != nil {
		return err
	}
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	return fn(conn)
}

func sqliteMainDatabasePath(ctx context.Context, conn *sql.Conn) (string, error) {
	rows, err := conn.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var seq int
		var name string
		var file string
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return "", err
		}
		if name == "main" {
			return strings.TrimSpace(file), nil
		}
	}
	return "", rows.Err()
}

func sqliteEstimatedSize(ctx context.Context, conn *sql.Conn) (int64, error) {
	var pageCount int64
	if err := conn.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pageCount); err != nil {
		return 0, err
	}
	var pageSize int64
	if err := conn.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize); err != nil {
		return 0, err
	}
	return pageCount * pageSize, nil
}

func sqliteDSNFromDialector(dialector gorm.Dialector) string {
	switch d := dialector.(type) {
	case glebarezsqlite.Dialector:
		return d.DSN
	case *glebarezsqlite.Dialector:
		return d.DSN
	default:
		return ""
	}
}

func displaySQLitePath(path string, dsn string) string {
	if trimmed := strings.TrimSpace(path); trimmed != "" {
		return filepath.Base(trimmed)
	}

	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return "sqlite.db"
	}
	if dsn == ":memory:" {
		return ":memory:"
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		return filepath.Base(dsn)
	}
	if strings.EqualFold(parsed.Scheme, "file") {
		if strings.EqualFold(parsed.Query().Get("mode"), "memory") || parsed.Opaque == ":memory:" {
			return ":memory:"
		}
		if parsed.Path != "" {
			return filepath.Base(parsed.Path)
		}
		if parsed.Opaque != "" {
			return filepath.Base(parsed.Opaque)
		}
	}
	return filepath.Base(dsn)
}

func (c *Controllers) createBackupWorkspace() (string, error) {
	baseDir := strings.TrimSpace(c.uploadDir)
	if baseDir == "" {
		baseDir = os.TempDir()
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(baseDir, "cloudpsi-backup-")
}

func buildBackupArchiveFilename(now time.Time) string {
	return fmt.Sprintf("cloudpsi-backup-%s.zip", now.UTC().Format("20060102T150405Z"))
}

func writeBackupArchive(
	targetPath string,
	dbInfo *backupDatabaseInfo,
	snapshotPath string,
	attachments *backupAttachmentCollection,
	now time.Time,
) error {
	file, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	archive := zip.NewWriter(file)

	if err := addFileToZip(archive, backupDatabaseEntryName, snapshotPath); err != nil {
		return err
	}

	manifest := backupArchiveManifest{
		GeneratedAt: now,
		Database: backupArchiveDatabase{
			Path:       dbInfo.DisplayPath,
			EntryName:  backupDatabaseEntryName,
			SizeBytes:  dbInfo.SizeBytes,
			DriverName: "sqlite",
		},
		Attachments: attachments.Items,
	}
	payload, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	entryWriter, err := archive.Create(backupManifestEntryName)
	if err != nil {
		return err
	}
	if _, err := entryWriter.Write(payload); err != nil {
		return err
	}

	for _, item := range attachments.Items {
		if strings.TrimSpace(item.SourcePath) == "" {
			continue
		}
		if err := addFileToZip(archive, item.ArchivePath, item.SourcePath); err != nil {
			return err
		}
	}

	return archive.Close()
}

func addFileToZip(archive *zip.Writer, entryName string, sourcePath string) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer func() { _ = sourceFile.Close() }()

	header := &zip.FileHeader{
		Name:     filepath.ToSlash(entryName),
		Method:   zip.Deflate,
		Modified: time.Now(),
	}
	writer, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, sourceFile)
	return err
}

func (c *Controllers) collectBackupAttachments(ctx context.Context) (*backupAttachmentCollection, error) {
	collection := &backupAttachmentCollection{}
	if c.db == nil {
		return collection, nil
	}

	references, err := c.listReferencedBackupAttachments(ctx)
	if err != nil {
		return nil, err
	}

	type aggregate struct {
		item backupArchiveManifestItem
	}
	aggregates := make(map[string]*aggregate)
	targetDir := c.settlementAttachmentDir()
	for _, ref := range references {
		existing, exists := aggregates[ref.StoredName]
		if !exists {
			targetPath := filepath.Join(targetDir, ref.StoredName)
			info, err := os.Stat(targetPath)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, err
			}
			existing = &aggregate{
				item: backupArchiveManifestItem{
					StoredName:   ref.StoredName,
					OriginalName: ref.OriginalName,
					ArchivePath:  filepath.ToSlash(filepath.Join("attachments", ref.StoredName)),
					SizeBytes:    info.Size(),
					SourcePath:   targetPath,
				},
			}
			aggregates[ref.StoredName] = existing
			collection.TotalBytes += info.Size()
		}
		existing.item.BizReferences = append(existing.item.BizReferences, ref.Reference)
	}

	if len(aggregates) == 0 {
		return collection, nil
	}

	names := make([]string, 0, len(aggregates))
	for name := range aggregates {
		names = append(names, name)
	}
	sort.Strings(names)

	collection.Items = make([]backupArchiveManifestItem, 0, len(names))
	for _, name := range names {
		item := aggregates[name].item
		sort.Slice(item.BizReferences, func(i, j int) bool {
			if item.BizReferences[i].BizType != item.BizReferences[j].BizType {
				return item.BizReferences[i].BizType < item.BizReferences[j].BizType
			}
			if item.BizReferences[i].BizID == item.BizReferences[j].BizID {
				return item.BizReferences[i].LedgerID < item.BizReferences[j].LedgerID
			}
			return item.BizReferences[i].BizID < item.BizReferences[j].BizID
		})
		collection.Items = append(collection.Items, item)
	}
	return collection, nil
}

func (c *Controllers) listReferencedBackupAttachments(ctx context.Context) ([]backupReferencedAttachment, error) {
	if c.db == nil {
		return nil, nil
	}
	var refs []backupReferencedAttachment
	appendRefs := func(bizType, bizID, ledgerID string, attachments []string) {
		for _, raw := range attachments {
			storedName, originalName, ok := parseReferencedAttachment(raw)
			if !ok {
				continue
			}
			refs = append(refs, backupReferencedAttachment{
				StoredName:   storedName,
				OriginalName: originalName,
				Reference: backupAttachmentReference{
					BizType:  bizType,
					BizID:    bizID,
					LedgerID: ledgerID,
				},
			})
		}
	}

	var settlementTransactions []entities.SettlementTransaction
	if err := c.db.WithContext(ctx).Select("id", "ledger_id", "attachments").Find(&settlementTransactions).Error; err != nil {
		return nil, err
	}
	for _, item := range settlementTransactions {
		appendRefs("settlement_transaction", item.ID, item.LedgerID, item.Attachments)
	}

	var orderRequests []entities.OrderRequest
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&orderRequests).Error; err != nil {
		return nil, err
	}
	for _, item := range orderRequests {
		appendRefs("order_request", item.ID, "", item.EvidenceAttachments)
	}

	var storeTransfers []entities.StoreTransfer
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&storeTransfers).Error; err != nil {
		return nil, err
	}
	for _, item := range storeTransfers {
		appendRefs("store_transfer", item.ID, "", item.EvidenceAttachments)
	}

	var purchaseInbounds []entities.PurchaseInbound
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&purchaseInbounds).Error; err != nil {
		return nil, err
	}
	for _, item := range purchaseInbounds {
		appendRefs("purchase_inbound", item.ID, "", item.EvidenceAttachments)
	}

	var stockCounts []entities.StockCount
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&stockCounts).Error; err != nil {
		return nil, err
	}
	for _, item := range stockCounts {
		appendRefs("stock_count", item.ID, "", item.EvidenceAttachments)
	}

	var stockAdjusts []entities.StockAdjust
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&stockAdjusts).Error; err != nil {
		return nil, err
	}
	for _, item := range stockAdjusts {
		appendRefs("stock_adjust", item.ID, "", item.EvidenceAttachments)
	}

	var stockDamages []entities.StockDamage
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&stockDamages).Error; err != nil {
		return nil, err
	}
	for _, item := range stockDamages {
		appendRefs("stock_damage", item.ID, "", item.EvidenceAttachments)
	}

	var adHocPurchases []entities.AdHocPurchase
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&adHocPurchases).Error; err != nil {
		return nil, err
	}
	for _, item := range adHocPurchases {
		appendRefs("ad_hoc_purchase", item.ID, "", item.EvidenceAttachments)
	}

	var shipments []entities.Shipment
	if err := c.db.WithContext(ctx).Select("id", "receipt_attachments").Find(&shipments).Error; err != nil {
		return nil, err
	}
	for _, item := range shipments {
		appendRefs("shipment", item.ID, "", item.ReceiptAttachments)
	}

	var assets []entities.Asset
	if err := c.db.WithContext(ctx).Select("id", "photo_attachments").Find(&assets).Error; err != nil {
		return nil, err
	}
	for _, item := range assets {
		appendRefs("asset", item.ID, "", item.PhotoAttachments)
	}

	var assetClaims []entities.AssetClaim
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&assetClaims).Error; err != nil {
		return nil, err
	}
	for _, item := range assetClaims {
		appendRefs("asset_claim", item.ID, "", item.EvidenceAttachments)
	}

	var assetRepairs []entities.AssetRepair
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&assetRepairs).Error; err != nil {
		return nil, err
	}
	for _, item := range assetRepairs {
		appendRefs("asset_repair", item.ID, "", item.EvidenceAttachments)
	}

	var assetScraps []entities.AssetScrap
	if err := c.db.WithContext(ctx).Select("id", "evidence_attachments").Find(&assetScraps).Error; err != nil {
		return nil, err
	}
	for _, item := range assetScraps {
		appendRefs("asset_scrap", item.ID, "", item.EvidenceAttachments)
	}

	return refs, nil
}

func parseReferencedAttachment(raw string) (storedName string, originalName string, ok bool) {
	path := strings.TrimSpace(raw)
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err == nil {
		if strings.TrimSpace(parsed.Path) != "" {
			path = parsed.Path
		}
		originalName = sanitizeUploadedFilename(parsed.Query().Get("name"))
	}
	storedName, ok = settlementAttachmentStoredName(path)
	if !ok {
		return "", "", false
	}
	if originalName == "" {
		originalName = storedName
	}
	return storedName, originalName, true
}

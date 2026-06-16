package backup

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	q       repositories.Querier
	backup  BackupGateway
	storage StorageGateway
}

var ErrBackupUnavailable = errors.New("backup gateway not configured")

type referencedAttachment struct {
	StoredName   string
	OriginalName string
	Reference    AttachmentReference
}

type attachmentCollection struct {
	Items      []ArchiveManifestItem
	TotalBytes int64
}

type attachmentReferenceSource struct {
	BizType          string
	Query            string
	HasLedgerContext bool
}

var attachmentReferenceSources = []attachmentReferenceSource{
	{
		BizType:          "settlement_transaction",
		Query:            `SELECT id, ledger_id, CAST(attachments AS TEXT) FROM settlement_transactions`,
		HasLedgerContext: true,
	},
	{
		BizType: "order_request",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM order_requests`,
	},
	{
		BizType: "store_transfer",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM store_transfers`,
	},
	{
		BizType: "purchase_inbound",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM purchase_inbounds`,
	},
	{
		BizType: "stock_count",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM stock_counts`,
	},
	{
		BizType: "stock_adjust",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM stock_adjusts`,
	},
	{
		BizType: "stock_damage",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM stock_damages`,
	},
	{
		BizType: "ad_hoc_purchase",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM ad_hoc_purchases`,
	},
	{
		BizType: "shipment",
		Query:   `SELECT id, CAST(receipt_attachments AS TEXT) FROM shipments`,
	},
	{
		BizType: "asset",
		Query:   `SELECT id, CAST(photo_attachments AS TEXT) FROM assets`,
	},
	{
		BizType: "asset_claim",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM asset_claims`,
	},
	{
		BizType: "asset_repair",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM asset_repairs`,
	},
	{
		BizType: "asset_scrap",
		Query:   `SELECT id, CAST(evidence_attachments AS TEXT) FROM asset_scraps`,
	},
}

func New(q repositories.Querier, backup BackupGateway, storage StorageGateway) Contract {
	// 1. 返回“backup.New”的业务处理结果
	return &Service{q: q, backup: backup, storage: storage}
}

func (s *Service) Manifest(ctx context.Context) (*ManifestPreview, error) {
	// 1. 在“backup.Manifest”中校验业务分支条件
	if s.backup == nil {
		return nil, ErrBackupUnavailable
	}
	// 2. 调用“s.backup.Info”获取或更新“backup.Manifest”的业务数据
	dbInfo, err := s.backup.Info(ctx)
	// 3. 在“backup.Manifest”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“s.collectAttachments”获取或更新“backup.Manifest”的业务数据
	attachments, err := s.collectAttachments(ctx)
	// 5. 在“backup.Manifest”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“len”生成并返回“backup.Manifest”的业务处理结果
	return &ManifestPreview{
		DBPath:               dbInfo.DisplayPath,
		DBSizeBytes:          dbInfo.SizeBytes,
		AttachmentCount:      len(attachments.Items),
		AttachmentTotalBytes: attachments.TotalBytes,
		GeneratedAt:          time.Now().UTC(),
	}, nil
}

func (s *Service) PrepareArchive(ctx context.Context) (*PreparedArchive, func(), error) {
	// 1. 在“backup.PrepareArchive”中校验业务分支条件
	if s.backup == nil {
		return nil, nil, ErrBackupUnavailable
	}
	// 2. 调用“errors.New”校验“backup.PrepareArchive”的业务前置条件或分支条件
	if s.storage == nil {
		return nil, nil, errors.New("missing storage")
	}

	// 3. 调用“s.backup.Info”获取或更新“backup.PrepareArchive”的业务数据
	dbInfo, err := s.backup.Info(ctx)
	// 4. 在“backup.PrepareArchive”中校验业务分支条件
	if err != nil {
		return nil, nil, err
	}
	// 5. 调用“s.collectAttachments”获取或更新“backup.PrepareArchive”的业务数据
	attachments, err := s.collectAttachments(ctx)
	// 6. 在“backup.PrepareArchive”中校验业务分支条件
	if err != nil {
		return nil, nil, err
	}

	// 7. 调用“s.storage.CreateBackupWorkspace”获取或更新“backup.PrepareArchive”的业务数据
	workspace, err := s.storage.CreateBackupWorkspace(ctx)
	// 8. 在“backup.PrepareArchive”中校验业务分支条件
	if err != nil {
		return nil, nil, err
	}
	// 9. 在“backup.PrepareArchive”中计算并保存业务中间结果
	workDir := workspace.Path
	// 10. 调用“s.storage.RemoveBackupWorkspace”获取或更新“backup.PrepareArchive”的业务数据
	cleanup := func() { _ = s.storage.RemoveBackupWorkspace(context.Background(), workDir) }

	// 11. 调用“UTC”获取或更新“backup.PrepareArchive”的业务数据
	now := time.Now().UTC()
	// 12. 调用“filepath.Join”获取或更新“backup.PrepareArchive”的业务数据
	snapshotPath := filepath.Join(workDir, "snapshot.sqlite3")
	// 13. 调用“s.backup.Snapshot”校验“backup.PrepareArchive”的业务前置条件或分支条件
	if err := s.backup.Snapshot(ctx, snapshotPath); err != nil {
		cleanup()
		return nil, nil, err
	}
	// 14. 调用“os.Stat”校验“backup.PrepareArchive”的业务前置条件或分支条件
	if info, err := os.Stat(snapshotPath); err == nil {
		dbInfo.SizeBytes = info.Size()
	}

	// 15. 调用“buildArchiveFilename”获取或更新“backup.PrepareArchive”的业务数据
	filename := buildArchiveFilename(now)
	// 16. 调用“filepath.Join”获取或更新“backup.PrepareArchive”的业务数据
	archivePath := filepath.Join(workDir, filename)
	// 17. 调用“writeArchive”校验“backup.PrepareArchive”的业务前置条件或分支条件
	if err := writeArchive(archivePath, dbInfo, snapshotPath, attachments, now); err != nil {
		cleanup()
		return nil, nil, err
	}
	// 18. 调用“os.Stat”获取或更新“backup.PrepareArchive”的业务数据
	info, err := os.Stat(archivePath)
	// 19. 调用“cleanup”校验“backup.PrepareArchive”的业务前置条件或分支条件
	if err != nil {
		cleanup()
		return nil, nil, err
	}

	// 20. 调用“info.Size”生成并返回“backup.PrepareArchive”的业务处理结果
	return &PreparedArchive{
		Path:                 archivePath,
		Filename:             filename,
		SizeBytes:            info.Size(),
		GeneratedAt:          now,
		AttachmentCount:      len(attachments.Items),
		AttachmentTotalBytes: attachments.TotalBytes,
	}, cleanup, nil
}

func (s *Service) SaveArchive(ctx context.Context) (*SavedArchive, error) {
	// 1. 调用“strings.TrimSpace”校验“backup.SaveArchive”的业务前置条件或分支条件
	if s.storage == nil || strings.TrimSpace(s.storage.BackupDir()) == "" {
		return nil, ErrBackupDirNotConfigured
	}

	// 2. 调用“s.PrepareArchive”获取或更新“backup.SaveArchive”的业务数据
	archive, cleanup, err := s.PrepareArchive(ctx)
	// 3. 在“backup.SaveArchive”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“cleanup”获取或更新“backup.SaveArchive”的业务数据
	defer cleanup()

	// 5. 调用“s.storage.SaveBackupArchive”获取或更新“backup.SaveArchive”的业务数据
	saved, err := s.storage.SaveBackupArchive(ctx, SaveBackupArchiveRequest{
		SourcePath: archive.Path,
		Filename:   archive.Filename,
	})
	// 6. 在“backup.SaveArchive”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 7. 调用“filepath.ToSlash”生成并返回“backup.SaveArchive”的业务处理结果
	return &SavedArchive{
		Path:                 saved.Path,
		DisplayPath:          filepath.ToSlash(saved.Path),
		Filename:             saved.Filename,
		SizeBytes:            saved.SizeBytes,
		GeneratedAt:          archive.GeneratedAt,
		AttachmentCount:      archive.AttachmentCount,
		AttachmentTotalBytes: archive.AttachmentTotalBytes,
	}, nil
}

func (s *Service) ReferencedAttachmentFiles(ctx context.Context) (map[string]struct{}, error) {
	// 1. 调用“make”获取或更新“backup.ReferencedAttachmentFiles”的业务数据
	referenced := make(map[string]struct{})
	// 2. 在“backup.ReferencedAttachmentFiles”中校验业务分支条件
	if s.q == nil {
		return referenced, nil
	}
	// 3. 调用“s.listReferencedAttachments”获取或更新“backup.ReferencedAttachmentFiles”的业务数据
	items, err := s.listReferencedAttachments(ctx)
	// 4. 在“backup.ReferencedAttachmentFiles”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 在“backup.ReferencedAttachmentFiles”中遍历业务数据并逐项处理
	for _, item := range items {
		referenced[item.StoredName] = struct{}{}
	}
	// 6. 返回“backup.ReferencedAttachmentFiles”的业务处理结果
	return referenced, nil
}

func buildArchiveFilename(now time.Time) string {
	// 1. 调用“fmt.Sprintf”生成并返回“backup.buildArchiveFilename”的业务处理结果
	return fmt.Sprintf("cloudpsi-backup-%s.zip", now.UTC().Format("20060102T150405Z"))
}

func writeArchive(
	targetPath string,
	dbInfo *DatabaseInfo,
	snapshotPath string,
	attachments *attachmentCollection,
	now time.Time,
) error {
	// 1. 调用“os.Create”获取或更新“backup.writeArchive”的业务数据
	file, err := os.Create(targetPath)
	// 2. 在“backup.writeArchive”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 在“backup.writeArchive”中登记延迟执行的收尾逻辑
	defer func() { _ = file.Close() }()

	// 4. 调用“zip.NewWriter”获取或更新“backup.writeArchive”的业务数据
	archive := zip.NewWriter(file)

	// 5. 调用“addFileToZip”校验“backup.writeArchive”的业务前置条件或分支条件
	if err := addFileToZip(archive, DatabaseEntryName, snapshotPath); err != nil {
		return err
	}

	// 6. 在“backup.writeArchive”中计算并保存业务中间结果
	manifest := ArchiveManifest{
		GeneratedAt: now,
		Database: ArchiveDatabase{
			Path:       dbInfo.DisplayPath,
			EntryName:  DatabaseEntryName,
			SizeBytes:  dbInfo.SizeBytes,
			DriverName: dbInfo.DriverName,
		},
		Attachments: attachments.Items,
	}
	// 7. 调用“json.MarshalIndent”获取或更新“backup.writeArchive”的业务数据
	payload, err := json.MarshalIndent(manifest, "", "  ")
	// 8. 在“backup.writeArchive”中校验业务分支条件
	if err != nil {
		return err
	}
	// 9. 调用“archive.Create”获取或更新“backup.writeArchive”的业务数据
	entryWriter, err := archive.Create(ManifestEntryName)
	// 10. 在“backup.writeArchive”中校验业务分支条件
	if err != nil {
		return err
	}
	// 11. 调用“entryWriter.Write”校验“backup.writeArchive”的业务前置条件或分支条件
	if _, err := entryWriter.Write(payload); err != nil {
		return err
	}

	// 12. 调用“strings.TrimSpace”遍历并处理“backup.writeArchive”的业务数据
	for _, item := range attachments.Items {
		if strings.TrimSpace(item.SourcePath) == "" {
			continue
		}
		if err := addFileToZip(archive, item.ArchivePath, item.SourcePath); err != nil {
			return err
		}
	}

	// 13. 调用“archive.Close”生成并返回“backup.writeArchive”的业务处理结果
	return archive.Close()
}

func addFileToZip(archive *zip.Writer, entryName string, sourcePath string) error {
	// 1. 调用“os.Open”获取或更新“backup.addFileToZip”的业务数据
	sourceFile, err := os.Open(sourcePath)
	// 2. 在“backup.addFileToZip”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 在“backup.addFileToZip”中登记延迟执行的收尾逻辑
	defer func() { _ = sourceFile.Close() }()

	// 4. 调用“filepath.ToSlash”获取或更新“backup.addFileToZip”的业务数据
	header := &zip.FileHeader{
		Name:     filepath.ToSlash(entryName),
		Method:   zip.Deflate,
		Modified: time.Now(),
	}
	// 5. 调用“archive.CreateHeader”获取或更新“backup.addFileToZip”的业务数据
	writer, err := archive.CreateHeader(header)
	// 6. 在“backup.addFileToZip”中校验业务分支条件
	if err != nil {
		return err
	}
	// 7. 调用“io.Copy”获取或更新“backup.addFileToZip”的业务数据
	_, err = io.Copy(writer, sourceFile)
	// 8. 返回“backup.addFileToZip”的业务处理结果
	return err
}

func (s *Service) collectAttachments(ctx context.Context) (*attachmentCollection, error) {
	// 1. 在“backup.collectAttachments”中计算并保存业务中间结果
	collection := &attachmentCollection{}
	// 2. 在“backup.collectAttachments”中校验业务分支条件
	if s.q == nil || s.storage == nil {
		return collection, nil
	}

	// 3. 调用“s.listReferencedAttachments”获取或更新“backup.collectAttachments”的业务数据
	references, err := s.listReferencedAttachments(ctx)
	// 4. 在“backup.collectAttachments”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 5. 在“backup.collectAttachments”中声明业务处理所需数据
	type aggregate struct {
		item ArchiveManifestItem
	}
	// 6. 调用“make”获取或更新“backup.collectAttachments”的业务数据
	aggregates := make(map[string]*aggregate)
	// 7. 调用“s.storage.SettlementVoucherDir”获取或更新“backup.collectAttachments”的业务数据
	targetDir := s.storage.SettlementVoucherDir()
	// 8. 调用“filepath.Join”遍历并处理“backup.collectAttachments”的业务数据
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
				item: ArchiveManifestItem{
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

	// 9. 调用“len”校验“backup.collectAttachments”的业务前置条件或分支条件
	if len(aggregates) == 0 {
		return collection, nil
	}

	// 10. 调用“make”获取或更新“backup.collectAttachments”的业务数据
	names := make([]string, 0, len(aggregates))
	// 11. 调用“append”遍历并处理“backup.collectAttachments”的业务数据
	for name := range aggregates {
		names = append(names, name)
	}
	// 12. 调用“sort.Strings”获取或更新“backup.collectAttachments”的业务数据
	sort.Strings(names)

	// 13. 调用“make”获取或更新“backup.collectAttachments”的业务数据
	collection.Items = make([]ArchiveManifestItem, 0, len(names))
	// 14. 调用“sort.Slice”遍历并处理“backup.collectAttachments”的业务数据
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
	// 15. 返回“backup.collectAttachments”的业务处理结果
	return collection, nil
}

func (s *Service) listReferencedAttachments(ctx context.Context) ([]referencedAttachment, error) {
	// 1. 在“backup.listReferencedAttachments”中校验业务分支条件
	if s.q == nil {
		return nil, nil
	}
	// 2. 在“backup.listReferencedAttachments”中声明业务处理所需数据
	var refs []referencedAttachment
	// 3. 调用“parseReferencedAttachment”获取或更新“backup.listReferencedAttachments”的业务数据
	appendRefs := func(bizType, bizID, ledgerID string, attachments []string) {
		for _, raw := range attachments {
			storedName, originalName, ok := parseReferencedAttachment(raw)
			if !ok {
				continue
			}
			refs = append(refs, referencedAttachment{
				StoredName:   storedName,
				OriginalName: originalName,
				Reference: AttachmentReference{
					BizType:  bizType,
					BizID:    bizID,
					LedgerID: ledgerID,
				},
			})
		}
	}

	// 4. 调用“s.q.Query”遍历并处理“backup.listReferencedAttachments”的业务数据
	for _, source := range attachmentReferenceSources {
		rows, err := s.q.Query(ctx, source.Query)
		if err != nil {
			return nil, err
		}
		if rows == nil {
			continue
		}
		for rows.Next() {
			var (
				id          string
				ledgerID    string
				attachments sql.NullString
			)
			if source.HasLedgerContext {
				err = rows.Scan(&id, &ledgerID, &attachments)
			} else {
				err = rows.Scan(&id, &attachments)
			}
			if err != nil {
				rows.Close()
				return nil, err
			}
			items, err := decodeAttachmentList(attachments)
			if err != nil {
				rows.Close()
				return nil, err
			}
			appendRefs(source.BizType, id, ledgerID, items)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}

	// 5. 返回“backup.listReferencedAttachments”的业务处理结果
	return refs, nil
}

func decodeAttachmentList(raw sql.NullString) (entities.StringList, error) {
	// 1. 调用“strings.TrimSpace”校验“backup.decodeAttachmentList”的业务前置条件或分支条件
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return nil, nil
	}
	// 2. 在“backup.decodeAttachmentList”中声明业务处理所需数据
	var attachments entities.StringList
	// 3. 调用“attachments.Scan”校验“backup.decodeAttachmentList”的业务前置条件或分支条件
	if err := attachments.Scan(raw.String); err != nil {
		return nil, err
	}
	// 4. 返回“backup.decodeAttachmentList”的业务处理结果
	return attachments, nil
}

func parseReferencedAttachment(raw string) (storedName string, originalName string, ok bool) {
	// 1. 调用“strings.TrimSpace”获取或更新“backup.parseReferencedAttachment”的业务数据
	path := strings.TrimSpace(raw)
	// 2. 调用“url.Parse”获取或更新“backup.parseReferencedAttachment”的业务数据
	parsed, err := url.Parse(strings.TrimSpace(raw))
	// 3. 调用“strings.TrimSpace”校验“backup.parseReferencedAttachment”的业务前置条件或分支条件
	if err == nil {
		if strings.TrimSpace(parsed.Path) != "" {
			path = parsed.Path
		}
		originalName = sanitizeUploadedFilename(parsed.Query().Get("name"))
	}
	// 4. 调用“settlementAttachmentStoredName”获取或更新“backup.parseReferencedAttachment”的业务数据
	storedName, ok = settlementAttachmentStoredName(path)
	// 5. 在“backup.parseReferencedAttachment”中校验业务分支条件
	if !ok {
		return "", "", false
	}
	// 6. 在“backup.parseReferencedAttachment”中校验业务分支条件
	if originalName == "" {
		originalName = storedName
	}
	// 7. 返回“backup.parseReferencedAttachment”的业务处理结果
	return storedName, originalName, true
}

func settlementAttachmentStoredName(raw string) (string, bool) {
	// 1. 调用“strings.TrimSpace”获取或更新“backup.settlementAttachmentStoredName”的业务数据
	raw = strings.TrimSpace(raw)
	// 2. 在“backup.settlementAttachmentStoredName”中校验业务分支条件
	if raw == "" {
		return "", false
	}
	// 3. 在“backup.settlementAttachmentStoredName”中计算并保存业务中间结果
	target := raw
	// 4. 调用“strings.HasPrefix”校验“backup.settlementAttachmentStoredName”的业务前置条件或分支条件
	if !strings.HasPrefix(target, "/") {
		parsed, err := url.Parse(target)
		if err != nil {
			return "", false
		}
		target = parsed.Path
	}
	// 5. 在“backup.settlementAttachmentStoredName”中声明业务处理所需数据
	const marker = "/settlements/attachments/"
	// 6. 调用“strings.Index”获取或更新“backup.settlementAttachmentStoredName”的业务数据
	idx := strings.Index(target, marker)
	// 7. 在“backup.settlementAttachmentStoredName”中校验业务分支条件
	if idx < 0 {
		return "", false
	}
	// 8. 调用“filepath.Base”获取或更新“backup.settlementAttachmentStoredName”的业务数据
	name := filepath.Base(target[idx+len(marker):])
	// 9. 在“backup.settlementAttachmentStoredName”中校验业务分支条件
	if name == "" || name == "." {
		return "", false
	}
	// 10. 返回“backup.settlementAttachmentStoredName”的业务处理结果
	return name, true
}

func sanitizeUploadedFilename(name string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“backup.sanitizeUploadedFilename”的业务数据
	name = strings.TrimSpace(filepath.Base(name))
	// 2. 调用“strings.ReplaceAll”获取或更新“backup.sanitizeUploadedFilename”的业务数据
	name = strings.ReplaceAll(name, "\x00", "")
	// 3. 在“backup.sanitizeUploadedFilename”中校验业务分支条件
	if name == "." || name == "/" {
		return ""
	}
	// 4. 返回“backup.sanitizeUploadedFilename”的业务处理结果
	return name
}

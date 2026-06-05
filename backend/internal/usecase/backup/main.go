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
	backupgateway "cloudpsi-backend/internal/infrastructure/gateways/backup"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
)

type Service struct {
	q       repositories.Querier
	backup  backupgateway.Contract
	storage storagegateway.Contract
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

func New(q repositories.Querier, backup backupgateway.Contract, storage storagegateway.Contract) Contract {
	return &Service{q: q, backup: backup, storage: storage}
}

func (s *Service) Manifest(ctx context.Context) (*ManifestPreview, error) {
	if s.backup == nil {
		return nil, ErrBackupUnavailable
	}
	dbInfo, err := s.backup.Info(ctx)
	if err != nil {
		return nil, err
	}
	attachments, err := s.collectAttachments(ctx)
	if err != nil {
		return nil, err
	}
	return &ManifestPreview{
		DBPath:               dbInfo.DisplayPath,
		DBSizeBytes:          dbInfo.SizeBytes,
		AttachmentCount:      len(attachments.Items),
		AttachmentTotalBytes: attachments.TotalBytes,
		GeneratedAt:          time.Now().UTC(),
	}, nil
}

func (s *Service) PrepareArchive(ctx context.Context) (*PreparedArchive, func(), error) {
	if s.backup == nil {
		return nil, nil, ErrBackupUnavailable
	}
	if s.storage == nil {
		return nil, nil, errors.New("missing storage")
	}

	dbInfo, err := s.backup.Info(ctx)
	if err != nil {
		return nil, nil, err
	}
	attachments, err := s.collectAttachments(ctx)
	if err != nil {
		return nil, nil, err
	}

	workspace, err := s.storage.CreateBackupWorkspace(ctx)
	if err != nil {
		return nil, nil, err
	}
	workDir := workspace.Path
	cleanup := func() { _ = s.storage.RemoveBackupWorkspace(context.Background(), workDir) }

	now := time.Now().UTC()
	snapshotPath := filepath.Join(workDir, "snapshot.sqlite3")
	if err := s.backup.Snapshot(ctx, snapshotPath); err != nil {
		cleanup()
		return nil, nil, err
	}
	if info, err := os.Stat(snapshotPath); err == nil {
		dbInfo.SizeBytes = info.Size()
	}

	filename := buildArchiveFilename(now)
	archivePath := filepath.Join(workDir, filename)
	if err := writeArchive(archivePath, dbInfo, snapshotPath, attachments, now); err != nil {
		cleanup()
		return nil, nil, err
	}
	info, err := os.Stat(archivePath)
	if err != nil {
		cleanup()
		return nil, nil, err
	}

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
	if s.storage == nil || strings.TrimSpace(s.storage.BackupDir()) == "" {
		return nil, storagegateway.ErrBackupDirNotConfigured
	}

	archive, cleanup, err := s.PrepareArchive(ctx)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	saved, err := s.storage.SaveBackupArchive(ctx, storagegateway.SaveBackupArchiveRequest{
		SourcePath: archive.Path,
		Filename:   archive.Filename,
	})
	if err != nil {
		return nil, err
	}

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
	referenced := make(map[string]struct{})
	if s.q == nil {
		return referenced, nil
	}
	items, err := s.listReferencedAttachments(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		referenced[item.StoredName] = struct{}{}
	}
	return referenced, nil
}

func buildArchiveFilename(now time.Time) string {
	return fmt.Sprintf("cloudpsi-backup-%s.zip", now.UTC().Format("20060102T150405Z"))
}

func writeArchive(
	targetPath string,
	dbInfo *backupgateway.DatabaseInfo,
	snapshotPath string,
	attachments *attachmentCollection,
	now time.Time,
) error {
	file, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	archive := zip.NewWriter(file)

	if err := addFileToZip(archive, DatabaseEntryName, snapshotPath); err != nil {
		return err
	}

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
	payload, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	entryWriter, err := archive.Create(ManifestEntryName)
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

func (s *Service) collectAttachments(ctx context.Context) (*attachmentCollection, error) {
	collection := &attachmentCollection{}
	if s.q == nil || s.storage == nil {
		return collection, nil
	}

	references, err := s.listReferencedAttachments(ctx)
	if err != nil {
		return nil, err
	}

	type aggregate struct {
		item ArchiveManifestItem
	}
	aggregates := make(map[string]*aggregate)
	targetDir := s.storage.SettlementVoucherDir()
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

	if len(aggregates) == 0 {
		return collection, nil
	}

	names := make([]string, 0, len(aggregates))
	for name := range aggregates {
		names = append(names, name)
	}
	sort.Strings(names)

	collection.Items = make([]ArchiveManifestItem, 0, len(names))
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

func (s *Service) listReferencedAttachments(ctx context.Context) ([]referencedAttachment, error) {
	if s.q == nil {
		return nil, nil
	}
	var refs []referencedAttachment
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

	return refs, nil
}

func decodeAttachmentList(raw sql.NullString) (entities.StringList, error) {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return nil, nil
	}
	var attachments entities.StringList
	if err := attachments.Scan(raw.String); err != nil {
		return nil, err
	}
	return attachments, nil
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

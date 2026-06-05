package backup

import (
	"context"
	"time"
)

const (
	ArchiveContentType = "application/zip"
	DatabaseEntryName  = "database.sqlite3"
	ManifestEntryName  = "manifest.json"
)

type Contract interface {
	Manifest(ctx context.Context) (*ManifestPreview, error)
	PrepareArchive(ctx context.Context) (*PreparedArchive, func(), error)
	SaveArchive(ctx context.Context) (*SavedArchive, error)
	ReferencedAttachmentFiles(ctx context.Context) (map[string]struct{}, error)
}

type ManifestPreview struct {
	DBPath               string    `json:"db_path"`
	DBSizeBytes          int64     `json:"db_size_bytes"`
	AttachmentCount      int       `json:"attachment_count"`
	AttachmentTotalBytes int64     `json:"attachment_total_bytes"`
	GeneratedAt          time.Time `json:"generated_at"`
}

type PreparedArchive struct {
	Path                 string
	Filename             string
	SizeBytes            int64
	GeneratedAt          time.Time
	AttachmentCount      int
	AttachmentTotalBytes int64
}

type SavedArchive struct {
	Path                 string    `json:"path"`
	DisplayPath          string    `json:"display_path"`
	Filename             string    `json:"filename"`
	SizeBytes            int64     `json:"size_bytes"`
	GeneratedAt          time.Time `json:"generated_at"`
	AttachmentCount      int       `json:"attachment_count"`
	AttachmentTotalBytes int64     `json:"attachment_total_bytes"`
}

type ArchiveManifest struct {
	GeneratedAt time.Time             `json:"generated_at"`
	Database    ArchiveDatabase       `json:"database"`
	Attachments []ArchiveManifestItem `json:"attachments"`
}

type ArchiveDatabase struct {
	Path       string `json:"path"`
	EntryName  string `json:"entry_name"`
	SizeBytes  int64  `json:"size_bytes"`
	DriverName string `json:"driver_name"`
}

type ArchiveManifestItem struct {
	StoredName    string                `json:"stored_name"`
	OriginalName  string                `json:"original_name"`
	ArchivePath   string                `json:"archive_path"`
	SizeBytes     int64                 `json:"size_bytes"`
	BizReferences []AttachmentReference `json:"biz_references"`
	SourcePath    string                `json:"-"`
}

type AttachmentReference struct {
	BizType  string `json:"biz_type"`
	BizID    string `json:"biz_id"`
	LedgerID string `json:"ledger_id,omitempty"`
}

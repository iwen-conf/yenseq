package settlementattachment

import (
	"context"
	"mime/multipart"
)

type Contract interface {
	Store(ctx context.Context, params StoreParams) (*StoredAttachment, error)
	Get(ctx context.Context, storedName string) (*AttachmentFile, error)
	Sweep(ctx context.Context) error
	Directory() string
}

type StoreParams struct {
	Header       *multipart.FileHeader
	OriginalName string
	Extension    string
}

type StoredAttachment struct {
	StoredName   string
	OriginalName string
	Path         string
	SizeBytes    int64
}

type AttachmentFile struct {
	StoredName string
	Path       string
	SizeBytes  int64
}

package settlementattachment

import (
	"context"
	"errors"
	"mime/multipart"
	"time"
)

var (
	ErrStorageCapacityExceeded = errors.New("storage capacity exceeded")
	ErrAttachmentNotFound      = errors.New("file not found")
)

type StoreSettlementVoucherRequest struct {
	Header       *multipart.FileHeader
	OriginalName string
	Extension    string
}

type StoredSettlementVoucher struct {
	StoredName string
	Path       string
	SizeBytes  int64
}

type SettlementVoucherFile struct {
	StoredName string
	Path       string
	SizeBytes  int64
}

type StorageGateway interface {
	SettlementVoucherDir() string
	StoreSettlementVoucher(ctx context.Context, req StoreSettlementVoucherRequest) (*StoredSettlementVoucher, error)
	GetSettlementVoucher(ctx context.Context, storedName string) (*SettlementVoucherFile, error)
	SweepSettlementVouchers(ctx context.Context, now time.Time, referenced map[string]struct{}) error
}

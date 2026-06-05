package settlementattachment

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
)

type ReferenceProvider interface {
	ReferencedAttachmentFiles(ctx context.Context) (map[string]struct{}, error)
}

type Service struct {
	storage    storagegateway.Contract
	references ReferenceProvider
}

func NewService(storage storagegateway.Contract, references ReferenceProvider) Contract {
	return &Service{storage: storage, references: references}
}

func (s *Service) Store(ctx context.Context, params StoreParams) (*StoredAttachment, error) {
	if s == nil || s.storage == nil {
		return nil, errors.New("missing settlement attachment storage")
	}
	referenced, err := s.referencedFiles(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.storage.SweepSettlementVouchers(ctx, time.Now().UTC(), referenced); err != nil {
		return nil, err
	}

	stored, err := s.storage.StoreSettlementVoucher(ctx, storagegateway.StoreSettlementVoucherRequest{
		Header:       params.Header,
		OriginalName: strings.TrimSpace(params.OriginalName),
		Extension:    strings.TrimSpace(params.Extension),
	})
	if err != nil {
		return nil, err
	}
	return &StoredAttachment{
		StoredName:   stored.StoredName,
		OriginalName: strings.TrimSpace(params.OriginalName),
		Path:         stored.Path,
		SizeBytes:    stored.SizeBytes,
	}, nil
}

func (s *Service) Get(ctx context.Context, storedName string) (*AttachmentFile, error) {
	if s == nil || s.storage == nil {
		return nil, errors.New("missing settlement attachment storage")
	}
	storedName = filepath.Base(strings.TrimSpace(storedName))
	if storedName == "" || storedName == "." {
		return nil, storagegateway.ErrNotFound
	}
	file, err := s.storage.GetSettlementVoucher(ctx, storedName)
	if err != nil {
		return nil, err
	}
	return &AttachmentFile{
		StoredName: file.StoredName,
		Path:       file.Path,
		SizeBytes:  file.SizeBytes,
	}, nil
}

func (s *Service) Sweep(ctx context.Context) error {
	if s == nil || s.storage == nil {
		return errors.New("missing settlement attachment storage")
	}
	referenced, err := s.referencedFiles(ctx)
	if err != nil {
		return err
	}
	return s.storage.SweepSettlementVouchers(ctx, time.Now().UTC(), referenced)
}

func (s *Service) Directory() string {
	if s == nil || s.storage == nil {
		return ""
	}
	return s.storage.SettlementVoucherDir()
}

func (s *Service) referencedFiles(ctx context.Context) (map[string]struct{}, error) {
	if s.references == nil {
		return map[string]struct{}{}, nil
	}
	return s.references.ReferencedAttachmentFiles(ctx)
}

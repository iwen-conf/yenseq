package settlementattachment

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
)

type ReferenceProvider interface {
	ReferencedAttachmentFiles(ctx context.Context) (map[string]struct{}, error)
}

type Service struct {
	storage    StorageGateway
	references ReferenceProvider
}

func New(storage StorageGateway, references ReferenceProvider) Contract {
	// 1. 返回“settlementattachment.New”的业务处理结果
	return &Service{storage: storage, references: references}
}

func (s *Service) Store(ctx context.Context, params StoreParams) (*StoredAttachment, error) {
	// 1. 调用“errors.New”校验“settlementattachment.Store”的业务前置条件或分支条件
	if s == nil || s.storage == nil {
		return nil, errors.New("missing settlement attachment storage")
	}
	// 2. 调用“s.referencedFiles”获取或更新“settlementattachment.Store”的业务数据
	referenced, err := s.referencedFiles(ctx)
	// 3. 在“settlementattachment.Store”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“s.storage.SweepSettlementVouchers”校验“settlementattachment.Store”的业务前置条件或分支条件
	if err := s.storage.SweepSettlementVouchers(ctx, time.Now().UTC(), referenced); err != nil {
		return nil, err
	}

	// 5. 调用“s.storage.StoreSettlementVoucher”获取或更新“settlementattachment.Store”的业务数据
	stored, err := s.storage.StoreSettlementVoucher(ctx, StoreSettlementVoucherRequest{
		Header:       params.Header,
		OriginalName: strings.TrimSpace(params.OriginalName),
		Extension:    strings.TrimSpace(params.Extension),
	})
	// 6. 在“settlementattachment.Store”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“strings.TrimSpace”生成并返回“settlementattachment.Store”的业务处理结果
	return &StoredAttachment{
		StoredName:   stored.StoredName,
		OriginalName: strings.TrimSpace(params.OriginalName),
		Path:         stored.Path,
		SizeBytes:    stored.SizeBytes,
	}, nil
}

func (s *Service) Get(ctx context.Context, storedName string) (*AttachmentFile, error) {
	// 1. 调用“errors.New”校验“settlementattachment.Get”的业务前置条件或分支条件
	if s == nil || s.storage == nil {
		return nil, errors.New("missing settlement attachment storage")
	}
	// 2. 调用“filepath.Base”获取或更新“settlementattachment.Get”的业务数据
	storedName = filepath.Base(strings.TrimSpace(storedName))
	// 3. 在“settlementattachment.Get”中校验业务分支条件
	if storedName == "" || storedName == "." {
		return nil, ErrAttachmentNotFound
	}
	// 4. 调用“s.storage.GetSettlementVoucher”获取或更新“settlementattachment.Get”的业务数据
	file, err := s.storage.GetSettlementVoucher(ctx, storedName)
	// 5. 在“settlementattachment.Get”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 返回“settlementattachment.Get”的业务处理结果
	return &AttachmentFile{
		StoredName: file.StoredName,
		Path:       file.Path,
		SizeBytes:  file.SizeBytes,
	}, nil
}

func (s *Service) Sweep(ctx context.Context) error {
	// 1. 调用“errors.New”校验“settlementattachment.Sweep”的业务前置条件或分支条件
	if s == nil || s.storage == nil {
		return errors.New("missing settlement attachment storage")
	}
	// 2. 调用“s.referencedFiles”获取或更新“settlementattachment.Sweep”的业务数据
	referenced, err := s.referencedFiles(ctx)
	// 3. 在“settlementattachment.Sweep”中校验业务分支条件
	if err != nil {
		return err
	}
	// 4. 调用“s.storage.SweepSettlementVouchers”生成并返回“settlementattachment.Sweep”的业务处理结果
	return s.storage.SweepSettlementVouchers(ctx, time.Now().UTC(), referenced)
}

func (s *Service) Directory() string {
	// 1. 在“settlementattachment.Directory”中校验业务分支条件
	if s == nil || s.storage == nil {
		return ""
	}
	// 2. 调用“s.storage.SettlementVoucherDir”生成并返回“settlementattachment.Directory”的业务处理结果
	return s.storage.SettlementVoucherDir()
}

func (s *Service) referencedFiles(ctx context.Context) (map[string]struct{}, error) {
	// 1. 在“settlementattachment.referencedFiles”中校验业务分支条件
	if s.references == nil {
		return map[string]struct{}{}, nil
	}
	// 2. 调用“s.references.ReferencedAttachmentFiles”生成并返回“settlementattachment.referencedFiles”的业务处理结果
	return s.references.ReferencedAttachmentFiles(ctx)
}

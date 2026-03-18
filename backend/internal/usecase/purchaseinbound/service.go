package purchaseinbound

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const docType = "PurchaseInbound"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if strings.TrimSpace(p.SupplierName) == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	for _, ln := range p.Lines {
		if strings.TrimSpace(ln.ProductName) == "" {
			return nil, errors.New("PRODUCT_REQUIRED")
		}
		if ln.Qty <= 0 {
			return nil, errors.New("INVALID_QTY")
		}
		if ln.UnitPriceCents < 0 {
			return nil, errors.New("INVALID_UNIT_PRICE")
		}
	}

	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	var doc *entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		warehouse, err := shared.EnsureDefaultWarehouse(tx)
		if err != nil {
			return err
		}
		supplier, err := shared.GetOrCreateSupplier(tx, p.SupplierName)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		docID := uuid.NewString()
		doc = &entities.PurchaseInbound{
			ID:            docID,
			No:            shared.GenerateDocNo("PI", occurredAt),
			Status:        shared.DocStatusDraft,
			SupplierID:    supplier.ID,
			SupplierName:  supplier.Name,
			WarehouseID:   warehouse.ID,
			WarehouseName: warehouse.Name,
			OccurredAt:    occurredAt,
			Remark:        strings.TrimSpace(p.Remark),
			CreatedBy:     p.CreatedBy,
			CreatedAt:     now,
		}
		if err := tx.Create(doc).Error; err != nil {
			return err
		}

		lines := make([]entities.PurchaseInboundLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			product, err := shared.GetOrCreateProduct(tx, ln.ProductName)
			if err != nil {
				return err
			}
			lines = append(lines, entities.PurchaseInboundLine{
				ID:                uuid.NewString(),
				PurchaseInboundID: doc.ID,
				ProductID:         product.ID,
				ProductName:       product.Name,
				Qty:               ln.Qty,
				UnitPriceCents:    ln.UnitPriceCents,
				CreatedAt:         now,
			})
		}
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines

		return shared.WriteAuditLog(tx, "purchase_inbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"supplier_name": doc.SupplierName,
			"line_count":    len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "purchase_inbound.submitted", func(doc *entities.PurchaseInbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if doc.Status != shared.DocStatusPendingReview {
			return errors.New("INVALID_STATUS")
		}

		now := time.Now().UTC()
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		var amountDueCents int64
		for _, ln := range doc.Lines {
			amountDueCents += ln.Qty * ln.UnitPriceCents
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementInboundPurchase,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      ln.Qty,
				UnitCostCents: ln.UnitPriceCents,
				DocType:       docType,
				DocID:         doc.ID,
				DocNo:         doc.No,
				OccurredAt:    doc.OccurredAt,
				CreatedBy:     actorID,
				CreatedAt:     now,
			})
		}
		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}
		if err := shared.CreateLedgerIfAbsent(tx, shared.CreateLedgerParams{
			Direction:        shared.SettlementDirectionPayable,
			CounterpartyType: shared.SettlementCounterpartySupplier,
			CounterpartyID:   doc.SupplierID,
			CounterpartyName: doc.SupplierName,
			SourceDocType:    docType,
			SourceDocID:      doc.ID,
			SourceDocNo:      doc.No,
			AmountDueCents:   amountDueCents,
			OccurredAt:       doc.OccurredAt,
			CreatedBy:        actorID,
		}); err != nil {
			return err
		}

		doc.Status = shared.DocStatusCompleted
		doc.ApprovedBy = actorID
		doc.ApprovedAt = now
		doc.CompletedAt = now
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}

		return shared.WriteAuditLog(tx, "purchase_inbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
			return errors.New("INVALID_STATUS")
		}
		doc.Status = shared.DocStatusCanceled
		doc.CanceledBy = actorID
		doc.CanceledAt = time.Now().UTC()
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(tx, "purchase_inbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var docs []entities.PurchaseInbound
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

func (s *Service) transition(
	ctx context.Context,
	documentID string,
	actorID string,
	fromStatus string,
	toStatus string,
	action string,
	mutate func(doc *entities.PurchaseInbound),
) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if doc.Status != fromStatus {
			return errors.New("INVALID_STATUS")
		}
		doc.Status = toStatus
		if mutate != nil {
			mutate(&doc)
		}
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(tx, action, docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

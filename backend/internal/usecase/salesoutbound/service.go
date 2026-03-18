package salesoutbound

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

const docType = "SalesOutbound"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesOutbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if strings.TrimSpace(p.CustomerName) == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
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

	var doc *entities.SalesOutbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		warehouse, err := shared.EnsureDefaultWarehouse(tx)
		if err != nil {
			return err
		}
		customer, err := shared.GetOrCreateCustomer(tx, p.CustomerName)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		doc = &entities.SalesOutbound{
			ID:            uuid.NewString(),
			No:            shared.GenerateDocNo("SO", occurredAt),
			Status:        shared.DocStatusDraft,
			CustomerID:    customer.ID,
			CustomerName:  customer.Name,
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

		lines := make([]entities.SalesOutboundLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			product, err := shared.GetOrCreateProduct(tx, ln.ProductName)
			if err != nil {
				return err
			}
			lines = append(lines, entities.SalesOutboundLine{
				ID:              uuid.NewString(),
				SalesOutboundID: doc.ID,
				ProductID:       product.ID,
				ProductName:     product.Name,
				Qty:             ln.Qty,
				UnitPriceCents:  ln.UnitPriceCents,
				CreatedAt:       now,
			})
		}
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines
		return shared.WriteAuditLog(tx, "sales_outbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"customer_name": doc.CustomerName,
			"line_count":    len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.SalesOutbound, error) {
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "sales_outbound.submitted", func(doc *entities.SalesOutbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID string) (*entities.SalesOutbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.SalesOutbound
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
			onHand, err := shared.CurrentOnHand(tx, doc.WarehouseID, ln.ProductID)
			if err != nil {
				return err
			}
			if onHand < ln.Qty {
				return errors.New("INSUFFICIENT_STOCK")
			}
			movements = append(movements, entities.StockMovement{
				ID:           uuid.NewString(),
				MovementType: shared.MovementOutboundSale,
				WarehouseID:  doc.WarehouseID,
				ProductID:    ln.ProductID,
				QtyDelta:     -ln.Qty,
				DocType:      docType,
				DocID:        doc.ID,
				DocNo:        doc.No,
				OccurredAt:   doc.OccurredAt,
				CreatedBy:    actorID,
				CreatedAt:    now,
			})
		}
		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}
		if err := shared.CreateLedgerIfAbsent(tx, shared.CreateLedgerParams{
			Direction:        shared.SettlementDirectionReceivable,
			CounterpartyType: shared.SettlementCounterpartyCustomer,
			CounterpartyID:   doc.CustomerID,
			CounterpartyName: doc.CustomerName,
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
		return shared.WriteAuditLog(tx, "sales_outbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID string) (*entities.SalesOutbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.SalesOutbound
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
		return shared.WriteAuditLog(tx, "sales_outbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.SalesOutbound, error) {
	var doc entities.SalesOutbound
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.SalesOutbound, error) {
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var docs []entities.SalesOutbound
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
	mutate func(doc *entities.SalesOutbound),
) (*entities.SalesOutbound, error) {
	var doc entities.SalesOutbound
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
		return shared.WriteAuditLog(tx, action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

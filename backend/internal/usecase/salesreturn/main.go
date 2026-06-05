package salesreturn

import (
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const docType = "SalesReturn"
const sourceDocType = "SalesOutbound"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionCreateSalesReturn, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return nil, errors.New("SOURCE_DOC_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	var doc *entities.SalesReturn
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var source entities.SalesOutbound
		if err := tx.Preload("Lines").First(&source, "id = ?", p.SourceDocID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("SOURCE_DOC_NOT_FOUND")
			}
			return err
		}
		if source.Status != shared.DocStatusCompleted {
			return errors.New("SOURCE_DOC_STATUS_INVALID")
		}

		remaining, err := remainingSalesReturnQty(tx, source.ID)
		if err != nil {
			return err
		}
		selected, err := pickSalesReturnLines(source.Lines, remaining, p.Lines)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		doc = &entities.SalesReturn{
			ID:            uuid.NewString(),
			No:            shared.GenerateDocNo("SR", occurredAt),
			Status:        shared.DocStatusDraft,
			SourceDocType: sourceDocType,
			SourceDocID:   source.ID,
			SourceDocNo:   source.No,
			CustomerID:    source.CustomerID,
			CustomerName:  source.CustomerName,
			StoreID:       source.StoreID,
			OrgNodeID:     source.OrgNodeID,
			WarehouseID:   source.WarehouseID,
			WarehouseName: source.WarehouseName,
			DueAt:         occurredAt,
			OccurredAt:    occurredAt,
			Remark:        strings.TrimSpace(p.Remark),
			CreatedBy:     p.CreatedBy,
			CreatedAt:     now,
		}

		lines := make([]entities.SalesReturnLine, 0, len(selected))
		for _, item := range selected {
			tax := shared.CalculateTaxSummary(item.Qty, item.UnitPriceCents, item.TaxMode, item.TaxRateBps)
			doc.AmountExclTaxCents += tax.LineSubtotalCents
			doc.AmountTaxCents += tax.LineTaxCents
			lines = append(lines, entities.SalesReturnLine{
				ID:                uuid.NewString(),
				SalesReturnID:     doc.ID,
				SourceLineID:      item.ID,
				ProductID:         item.ProductID,
				ProductName:       item.ProductName,
				Qty:               item.Qty,
				UnitPriceCents:    item.UnitPriceCents,
				UnitCostCents:     item.UnitCostCents,
				TaxMode:           tax.TaxMode,
				TaxRateBps:        tax.TaxRateBps,
				LineSubtotalCents: tax.LineSubtotalCents,
				LineTaxCents:      tax.LineTaxCents,
				LineTotalCents:    tax.LineTotalCents,
				LineCostCents:     item.UnitCostCents * item.Qty,
				CreatedAt:         now,
			})
		}
		doc.AmountTotalCents = doc.AmountExclTaxCents + doc.AmountTaxCents
		if err := tx.Create(doc).Error; err != nil {
			return err
		}
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "sales_return.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
			"line_count":    len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.SalesReturn, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionSubmitSalesReturn, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "sales_return.submitted", func(doc *entities.SalesReturn) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionReviewSalesReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.SalesReturn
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
		for _, ln := range doc.Lines {
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementInboundSalesReturn,
				StoreID:       doc.StoreID,
				OrgNodeID:     doc.OrgNodeID,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      ln.Qty,
				UnitCostCents: ln.UnitCostCents,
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
		if err := shared.CreateLedgerIfAbsent(ctx, sqlitepersist.NewGormTxQuerier(tx), shared.CreateLedgerParams{
			Direction:        shared.SettlementDirectionPayable,
			CounterpartyType: shared.SettlementCounterpartyCustomer,
			CounterpartyID:   doc.CustomerID,
			CounterpartyName: doc.CustomerName,
			SourceDocType:    docType,
			SourceDocID:      doc.ID,
			SourceDocNo:      doc.No,
			AmountDueCents:   doc.AmountTotalCents,
			DueAt:            doc.DueAt,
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "sales_return.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
			"line_count":    len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionCancelSalesReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.SalesReturn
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "sales_return.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.SalesReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.SalesReturn
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.SalesReturn, error) {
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
	var docs []entities.SalesReturn
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutator func(*entities.SalesReturn)) (*entities.SalesReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.SalesReturn
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if doc.Status != fromStatus {
			return errors.New("INVALID_STATUS")
		}
		doc.Status = toStatus
		if mutator != nil {
			mutator(&doc)
		}
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), action, docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func remainingSalesReturnQty(tx *gorm.DB, sourceDocID string) (map[string]int64, error) {
	type row struct {
		SourceLineID string
		Qty          int64
	}
	var rows []row
	if err := tx.Table("sales_return_lines srl").
		Select("srl.source_line_id as source_line_id, coalesce(sum(srl.qty), 0) as qty").
		Joins("join sales_returns sr on sr.id = srl.sales_return_id").
		Where("sr.source_doc_id = ? AND sr.status <> ?", sourceDocID, shared.DocStatusCanceled).
		Group("srl.source_line_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := map[string]int64{}
	for _, item := range rows {
		result[item.SourceLineID] = item.Qty
	}
	return result, nil
}

func pickSalesReturnLines(sourceLines []entities.SalesOutboundLine, returnedQty map[string]int64, requested []LineParam) ([]entities.SalesOutboundLine, error) {
	lineByID := make(map[string]entities.SalesOutboundLine, len(sourceLines))
	selected := make([]entities.SalesOutboundLine, 0, len(sourceLines))
	for _, line := range sourceLines {
		lineByID[line.ID] = line
	}
	if len(requested) == 0 {
		for _, line := range sourceLines {
			remaining := line.Qty - returnedQty[line.ID]
			if remaining <= 0 {
				continue
			}
			line.Qty = remaining
			selected = append(selected, line)
		}
		if len(selected) == 0 {
			return nil, errors.New("NOTHING_TO_RETURN")
		}
		return selected, nil
	}
	for _, item := range requested {
		line, ok := lineByID[strings.TrimSpace(item.SourceLineID)]
		if !ok {
			return nil, errors.New("SOURCE_LINE_NOT_FOUND")
		}
		if item.Qty <= 0 {
			return nil, errors.New("INVALID_QTY")
		}
		remaining := line.Qty - returnedQty[line.ID]
		if item.Qty > remaining {
			return nil, errors.New("RETURN_QTY_EXCEEDS_REMAINING")
		}
		line.Qty = item.Qty
		selected = append(selected, line)
	}
	return selected, nil
}

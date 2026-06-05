package purchasereturn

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

const docType = "PurchaseReturn"
const sourceDocType = "PurchaseInbound"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionCreatePurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return nil, errors.New("SOURCE_DOC_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	var doc *entities.PurchaseReturn
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var source entities.PurchaseInbound
		if err := tx.Preload("Lines").First(&source, "id = ?", p.SourceDocID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("SOURCE_DOC_NOT_FOUND")
			}
			return err
		}
		if source.Status != shared.DocStatusCompleted {
			return errors.New("SOURCE_DOC_STATUS_INVALID")
		}

		remaining, err := remainingPurchaseReturnQty(tx, source.ID)
		if err != nil {
			return err
		}
		selected, err := pickPurchaseReturnLines(source.Lines, remaining, p.Lines)
		if err != nil {
			return err
		}

		var supplier entities.Supplier
		if err := tx.First(&supplier, "id = ?", source.SupplierID).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		doc = &entities.PurchaseReturn{
			ID:            uuid.NewString(),
			No:            shared.GenerateDocNo("PR", occurredAt),
			Status:        shared.DocStatusDraft,
			SourceDocType: sourceDocType,
			SourceDocID:   source.ID,
			SourceDocNo:   source.No,
			SupplierID:    source.SupplierID,
			SupplierName:  source.SupplierName,
			StoreID:       source.StoreID,
			OrgNodeID:     source.OrgNodeID,
			WarehouseID:   source.WarehouseID,
			WarehouseName: source.WarehouseName,
			DueAt:         shared.NormalizeDueAt(occurredAt, supplier.PaymentTermDays),
			OccurredAt:    occurredAt,
			Remark:        strings.TrimSpace(p.Remark),
			CreatedBy:     p.CreatedBy,
			CreatedAt:     now,
		}

		lines := make([]entities.PurchaseReturnLine, 0, len(selected))
		for _, item := range selected {
			tax := shared.CalculateTaxSummary(item.Qty, item.UnitPriceCents, item.TaxMode, item.TaxRateBps)
			doc.AmountExclTaxCents += tax.LineSubtotalCents
			doc.AmountTaxCents += tax.LineTaxCents
			lines = append(lines, entities.PurchaseReturnLine{
				ID:                uuid.NewString(),
				PurchaseReturnID:  doc.ID,
				SourceLineID:      item.ID,
				ProductID:         item.ProductID,
				ProductName:       item.ProductName,
				Qty:               item.Qty,
				UnitPriceCents:    item.UnitPriceCents,
				TaxMode:           tax.TaxMode,
				TaxRateBps:        tax.TaxRateBps,
				LineSubtotalCents: tax.LineSubtotalCents,
				LineTaxCents:      tax.LineTaxCents,
				LineTotalCents:    tax.LineTotalCents,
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "purchase_return.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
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

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseReturn, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionSubmitPurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "purchase_return.submitted", func(doc *entities.PurchaseReturn) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionReviewPurchaseReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.PurchaseReturn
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
		amountDueCents := doc.AmountTotalCents
		for _, ln := range doc.Lines {
			onHand, err := shared.CurrentOnHand(ctx, sqlitepersist.NewGormTxQuerier(tx), doc.WarehouseID, ln.ProductID)
			if err != nil {
				return err
			}
			if onHand < ln.Qty {
				return errors.New("INSUFFICIENT_STOCK")
			}
			unitCostCents := int64(0)
			if ln.Qty > 0 {
				unitCostCents = ln.LineSubtotalCents / ln.Qty
				if unitCostCents == 0 {
					unitCostCents = ln.UnitPriceCents
				}
			}
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementOutboundPurchaseReturn,
				StoreID:       doc.StoreID,
				OrgNodeID:     doc.OrgNodeID,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      -ln.Qty,
				UnitCostCents: unitCostCents,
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
			Direction:        shared.SettlementDirectionReceivable,
			CounterpartyType: shared.SettlementCounterpartySupplier,
			CounterpartyID:   doc.SupplierID,
			CounterpartyName: doc.SupplierName,
			SourceDocType:    docType,
			SourceDocID:      doc.ID,
			SourceDocNo:      doc.No,
			AmountDueCents:   amountDueCents,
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "purchase_return.approved", docType, doc.ID, doc.No, actorID, map[string]any{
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

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionCancelPurchaseReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.PurchaseReturn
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "purchase_return.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.PurchaseReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseReturn
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.PurchaseReturn, error) {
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
	var docs []entities.PurchaseReturn
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutator func(*entities.PurchaseReturn)) (*entities.PurchaseReturn, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseReturn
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

func remainingPurchaseReturnQty(tx *gorm.DB, sourceDocID string) (map[string]int64, error) {
	type row struct {
		SourceLineID string
		Qty          int64
	}
	var rows []row
	if err := tx.Table("purchase_return_lines prl").
		Select("prl.source_line_id as source_line_id, coalesce(sum(prl.qty), 0) as qty").
		Joins("join purchase_returns pr on pr.id = prl.purchase_return_id").
		Where("pr.source_doc_id = ? AND pr.status <> ?", sourceDocID, shared.DocStatusCanceled).
		Group("prl.source_line_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := map[string]int64{}
	for _, item := range rows {
		result[item.SourceLineID] = item.Qty
	}
	return result, nil
}

func pickPurchaseReturnLines(sourceLines []entities.PurchaseInboundLine, returnedQty map[string]int64, requested []LineParam) ([]entities.PurchaseInboundLine, error) {
	lineByID := make(map[string]entities.PurchaseInboundLine, len(sourceLines))
	selected := make([]entities.PurchaseInboundLine, 0, len(sourceLines))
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

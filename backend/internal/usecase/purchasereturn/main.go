package purchasereturn

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const docType = "PurchaseReturn"
const sourceDocType = "PurchaseInbound"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	inbounds  repositories.PurchaseInbound
	docs      repositories.PurchaseReturn
	movements repositories.StockMovement
}

func NewService(
	q repositories.Querier,
	txManager repositories.TxManager,
	inbounds repositories.PurchaseInbound,
	docs repositories.PurchaseReturn,
	movements repositories.StockMovement,
) Contract {
	return &Service{
		q:         q,
		txManager: txManager,
		inbounds:  inbounds,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreatePurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return nil, errors.New("SOURCE_DOC_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	source, err := s.inbounds.GetByID(ctx, p.SourceDocID)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, errors.New("SOURCE_DOC_NOT_FOUND")
	}
	if source.Status != shared.DocStatusCompleted {
		return nil, errors.New("SOURCE_DOC_STATUS_INVALID")
	}

	var doc *entities.PurchaseReturn
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		returnedQty := make(map[string]int64, len(source.Lines))
		for _, line := range source.Lines {
			qty, err := s.docs.ReturnedQtyForSourceLine(txCtx, q, source.ID, line.ID)
			if err != nil {
				return err
			}
			returnedQty[line.ID] = qty
		}
		selected, err := pickPurchaseReturnLines(source.Lines, returnedQty, p.Lines)
		if err != nil {
			return err
		}

		var paymentTermDays int
		if err := q.QueryRow(txCtx, `
			SELECT payment_term_days
			FROM suppliers
			WHERE id = $1
		`, source.SupplierID).Scan(&paymentTermDays); err != nil {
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
			DueAt:         shared.NormalizeDueAt(occurredAt, paymentTermDays),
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
		doc.Lines = lines

		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_return.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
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
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitPurchaseReturn, "owner", "admin", "buyer", "warehouse_clerk"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "purchase_return.submitted", func(doc *entities.PurchaseReturn) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error) {
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewPurchaseReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	doc, err := s.docs.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}

	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		now := time.Now().UTC()
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		amountDueCents := doc.AmountTotalCents
		for _, ln := range doc.Lines {
			onHand, err := shared.CurrentOnHand(txCtx, q, doc.WarehouseID, ln.ProductID)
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
		if err := s.movements.CreateManyWithQuerier(txCtx, q, movements); err != nil {
			return err
		}
		if err := shared.CreateLedgerIfAbsent(txCtx, q, shared.CreateLedgerParams{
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
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_return.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
			"line_count":    len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelPurchaseReturn, "owner", "admin"); err != nil {
		return nil, err
	}
	doc, err := s.docs.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
		return nil, errors.New("INVALID_STATUS")
	}
	doc.Status = shared.DocStatusCanceled
	doc.CanceledBy = actorID
	doc.CanceledAt = time.Now().UTC()
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_return.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.PurchaseReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.PurchaseReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.List(ctx, status, limit)
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutator func(*entities.PurchaseReturn)) (*entities.PurchaseReturn, error) {
	doc, err := s.docs.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if doc.Status != fromStatus {
		return nil, errors.New("INVALID_STATUS")
	}
	doc.Status = toStatus
	if mutator != nil {
		mutator(doc)
	}
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	if s == nil || s.q == nil || s.txManager == nil || s.inbounds == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	return nil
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

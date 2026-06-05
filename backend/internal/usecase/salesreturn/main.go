package salesreturn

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

const docType = "SalesReturn"
const sourceDocType = "SalesOutbound"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	outbounds repositories.SalesOutbound
	docs      repositories.SalesReturn
	movements repositories.StockMovement
}

func NewService(
	q repositories.Querier,
	txManager repositories.TxManager,
	outbounds repositories.SalesOutbound,
	docs repositories.SalesReturn,
	movements repositories.StockMovement,
) Contract {
	return &Service{
		q:         q,
		txManager: txManager,
		outbounds: outbounds,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateSalesReturn, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return nil, errors.New("SOURCE_DOC_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	source, err := s.outbounds.GetByID(ctx, p.SourceDocID)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, errors.New("SOURCE_DOC_NOT_FOUND")
	}
	if source.Status != shared.DocStatusCompleted {
		return nil, errors.New("SOURCE_DOC_STATUS_INVALID")
	}

	var doc *entities.SalesReturn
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
		selected, err := pickSalesReturnLines(source.Lines, returnedQty, p.Lines)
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
		doc.Lines = lines

		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "sales_return.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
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
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitSalesReturn, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "sales_return.submitted", func(doc *entities.SalesReturn) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error) {
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewSalesReturn, "owner", "admin"); err != nil {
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
		if err := s.movements.CreateManyWithQuerier(txCtx, q, movements); err != nil {
			return err
		}
		if err := shared.CreateLedgerIfAbsent(txCtx, q, shared.CreateLedgerParams{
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
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "sales_return.approved", docType, doc.ID, doc.No, actorID, map[string]any{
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

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelSalesReturn, "owner", "admin"); err != nil {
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
		return shared.WriteAuditLog(txCtx, q, "sales_return.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":        doc.Status,
			"source_doc_no": doc.SourceDocNo,
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.SalesReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.SalesReturn, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.List(ctx, status, limit)
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutator func(*entities.SalesReturn)) (*entities.SalesReturn, error) {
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
	if s == nil || s.q == nil || s.txManager == nil || s.outbounds == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	return nil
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

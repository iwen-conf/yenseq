package salesoutbound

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

const docType = "SalesOutbound"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	docs      repositories.SalesOutbound
	movements repositories.StockMovement
}

func NewService(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.SalesOutbound,
	movements repositories.StockMovement,
) Contract {
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesOutbound, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateSalesOutbound, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.CustomerName) == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	role := shared.ActorRoleFromContext(ctx)
	var settings *shared.AdminConsoleSettings
	if role != "" {
		loaded, err := shared.LoadAdminConsoleSettings(ctx, s.q)
		if err != nil {
			return nil, err
		}
		settings = loaded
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
	err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		scopedStore, err := shared.ResolveScopedStore(txCtx, q)
		if err != nil {
			return err
		}
		warehouse, err := shared.EnsureWarehouseForStore(txCtx, q, scopedStore)
		if err != nil {
			return err
		}
		customer, err := shared.GetOrCreateCustomer(txCtx, q, p.CustomerName)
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
			StoreID:       nil,
			OrgNodeID:     nil,
			WarehouseID:   warehouse.ID,
			WarehouseName: warehouse.Name,
			DueAt:         shared.NormalizeDueAt(occurredAt, customer.PaymentTermDays),
			OccurredAt:    occurredAt,
			Remark:        strings.TrimSpace(p.Remark),
			CreatedBy:     p.CreatedBy,
			CreatedAt:     now,
		}
		if scopedStore != nil {
			doc.StoreID = &scopedStore.ID
			doc.OrgNodeID = &scopedStore.OrgNodeID
		}
		lines := make([]entities.SalesOutboundLine, 0, len(p.Lines))
		var amountExclTaxCents int64
		var amountTaxCents int64
		for _, ln := range p.Lines {
			product, err := shared.GetOrCreateProduct(txCtx, q, ln.ProductName)
			if err != nil {
				return err
			}
			unitPriceCents, err := shared.ResolveDocumentUnitPrice(settings, role, shared.PermissionEditSalesPrice, ln.UnitPriceCents, product.DefaultSalePriceCents)
			if err != nil {
				return err
			}
			tax := shared.CalculateTaxSummary(ln.Qty, unitPriceCents, product.TaxMode, product.DefaultTaxRateBps)
			amountExclTaxCents += tax.LineSubtotalCents
			amountTaxCents += tax.LineTaxCents
			lines = append(lines, entities.SalesOutboundLine{
				ID:                   uuid.NewString(),
				SalesOutboundID:      doc.ID,
				ProductID:            product.ID,
				ProductName:          product.Name,
				Qty:                  ln.Qty,
				UnitPriceCents:       unitPriceCents,
				UnitCostCents:        0,
				TaxMode:              tax.TaxMode,
				TaxRateBps:           tax.TaxRateBps,
				LineSubtotalCents:    tax.LineSubtotalCents,
				LineTaxCents:         tax.LineTaxCents,
				LineTotalCents:       tax.LineTotalCents,
				LineCostCents:        0,
				LineGrossProfitCents: 0,
				CreatedAt:            now,
			})
		}
		doc.AmountExclTaxCents = amountExclTaxCents
		doc.AmountTaxCents = amountTaxCents
		doc.AmountTotalCents = amountExclTaxCents + amountTaxCents
		doc.Lines = lines

		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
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
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitSalesOutbound, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "sales_outbound.submitted", func(doc *entities.SalesOutbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error) {
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewSalesOutbound, "owner", "admin"); err != nil {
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
		for index, ln := range doc.Lines {
			if amountDueCents == 0 {
				amountDueCents += ln.LineTotalCents
				if ln.LineTotalCents == 0 {
					amountDueCents += ln.Qty * ln.UnitPriceCents
				}
			}
			onHand, _, avgCostCents, err := shared.CurrentInventoryMetrics(txCtx, q, doc.WarehouseID, ln.ProductID)
			if err != nil {
				return err
			}
			if onHand < ln.Qty {
				return errors.New("INSUFFICIENT_STOCK")
			}
			lineCostCents := ln.Qty * avgCostCents
			lineGrossProfitCents := ln.LineSubtotalCents - lineCostCents
			if err := s.docs.UpdateLineCosts(txCtx, q, ln.ID, avgCostCents, lineCostCents, lineGrossProfitCents); err != nil {
				return err
			}
			doc.Lines[index].UnitCostCents = avgCostCents
			doc.Lines[index].LineCostCents = lineCostCents
			doc.Lines[index].LineGrossProfitCents = lineGrossProfitCents
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementOutboundSale,
				StoreID:       doc.StoreID,
				OrgNodeID:     doc.OrgNodeID,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      -ln.Qty,
				UnitCostCents: avgCostCents,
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
			CounterpartyType: shared.SettlementCounterpartyCustomer,
			CounterpartyID:   doc.CustomerID,
			CounterpartyName: doc.CustomerName,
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
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelSalesOutbound, "owner", "admin"); err != nil {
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
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.SalesOutbound, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.SalesOutbound, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.List(ctx, status, limit)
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
	if mutate != nil {
		mutate(doc)
	}
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	if s == nil || s.q == nil || s.txManager == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	return nil
}

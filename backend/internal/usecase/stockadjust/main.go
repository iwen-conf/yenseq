package stockadjust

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

const docType = "StockAdjust"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	docs      repositories.StockAdjust
	movements repositories.StockMovement
}

func NewService(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.StockAdjust,
	movements repositories.StockMovement,
) Contract {
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockAdjust, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	reason := strings.TrimSpace(p.Reason)
	if reason == "" {
		return nil, errors.New("REASON_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	var doc *entities.StockAdjust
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
		now := time.Now().UTC()
		doc = &entities.StockAdjust{
			ID:                  uuid.NewString(),
			No:                  shared.GenerateDocNo("SA", occurredAt),
			Status:              shared.DocStatusDraft,
			WarehouseID:         warehouse.ID,
			WarehouseName:       warehouse.Name,
			Reason:              reason,
			OccurredAt:          occurredAt,
			Remark:              strings.TrimSpace(p.Remark),
			EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
			CreatedBy:           p.CreatedBy,
			CreatedAt:           now,
		}
		lines := make([]entities.StockAdjustLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			if strings.TrimSpace(ln.ProductID) == "" && strings.TrimSpace(ln.ProductCode) == "" && strings.TrimSpace(ln.ProductName) == "" {
				return errors.New("PRODUCT_REQUIRED")
			}
			if ln.QtyDelta == 0 {
				return errors.New("INVALID_QTY")
			}
			product, err := shared.ResolveProductForDocument(txCtx, q, shared.ProductLookup{
				ProductID:         ln.ProductID,
				ProductCode:       ln.ProductCode,
				ProductName:       ln.ProductName,
				AllowCreateByName: true,
			})
			if err != nil {
				return err
			}
			lines = append(lines, entities.StockAdjustLine{
				ID:            uuid.NewString(),
				StockAdjustID: doc.ID,
				ProductID:     product.ID,
				ProductName:   product.Name,
				QtyDelta:      ln.QtyDelta,
				CreatedAt:     now,
			})
		}
		doc.Lines = lines
		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "stock_adjust.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":     doc.Status,
			"reason":     doc.Reason,
			"line_count": len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.StockAdjust, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "stock_adjust.submitted", func(doc *entities.StockAdjust) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	doc, err := s.docs.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		now := time.Now().UTC()
		storeScope, err := shared.ResolveStoreByWarehouse(txCtx, q, doc.WarehouseID)
		if err != nil {
			return err
		}
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		for _, ln := range doc.Lines {
			if ln.QtyDelta < 0 {
				onHand, err := shared.CurrentOnHand(txCtx, q, doc.WarehouseID, ln.ProductID)
				if err != nil {
					return err
				}
				if onHand < -ln.QtyDelta {
					return errors.New("INSUFFICIENT_STOCK")
				}
			}
			movementType := shared.MovementAdjustUp
			if ln.QtyDelta < 0 {
				movementType = shared.MovementAdjustDown
			}
			movements = append(movements, entities.StockMovement{
				ID:           uuid.NewString(),
				MovementType: movementType,
				StoreID:      nil,
				OrgNodeID:    nil,
				WarehouseID:  doc.WarehouseID,
				ProductID:    ln.ProductID,
				QtyDelta:     ln.QtyDelta,
				DocType:      docType,
				DocID:        doc.ID,
				DocNo:        doc.No,
				OccurredAt:   doc.OccurredAt,
				CreatedBy:    actorID,
				CreatedAt:    now,
			})
			if storeScope != nil {
				movements[len(movements)-1].StoreID = &storeScope.ID
				movements[len(movements)-1].OrgNodeID = &storeScope.OrgNodeID
			}
		}
		if err := s.movements.CreateManyWithQuerier(txCtx, q, movements); err != nil {
			return err
		}
		doc.Status = shared.DocStatusCompleted
		doc.ApprovedBy = actorID
		doc.ApprovedAt = now
		doc.CompletedAt = now
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "stock_adjust.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	doc, err := s.docs.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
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
		return shared.WriteAuditLog(txCtx, q, "stock_adjust.canceled", docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.StockAdjust, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, nil
	}
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	return doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.StockAdjust, error) {
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	return s.docs.List(ctx, shared.ActorScopeFromContext(ctx), status, limit)
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutate func(doc *entities.StockAdjust)) (*entities.StockAdjust, error) {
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
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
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

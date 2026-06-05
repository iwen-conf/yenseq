package stockadjust

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const docType = "StockAdjust"

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) Contract { return &Service{db: db} }

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockAdjust, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionCreateStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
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
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := sqlitepersist.NewGormTxQuerier(tx)
		scopedStore, err := shared.ResolveScopedStore(ctx, q)
		if err != nil {
			return err
		}
		warehouse, err := shared.EnsureWarehouseForStore(ctx, q, scopedStore)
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
		if err := tx.Create(doc).Error; err != nil {
			return err
		}
		lines := make([]entities.StockAdjustLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			if strings.TrimSpace(ln.ProductID) == "" && strings.TrimSpace(ln.ProductCode) == "" && strings.TrimSpace(ln.ProductName) == "" {
				return errors.New("PRODUCT_REQUIRED")
			}
			if ln.QtyDelta == 0 {
				return errors.New("INVALID_QTY")
			}
			product, err := shared.ResolveProductForDocument(ctx, q, shared.ProductLookup{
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
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines
		return shared.WriteAuditLog(ctx, q, "stock_adjust.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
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
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionSubmitStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "stock_adjust.submitted", func(doc *entities.StockAdjust) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionReviewStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	var doc entities.StockAdjust
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := sqlitepersist.NewGormTxQuerier(tx)
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if err := ensureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
			return err
		}
		if doc.Status != shared.DocStatusPendingReview {
			return errors.New("INVALID_STATUS")
		}
		now := time.Now().UTC()
		storeScope, err := shared.ResolveStoreByWarehouse(ctx, q, doc.WarehouseID)
		if err != nil {
			return err
		}
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		for _, ln := range doc.Lines {
			if ln.QtyDelta < 0 {
				onHand, err := shared.CurrentOnHand(ctx, q, doc.WarehouseID, ln.ProductID)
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
		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}
		doc.Status = shared.DocStatusCompleted
		doc.ApprovedBy = actorID
		doc.ApprovedAt = now
		doc.CompletedAt = now
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, q, "stock_adjust.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionCancelStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	var doc entities.StockAdjust
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if err := ensureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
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
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "stock_adjust.canceled", docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.StockAdjust, error) {
	var doc entities.StockAdjust
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := ensureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.StockAdjust, error) {
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	q = scopeWarehouseQuery(q, shared.ActorScopeFromContext(ctx), "warehouse_id")
	var docs []entities.StockAdjust
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutate func(doc *entities.StockAdjust)) (*entities.StockAdjust, error) {
	var doc entities.StockAdjust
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
		if err := ensureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
			return err
		}
		doc.Status = toStatus
		if mutate != nil {
			mutate(&doc)
		}
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func ensureWarehouseAllowed(actor *authdomain.ActorScope, warehouseID string) error {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil
	}
	warehouseID = strings.TrimSpace(warehouseID)
	for _, item := range actor.WarehouseIDs {
		if strings.TrimSpace(item) == warehouseID {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}

func scopeWarehouseQuery(q *gorm.DB, actor *authdomain.ActorScope, column string) *gorm.DB {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return q
	}
	if len(actor.WarehouseIDs) == 0 {
		return q.Where("1=0")
	}
	return q.Where(column+" IN ?", actor.WarehouseIDs)
}

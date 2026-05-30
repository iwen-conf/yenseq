package stockcount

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

const docType = "StockCount"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract { return &Service{db: db} }

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockCount, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.db, shared.PermissionCreateStockCount, "owner", "admin", "warehouse_clerk"); err != nil {
		return nil, err
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	var doc *entities.StockCount
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		warehouse, err := shared.EnsureDefaultWarehouse(tx)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		doc = &entities.StockCount{
			ID:            uuid.NewString(),
			No:            shared.GenerateDocNo("SC", occurredAt),
			Status:        shared.DocStatusDraft,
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
		lines := make([]entities.StockCountLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			if strings.TrimSpace(ln.ProductName) == "" {
				return errors.New("PRODUCT_REQUIRED")
			}
			if ln.CountQty < 0 {
				return errors.New("INVALID_QTY")
			}
			product, err := shared.GetOrCreateProduct(tx, ln.ProductName)
			if err != nil {
				return err
			}
			lines = append(lines, entities.StockCountLine{
				ID:           uuid.NewString(),
				StockCountID: doc.ID,
				ProductID:    product.ID,
				ProductName:  product.Name,
				CountQty:     ln.CountQty,
				CreatedAt:    now,
			})
		}
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines
		return shared.WriteAuditLog(tx, "stock_count.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":     doc.Status,
			"line_count": len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.StockCount, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.db, shared.PermissionSubmitStockCount, "owner", "admin", "warehouse_clerk"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "stock_count.submitted", func(doc *entities.StockCount) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error) {
	if err := shared.EnsureAdminConsolePermission(ctx, s.db, actorRole, shared.PermissionReviewStockCount, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.StockCount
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
		storeScope, err := shared.ResolveStoreByWarehouse(tx, doc.WarehouseID)
		if err != nil {
			return err
		}
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		for index := range doc.Lines {
			onHand, err := shared.CurrentOnHand(tx, doc.WarehouseID, doc.Lines[index].ProductID)
			if err != nil {
				return err
			}
			doc.Lines[index].SnapshotQty = onHand
			doc.Lines[index].DifferenceQty = doc.Lines[index].CountQty - onHand
			if err := tx.Save(&doc.Lines[index]).Error; err != nil {
				return err
			}
			if doc.Lines[index].DifferenceQty != 0 {
				movements = append(movements, entities.StockMovement{
					ID:           uuid.NewString(),
					MovementType: shared.MovementCountCorrection,
					StoreID:      nil,
					OrgNodeID:    nil,
					WarehouseID:  doc.WarehouseID,
					ProductID:    doc.Lines[index].ProductID,
					QtyDelta:     doc.Lines[index].DifferenceQty,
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
		return shared.WriteAuditLog(tx, "stock_count.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.db, actorRole, shared.PermissionCancelStockCount, "owner", "admin"); err != nil {
		return nil, err
	}
	var doc entities.StockCount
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
		return shared.WriteAuditLog(tx, "stock_count.canceled", docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.StockCount, error) {
	var doc entities.StockCount
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.StockCount, error) {
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var docs []entities.StockCount
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutate func(doc *entities.StockCount)) (*entities.StockCount, error) {
	var doc entities.StockCount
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

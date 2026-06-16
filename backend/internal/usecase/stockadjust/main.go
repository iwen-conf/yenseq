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

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.StockAdjust,
	movements repositories.StockMovement,
) Contract {
	// 1. 返回“stockadjust.New”的业务处理结果
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.CreateDraft”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“stockadjust.CreateDraft”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“len”校验“stockadjust.CreateDraft”的业务前置条件或分支条件
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	// 4. 调用“strings.TrimSpace”获取或更新“stockadjust.CreateDraft”的业务数据
	reason := strings.TrimSpace(p.Reason)
	// 5. 调用“errors.New”校验“stockadjust.CreateDraft”的业务前置条件或分支条件
	if reason == "" {
		return nil, errors.New("REASON_REQUIRED")
	}
	// 6. 调用“UTC”获取或更新“stockadjust.CreateDraft”的业务数据
	occurredAt := time.Now().UTC()
	// 7. 调用“p.OccurredAt.IsZero”校验“stockadjust.CreateDraft”的业务前置条件或分支条件
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	// 8. 在“stockadjust.CreateDraft”中声明业务处理所需数据
	var doc *entities.StockAdjust
	// 9. 调用“s.txManager.Exec”获取或更新“stockadjust.CreateDraft”的业务数据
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
	// 10. 在“stockadjust.CreateDraft”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 返回“stockadjust.CreateDraft”的业务处理结果
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.Submit”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“stockadjust.Submit”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitStockAdjust, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.transition”生成并返回“stockadjust.Submit”的业务处理结果
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "stock_adjust.submitted", func(doc *entities.StockAdjust) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.Approve”的业务前置条件或分支条件
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“stockadjust.Approve”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“stockadjust.Approve”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“stockadjust.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“stockadjust.Approve”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“stockadjust.Approve”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“stockadjust.Approve”的业务前置条件或分支条件
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 调用“s.txManager.Exec”获取或更新“stockadjust.Approve”的业务数据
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
	// 9. 在“stockadjust.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“stockadjust.Approve”的业务处理结果
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.Cancel”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“stockadjust.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelStockAdjust, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“stockadjust.Cancel”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“stockadjust.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“stockadjust.Cancel”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“stockadjust.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“stockadjust.Cancel”的业务前置条件或分支条件
	if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 在“stockadjust.Cancel”中计算并保存业务中间结果
	doc.Status = shared.DocStatusCanceled
	// 9. 在“stockadjust.Cancel”中计算并保存业务中间结果
	doc.CanceledBy = actorID
	// 10. 调用“UTC”获取或更新“stockadjust.Cancel”的业务数据
	doc.CanceledAt = time.Now().UTC()
	// 11. 调用“s.txManager.Exec”获取或更新“stockadjust.Cancel”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "stock_adjust.canceled", docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	// 12. 在“stockadjust.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 13. 返回“stockadjust.Cancel”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.Get”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“stockadjust.Get”的业务数据
	doc, err := s.docs.GetByID(ctx, id)
	// 3. 在“stockadjust.Get”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“stockadjust.Get”中校验业务分支条件
	if doc == nil {
		return nil, nil
	}
	// 5. 调用“shared.EnsureWarehouseAllowed”校验“stockadjust.Get”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	// 6. 返回“stockadjust.Get”的业务处理结果
	return doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.StockAdjust, error) {
	// 1. 调用“s.ensureReady”校验“stockadjust.List”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.List”生成并返回“stockadjust.List”的业务处理结果
	return s.docs.List(ctx, shared.ActorScopeFromContext(ctx), status, limit)
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutate func(doc *entities.StockAdjust)) (*entities.StockAdjust, error) {
	// 1. 调用“s.docs.GetByID”获取或更新“stockadjust.transition”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 2. 在“stockadjust.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“stockadjust.transition”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“stockadjust.transition”的业务前置条件或分支条件
	if doc.Status != fromStatus {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“shared.EnsureWarehouseAllowed”校验“stockadjust.transition”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 6. 在“stockadjust.transition”中计算并保存业务中间结果
	doc.Status = toStatus
	// 7. 调用“mutate”校验“stockadjust.transition”的业务前置条件或分支条件
	if mutate != nil {
		mutate(doc)
	}
	// 8. 调用“s.txManager.Exec”获取或更新“stockadjust.transition”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	// 9. 在“stockadjust.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“stockadjust.transition”的业务处理结果
	return doc, nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	// 1. 调用“errors.New”校验“stockadjust.ensureReady”的业务前置条件或分支条件
	if s == nil || s.q == nil || s.txManager == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	// 2. 调用“errors.New”校验“stockadjust.ensureReady”的业务前置条件或分支条件
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	// 3. 返回“stockadjust.ensureReady”的业务处理结果
	return nil
}

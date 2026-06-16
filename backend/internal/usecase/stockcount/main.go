package stockcount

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

const docType = "StockCount"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	docs      repositories.StockCount
	movements repositories.StockMovement
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.StockCount,
	movements repositories.StockMovement,
) Contract {
	// 1. 返回“stockcount.New”的业务处理结果
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.CreateDraft”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“stockcount.CreateDraft”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateStockCount, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“len”校验“stockcount.CreateDraft”的业务前置条件或分支条件
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	// 4. 调用“UTC”获取或更新“stockcount.CreateDraft”的业务数据
	occurredAt := time.Now().UTC()
	// 5. 调用“p.OccurredAt.IsZero”校验“stockcount.CreateDraft”的业务前置条件或分支条件
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	// 6. 在“stockcount.CreateDraft”中声明业务处理所需数据
	var doc *entities.StockCount
	// 7. 调用“s.txManager.Exec”获取或更新“stockcount.CreateDraft”的业务数据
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
		doc = &entities.StockCount{
			ID:                  uuid.NewString(),
			No:                  shared.GenerateDocNo("SC", occurredAt),
			Status:              shared.DocStatusDraft,
			WarehouseID:         warehouse.ID,
			WarehouseName:       warehouse.Name,
			OccurredAt:          occurredAt,
			Remark:              strings.TrimSpace(p.Remark),
			EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
			CreatedBy:           p.CreatedBy,
			CreatedAt:           now,
		}
		lines := make([]entities.StockCountLine, 0, len(p.Lines))
		for _, ln := range p.Lines {
			if strings.TrimSpace(ln.ProductID) == "" && strings.TrimSpace(ln.ProductCode) == "" && strings.TrimSpace(ln.ProductName) == "" {
				return errors.New("PRODUCT_REQUIRED")
			}
			if ln.CountQty < 0 {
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
			lines = append(lines, entities.StockCountLine{
				ID:           uuid.NewString(),
				StockCountID: doc.ID,
				ProductID:    product.ID,
				ProductName:  product.Name,
				CountQty:     ln.CountQty,
				CreatedAt:    now,
			})
		}
		doc.Lines = lines
		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "stock_count.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":     doc.Status,
			"line_count": len(lines),
		})
	})
	// 8. 在“stockcount.CreateDraft”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 返回“stockcount.CreateDraft”的业务处理结果
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.Submit”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“stockcount.Submit”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitStockCount, "owner", "admin", "warehouse_clerk", "store_manager", "store_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.transition”生成并返回“stockcount.Submit”的业务处理结果
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "stock_count.submitted", func(doc *entities.StockCount) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.Approve”的业务前置条件或分支条件
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“stockcount.Approve”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewStockCount, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“stockcount.Approve”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“stockcount.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“stockcount.Approve”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“stockcount.Approve”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“stockcount.Approve”的业务前置条件或分支条件
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 调用“s.txManager.Exec”获取或更新“stockcount.Approve”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		now := time.Now().UTC()
		storeScope, err := shared.ResolveStoreByWarehouse(txCtx, q, doc.WarehouseID)
		if err != nil {
			return err
		}
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		for index := range doc.Lines {
			onHand, err := shared.CurrentOnHand(txCtx, q, doc.WarehouseID, doc.Lines[index].ProductID)
			if err != nil {
				return err
			}
			doc.Lines[index].SnapshotQty = onHand
			doc.Lines[index].DifferenceQty = doc.Lines[index].CountQty - onHand
			if err := s.docs.UpdateLine(txCtx, q, &doc.Lines[index]); err != nil {
				return err
			}
			if doc.Lines[index].DifferenceQty == 0 {
				continue
			}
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
		return shared.WriteAuditLog(txCtx, q, "stock_count.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	// 9. 在“stockcount.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“stockcount.Approve”的业务处理结果
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.Cancel”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“stockcount.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelStockCount, "owner", "admin", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“stockcount.Cancel”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“stockcount.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“stockcount.Cancel”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“stockcount.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“stockcount.Cancel”的业务前置条件或分支条件
	if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 在“stockcount.Cancel”中计算并保存业务中间结果
	doc.Status = shared.DocStatusCanceled
	// 9. 在“stockcount.Cancel”中计算并保存业务中间结果
	doc.CanceledBy = actorID
	// 10. 调用“UTC”获取或更新“stockcount.Cancel”的业务数据
	doc.CanceledAt = time.Now().UTC()
	// 11. 调用“s.txManager.Exec”获取或更新“stockcount.Cancel”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "stock_count.canceled", docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	// 12. 在“stockcount.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 13. 返回“stockcount.Cancel”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.Get”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“stockcount.Get”的业务数据
	doc, err := s.docs.GetByID(ctx, id)
	// 3. 在“stockcount.Get”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“stockcount.Get”中校验业务分支条件
	if doc == nil {
		return nil, nil
	}
	// 5. 调用“shared.EnsureWarehouseAllowed”校验“stockcount.Get”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	// 6. 返回“stockcount.Get”的业务处理结果
	return doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.StockCount, error) {
	// 1. 调用“s.ensureReady”校验“stockcount.List”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.List”生成并返回“stockcount.List”的业务处理结果
	return s.docs.List(ctx, shared.ActorScopeFromContext(ctx), status, limit)
}

func (s *Service) transition(ctx context.Context, documentID, actorID, fromStatus, toStatus, action string, mutate func(doc *entities.StockCount)) (*entities.StockCount, error) {
	// 1. 调用“s.docs.GetByID”获取或更新“stockcount.transition”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 2. 在“stockcount.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“stockcount.transition”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“stockcount.transition”的业务前置条件或分支条件
	if doc.Status != fromStatus {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“shared.EnsureWarehouseAllowed”校验“stockcount.transition”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 6. 在“stockcount.transition”中计算并保存业务中间结果
	doc.Status = toStatus
	// 7. 调用“mutate”校验“stockcount.transition”的业务前置条件或分支条件
	if mutate != nil {
		mutate(doc)
	}
	// 8. 调用“s.txManager.Exec”获取或更新“stockcount.transition”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	// 9. 在“stockcount.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“stockcount.transition”的业务处理结果
	return doc, nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	// 1. 调用“errors.New”校验“stockcount.ensureReady”的业务前置条件或分支条件
	if s == nil || s.q == nil || s.txManager == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	// 2. 调用“errors.New”校验“stockcount.ensureReady”的业务前置条件或分支条件
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	// 3. 返回“stockcount.ensureReady”的业务处理结果
	return nil
}

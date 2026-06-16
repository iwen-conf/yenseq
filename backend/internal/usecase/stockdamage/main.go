package stockdamage

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const (
	statusDraft     = "draft"
	statusSubmitted = "submitted"
	statusApproved  = "approved"
	docType         = "StockDamage"
)

type Service struct {
	audit     repositories.Querier
	docs      repositories.StockDamage
	stores    repositories.Store
	products  repositories.Product
	movements repositories.StockMovement
	workflow  workflowdomain.Engine
}

func New(
	audit repositories.Querier,
	docs repositories.StockDamage,
	stores repositories.Store,
	products repositories.Product,
	movements repositories.StockMovement,
) Contract {
	// 1. 返回“stockdamage.New”的业务处理结果
	return &Service{
		audit:     audit,
		docs:      docs,
		stores:    stores,
		products:  products,
		movements: movements,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	// 1. 在“stockdamage.WithWorkflowEngine”中计算并保存业务中间结果
	s.workflow = engine
	// 2. 返回“stockdamage.WithWorkflowEngine”的业务处理结果
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.StockDamage, error) {
	// 1. 调用“errors.New”校验“stockdamage.Create”的业务前置条件或分支条件
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 调用“shared.EnsureActorRole”校验“stockdamage.Create”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 3. 调用“pickScopedStore”获取或更新“stockdamage.Create”的业务数据
	storeID, err := pickScopedStore(actor, p.StoreID)
	// 4. 在“stockdamage.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.stores.GetByID”获取或更新“stockdamage.Create”的业务数据
	store, err := s.stores.GetByID(ctx, storeID)
	// 6. 在“stockdamage.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“stockdamage.Create”的业务前置条件或分支条件
	if store == nil {
		return nil, errors.New("STORE_NOT_FOUND")
	}
	// 8. 调用“strings.TrimSpace”校验“stockdamage.Create”的业务前置条件或分支条件
	if strings.TrimSpace(p.Reason) == "" {
		return nil, errors.New("REASON_REQUIRED")
	}
	// 9. 调用“UTC”获取或更新“stockdamage.Create”的业务数据
	now := time.Now().UTC()
	// 10. 调用“uuid.NewString”获取或更新“stockdamage.Create”的业务数据
	docID := uuid.NewString()
	// 11. 调用“s.buildItems”获取或更新“stockdamage.Create”的业务数据
	items, total, err := s.buildItems(ctx, docID, p.Items)
	// 12. 在“stockdamage.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 13. 调用“shared.GenerateDocNo”获取或更新“stockdamage.Create”的业务数据
	doc := &entities.StockDamage{
		ID:                  docID,
		No:                  shared.GenerateDocNo("DM", now),
		StoreID:             store.ID,
		OrgNodeID:           store.OrgNodeID,
		Status:              statusSubmitted,
		TotalAmountCents:    total,
		Reason:              strings.TrimSpace(p.Reason),
		Remark:              strings.TrimSpace(p.Remark),
		EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
		CreatedBy:           strings.TrimSpace(p.CreatedBy),
		CreatedAt:           now,
		UpdatedAt:           now,
		Items:               items,
	}
	// 14. 调用“s.docs.Create”校验“stockdamage.Create”的业务前置条件或分支条件
	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}
	// 15. 调用“s.workflow.Start”校验“stockdamage.Create”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "stock_damage", workflowdomain.BizRef{
		Type:      "stock_damage",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	// 16. 调用“s.writeAudit”获取或更新“stockdamage.Create”的业务数据
	s.writeAudit(ctx, "stock_damage.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{"status": doc.Status})
	// 17. 返回“stockdamage.Create”的业务处理结果
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.StockDamage, error) {
	// 1. 调用“shared.EnsureActorRole”校验“stockdamage.Resubmit”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“stockdamage.Resubmit”的业务数据
	doc, err := s.docs.GetByID(ctx, actor, documentID)
	// 3. 在“stockdamage.Resubmit”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“stockdamage.Resubmit”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“stockdamage.Resubmit”的业务前置条件或分支条件
	if doc.Status != statusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 在“stockdamage.Resubmit”中计算并保存业务中间结果
	doc.Status = statusSubmitted
	// 7. 调用“UTC”获取或更新“stockdamage.Resubmit”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 8. 调用“s.docs.Update”校验“stockdamage.Resubmit”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return nil, err
	}
	// 9. 调用“s.workflow.Start”校验“stockdamage.Resubmit”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "stock_damage", workflowdomain.BizRef{
		Type:      "stock_damage",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{"total_amount_cents": doc.TotalAmountCents}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 10. 调用“s.writeAudit”获取或更新“stockdamage.Resubmit”的业务数据
	s.writeAudit(ctx, "stock_damage.resubmitted", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	// 11. 返回“stockdamage.Resubmit”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StockDamage, error) {
	// 1. 调用“s.docs.GetByID”生成并返回“stockdamage.Get”的业务处理结果
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockDamage, error) {
	// 1. 调用“s.docs.List”生成并返回“stockdamage.List”的业务处理结果
	return s.docs.List(ctx, actor, status, limit)
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“stockdamage.HandleWorkflowApproved”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“stockdamage.HandleWorkflowApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“stockdamage.HandleWorkflowApproved”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“stockdamage.HandleWorkflowApproved”中校验业务分支条件
	if doc.Status != statusSubmitted {
		return nil
	}
	// 5. 调用“s.stores.GetByID”获取或更新“stockdamage.HandleWorkflowApproved”的业务数据
	store, err := s.stores.GetByID(ctx, doc.StoreID)
	// 6. 在“stockdamage.HandleWorkflowApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 7. 调用“errors.New”校验“stockdamage.HandleWorkflowApproved”的业务前置条件或分支条件
	if store == nil {
		return errors.New("STORE_NOT_FOUND")
	}
	// 8. 调用“UTC”获取或更新“stockdamage.HandleWorkflowApproved”的业务数据
	now := time.Now().UTC()
	// 9. 调用“make”获取或更新“stockdamage.HandleWorkflowApproved”的业务数据
	movements := make([]entities.StockMovement, 0, len(doc.Items))
	// 10. 调用“s.products.GetByID”遍历并处理“stockdamage.HandleWorkflowApproved”的业务数据
	for _, item := range doc.Items {
		product, err := s.products.GetByID(ctx, item.ProductID)
		if err != nil {
			return err
		}
		if product == nil {
			return errors.New("PRODUCT_NOT_FOUND")
		}
		cost := product.DefaultPurchasePriceCents
		if item.UnitPriceCents != nil && *item.UnitPriceCents >= 0 {
			cost = *item.UnitPriceCents
		}
		movements = append(movements, entities.StockMovement{
			ID:            uuid.NewString(),
			MovementType:  "STOCK_DAMAGE",
			StoreID:       &store.ID,
			OrgNodeID:     &store.OrgNodeID,
			WarehouseID:   store.WarehouseID,
			ProductID:     product.ID,
			QtyDelta:      -int64(math.Round(item.Quantity)),
			UnitCostCents: cost,
			DocType:       docType,
			DocID:         doc.ID,
			DocNo:         doc.No,
			OccurredAt:    now,
			CreatedBy:     strings.TrimSpace(actorID),
			CreatedAt:     now,
		})
	}
	// 11. 调用“s.movements.CreateMany”校验“stockdamage.HandleWorkflowApproved”的业务前置条件或分支条件
	if err := s.movements.CreateMany(ctx, movements); err != nil {
		return err
	}
	// 12. 在“stockdamage.HandleWorkflowApproved”中计算并保存业务中间结果
	doc.Status = statusApproved
	// 13. 在“stockdamage.HandleWorkflowApproved”中计算并保存业务中间结果
	doc.UpdatedAt = now
	// 14. 调用“s.docs.Update”校验“stockdamage.HandleWorkflowApproved”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	// 15. 调用“s.writeAudit”获取或更新“stockdamage.HandleWorkflowApproved”的业务数据
	s.writeAudit(ctx, "stock_damage.approved", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	// 16. 返回“stockdamage.HandleWorkflowApproved”的业务处理结果
	return nil
}

func (s *Service) HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“stockdamage.HandleWorkflowRejected”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“stockdamage.HandleWorkflowRejected”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“stockdamage.HandleWorkflowRejected”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“stockdamage.HandleWorkflowRejected”中计算并保存业务中间结果
	doc.Status = statusDraft
	// 5. 调用“UTC”获取或更新“stockdamage.HandleWorkflowRejected”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.docs.Update”校验“stockdamage.HandleWorkflowRejected”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“stockdamage.HandleWorkflowRejected”的业务数据
	s.writeAudit(ctx, "stock_damage.rejected", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	// 8. 返回“stockdamage.HandleWorkflowRejected”的业务处理结果
	return nil
}

func (s *Service) buildItems(ctx context.Context, damageID string, input []ItemParam) ([]entities.StockDamageItem, int64, error) {
	// 1. 调用“len”校验“stockdamage.buildItems”的业务前置条件或分支条件
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	// 2. 调用“make”获取或更新“stockdamage.buildItems”的业务数据
	items := make([]entities.StockDamageItem, 0, len(input))
	// 3. 在“stockdamage.buildItems”中声明业务处理所需数据
	var total int64
	// 4. 调用“errors.New”遍历并处理“stockdamage.buildItems”的业务数据
	for _, item := range input {
		if item.Quantity <= 0 {
			return nil, 0, errors.New("INVALID_QTY")
		}
		product, err := shared.ResolveProductByRepository(ctx, s.products, shared.ProductLookup{
			ProductID:   item.ProductID,
			ProductCode: item.ProductCode,
			ProductName: item.ProductName,
		})
		if err != nil {
			return nil, 0, err
		}
		linePrice := product.DefaultPurchasePriceCents
		if item.UnitPriceCents != nil {
			if *item.UnitPriceCents < 0 {
				return nil, 0, errors.New("INVALID_UNIT_PRICE")
			}
			linePrice = *item.UnitPriceCents
		}
		total += int64(math.Round(item.Quantity * float64(linePrice)))
		items = append(items, entities.StockDamageItem{
			ID:             uuid.NewString(),
			DamageID:       damageID,
			ProductID:      product.ID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         strings.TrimSpace(item.Remark),
		})
	}
	// 5. 返回“stockdamage.buildItems”的业务处理结果
	return items, total, nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	// 1. 在“stockdamage.writeAudit”中校验业务分支条件
	if s.audit == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“stockdamage.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.audit, action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func pickScopedStore(actor *authdomain.ActorScope, requested string) (string, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“stockdamage.pickScopedStore”的业务数据
	requested = strings.TrimSpace(requested)
	// 2. 调用“errors.New”校验“stockdamage.pickScopedStore”的业务前置条件或分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		if requested == "" {
			return "", errors.New("STORE_REQUIRED")
		}
		return requested, nil
	}
	// 3. 调用“len”校验“stockdamage.pickScopedStore”的业务前置条件或分支条件
	if requested == "" {
		if len(actor.StoreIDs) == 1 {
			return actor.StoreIDs[0], nil
		}
		return "", errors.New("STORE_REQUIRED")
	}
	// 4. 在“stockdamage.pickScopedStore”中遍历业务数据并逐项处理
	for _, storeID := range actor.StoreIDs {
		if storeID == requested {
			return requested, nil
		}
	}
	// 5. 调用“errors.New”生成并返回“stockdamage.pickScopedStore”的业务处理结果
	return "", errors.New("FORBIDDEN")
}

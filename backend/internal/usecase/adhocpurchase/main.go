package adhocpurchase

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const (
	statusDraft         = "draft"
	statusSubmitted     = "submitted"
	statusApproved      = "approved"
	kindPurchase        = "purchase"
	kindRegistration    = "registration"
	docType             = "AdHocPurchase"
	defaultSupplierName = "临采入库"
)

type Service struct {
	audit     repositories.Querier
	docs      repositories.AdHocPurchase
	stores    repositories.Store
	products  repositories.Product
	movements repositories.StockMovement
	inbound   piService.Contract
	workflow  workflowdomain.Engine
}

func New(
	audit repositories.Querier,
	docs repositories.AdHocPurchase,
	stores repositories.Store,
	products repositories.Product,
	movements repositories.StockMovement,
	inbound piService.Contract,
) Contract {
	// 1. 返回“adhocpurchase.New”的业务处理结果
	return &Service{
		audit:     audit,
		docs:      docs,
		stores:    stores,
		products:  products,
		movements: movements,
		inbound:   inbound,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	// 1. 在“adhocpurchase.WithWorkflowEngine”中计算并保存业务中间结果
	s.workflow = engine
	// 2. 返回“adhocpurchase.WithWorkflowEngine”的业务处理结果
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.AdHocPurchase, error) {
	// 1. 调用“errors.New”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 调用“shared.EnsureActorRole”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 3. 调用“pickScopedStore”获取或更新“adhocpurchase.Create”的业务数据
	storeID, err := pickScopedStore(actor, p.StoreID)
	// 4. 在“adhocpurchase.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.stores.GetByID”获取或更新“adhocpurchase.Create”的业务数据
	store, err := s.stores.GetByID(ctx, storeID)
	// 6. 在“adhocpurchase.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if store == nil {
		return nil, errors.New("STORE_NOT_FOUND")
	}
	// 8. 调用“normalizeKind”获取或更新“adhocpurchase.Create”的业务数据
	kind, err := normalizeKind(p.Kind)
	// 9. 在“adhocpurchase.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“strings.TrimSpace”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if strings.TrimSpace(p.Reason) == "" {
		return nil, errors.New("REASON_REQUIRED")
	}
	// 11. 调用“UTC”获取或更新“adhocpurchase.Create”的业务数据
	now := time.Now().UTC()
	// 12. 调用“uuid.NewString”获取或更新“adhocpurchase.Create”的业务数据
	docID := uuid.NewString()
	// 13. 调用“s.buildItems”获取或更新“adhocpurchase.Create”的业务数据
	items, total, err := s.buildItems(ctx, docID, p.Items)
	// 14. 在“adhocpurchase.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 15. 调用“shared.GenerateDocNo”获取或更新“adhocpurchase.Create”的业务数据
	doc := &entities.AdHocPurchase{
		ID:                  docID,
		No:                  shared.GenerateDocNo("AP", now),
		StoreID:             store.ID,
		OrgNodeID:           store.OrgNodeID,
		Kind:                kind,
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
	// 16. 调用“s.docs.Create”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}
	// 17. 调用“s.workflow.Start”校验“adhocpurchase.Create”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "ad_hoc_purchase", workflowdomain.BizRef{
		Type:      "ad_hoc_purchase",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	// 18. 调用“s.writeAudit”获取或更新“adhocpurchase.Create”的业务数据
	s.writeAudit(ctx, "ad_hoc_purchase.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	// 19. 返回“adhocpurchase.Create”的业务处理结果
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.AdHocPurchase, error) {
	// 1. 调用“shared.EnsureActorRole”校验“adhocpurchase.Resubmit”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“adhocpurchase.Resubmit”的业务数据
	doc, err := s.docs.GetByID(ctx, actor, documentID)
	// 3. 在“adhocpurchase.Resubmit”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“adhocpurchase.Resubmit”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“adhocpurchase.Resubmit”的业务前置条件或分支条件
	if doc.Status != statusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 在“adhocpurchase.Resubmit”中计算并保存业务中间结果
	doc.Status = statusSubmitted
	// 7. 调用“UTC”获取或更新“adhocpurchase.Resubmit”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 8. 调用“s.docs.Update”校验“adhocpurchase.Resubmit”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return nil, err
	}
	// 9. 调用“s.workflow.Start”校验“adhocpurchase.Resubmit”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "ad_hoc_purchase", workflowdomain.BizRef{
		Type:      "ad_hoc_purchase",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 10. 调用“s.writeAudit”获取或更新“adhocpurchase.Resubmit”的业务数据
	s.writeAudit(ctx, "ad_hoc_purchase.resubmitted", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	// 11. 返回“adhocpurchase.Resubmit”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error) {
	// 1. 调用“s.docs.GetByID”生成并返回“adhocpurchase.Get”的业务处理结果
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error) {
	// 1. 调用“s.docs.List”生成并返回“adhocpurchase.List”的业务处理结果
	return s.docs.List(ctx, actor, status, limit)
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“adhocpurchase.HandleWorkflowApproved”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“adhocpurchase.HandleWorkflowApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“adhocpurchase.HandleWorkflowApproved”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“adhocpurchase.HandleWorkflowApproved”中校验业务分支条件
	if doc.Status != statusSubmitted {
		return nil
	}
	// 5. 调用“s.runInboundBridge”校验“adhocpurchase.HandleWorkflowApproved”的业务前置条件或分支条件
	if doc.Kind == kindPurchase {
		if err := s.runInboundBridge(ctx, doc, actorID); err != nil {
			return err
		}
	}
	// 6. 在“adhocpurchase.HandleWorkflowApproved”中计算并保存业务中间结果
	doc.Status = statusApproved
	// 7. 调用“UTC”获取或更新“adhocpurchase.HandleWorkflowApproved”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 8. 调用“s.docs.Update”校验“adhocpurchase.HandleWorkflowApproved”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	// 9. 调用“s.writeAudit”获取或更新“adhocpurchase.HandleWorkflowApproved”的业务数据
	s.writeAudit(ctx, "ad_hoc_purchase.approved", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	// 10. 返回“adhocpurchase.HandleWorkflowApproved”的业务处理结果
	return nil
}

func (s *Service) HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“adhocpurchase.HandleWorkflowRejected”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“adhocpurchase.HandleWorkflowRejected”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“adhocpurchase.HandleWorkflowRejected”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“adhocpurchase.HandleWorkflowRejected”中计算并保存业务中间结果
	doc.Status = statusDraft
	// 5. 调用“UTC”获取或更新“adhocpurchase.HandleWorkflowRejected”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.docs.Update”校验“adhocpurchase.HandleWorkflowRejected”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“adhocpurchase.HandleWorkflowRejected”的业务数据
	s.writeAudit(ctx, "ad_hoc_purchase.rejected", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	// 8. 返回“adhocpurchase.HandleWorkflowRejected”的业务处理结果
	return nil
}

func (s *Service) buildItems(ctx context.Context, purchaseID string, input []ItemParam) ([]entities.AdHocPurchaseItem, int64, error) {
	// 1. 调用“len”校验“adhocpurchase.buildItems”的业务前置条件或分支条件
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	// 2. 调用“make”获取或更新“adhocpurchase.buildItems”的业务数据
	items := make([]entities.AdHocPurchaseItem, 0, len(input))
	// 3. 在“adhocpurchase.buildItems”中声明业务处理所需数据
	var total int64
	// 4. 调用“errors.New”遍历并处理“adhocpurchase.buildItems”的业务数据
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
		items = append(items, entities.AdHocPurchaseItem{
			ID:             uuid.NewString(),
			PurchaseID:     purchaseID,
			ProductID:      product.ID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         strings.TrimSpace(item.Remark),
		})
	}
	// 5. 返回“adhocpurchase.buildItems”的业务处理结果
	return items, total, nil
}

func (s *Service) runInboundBridge(ctx context.Context, doc *entities.AdHocPurchase, actorID string) error {
	// 1. 调用“errors.New”校验“adhocpurchase.runInboundBridge”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 2. 调用“errors.New”校验“adhocpurchase.runInboundBridge”的业务前置条件或分支条件
	if s.inbound == nil {
		return errors.New("service unavailable")
	}
	// 3. 调用“make”获取或更新“adhocpurchase.runInboundBridge”的业务数据
	lines := make([]piService.LineParam, 0, len(doc.Items))
	// 4. 调用“s.products.GetByID”遍历并处理“adhocpurchase.runInboundBridge”的业务数据
	for _, item := range doc.Items {
		product, err := s.products.GetByID(ctx, item.ProductID)
		if err != nil {
			return err
		}
		if product == nil {
			return errors.New("PRODUCT_NOT_FOUND")
		}
		price := product.DefaultPurchasePriceCents
		if item.UnitPriceCents != nil && *item.UnitPriceCents >= 0 {
			price = *item.UnitPriceCents
		}
		lines = append(lines, piService.LineParam{
			ProductName:    product.Name,
			Qty:            int64(math.Round(item.Quantity)),
			UnitPriceCents: price,
		})
	}
	// 5. 调用“shared.WithActorRole”获取或更新“adhocpurchase.runInboundBridge”的业务数据
	actorCtx := shared.WithActorRole(ctx, "buyer")
	// 6. 调用“shared.WithActorScope”获取或更新“adhocpurchase.runInboundBridge”的业务数据
	actorCtx = shared.WithActorScope(actorCtx, &authdomain.ActorScope{
		UserID:   strings.TrimSpace(actorID),
		BaseRole: "buyer",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{doc.StoreID},
	})
	// 7. 调用“s.inbound.CreateDraft”获取或更新“adhocpurchase.runInboundBridge”的业务数据
	inboundDoc, err := s.inbound.CreateDraft(actorCtx, piService.CreateDraftParams{
		CreatedBy:    strings.TrimSpace(actorID),
		SupplierName: defaultSupplierName,
		Remark:       fmt.Sprintf("来源临采/登记单 %s", doc.No),
		Lines:        lines,
	})
	// 8. 在“adhocpurchase.runInboundBridge”中校验业务分支条件
	if err != nil {
		return err
	}
	// 9. 调用“s.inbound.Submit”校验“adhocpurchase.runInboundBridge”的业务前置条件或分支条件
	if _, err := s.inbound.Submit(actorCtx, inboundDoc.ID, strings.TrimSpace(actorID)); err != nil {
		return err
	}
	// 10. 调用“s.inbound.Approve”校验“adhocpurchase.runInboundBridge”的业务前置条件或分支条件
	if _, err := s.inbound.Approve(ctx, inboundDoc.ID, strings.TrimSpace(actorID), "admin"); err != nil {
		return err
	}
	// 11. 返回“adhocpurchase.runInboundBridge”的业务处理结果
	return nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	// 1. 在“adhocpurchase.writeAudit”中校验业务分支条件
	if s.audit == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“adhocpurchase.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.audit, action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func normalizeKind(kind string) (string, error) {
	// 1. 调用“strings.ToLower”获取或更新“adhocpurchase.normalizeKind”的业务数据
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "", kindPurchase:
		return kindPurchase, nil
	case kindRegistration:
		return kindRegistration, nil
	default:
		return "", errors.New("INVALID_KIND")
	}
}

func pickScopedStore(actor *authdomain.ActorScope, requested string) (string, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“adhocpurchase.pickScopedStore”的业务数据
	requested = strings.TrimSpace(requested)
	// 2. 调用“errors.New”校验“adhocpurchase.pickScopedStore”的业务前置条件或分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		if requested == "" {
			return "", errors.New("STORE_REQUIRED")
		}
		return requested, nil
	}
	// 3. 调用“len”校验“adhocpurchase.pickScopedStore”的业务前置条件或分支条件
	if requested == "" {
		if len(actor.StoreIDs) == 1 {
			return actor.StoreIDs[0], nil
		}
		return "", errors.New("STORE_REQUIRED")
	}
	// 4. 在“adhocpurchase.pickScopedStore”中遍历业务数据并逐项处理
	for _, storeID := range actor.StoreIDs {
		if storeID == requested {
			return requested, nil
		}
	}
	// 5. 调用“errors.New”生成并返回“adhocpurchase.pickScopedStore”的业务处理结果
	return "", errors.New("FORBIDDEN")
}

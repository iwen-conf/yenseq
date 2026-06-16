package orderrequest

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
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	shipService "cloudpsi-backend/internal/usecase/shipment"
	"github.com/google/uuid"
)

const (
	statusDraft      = "draft"
	statusSubmitted  = "submitted"
	statusAllocating = "allocating"
	statusShipped    = "shipped"
	statusFulfilled  = "fulfilled"
	docType          = "OrderRequest"
)

type Service struct {
	audit     repositories.Querier
	docs      repositories.OrderRequest
	stores    repositories.Store
	products  repositories.Product
	workflow  workflowdomain.Engine
	inbound   piService.Contract
	shipments shipService.Contract
}

func New(
	audit repositories.Querier,
	docs repositories.OrderRequest,
	stores repositories.Store,
	products repositories.Product,
	inbound piService.Contract,
) Contract {
	// 1. 返回“orderrequest.New”的业务处理结果
	return &Service{
		audit:    audit,
		docs:     docs,
		stores:   stores,
		products: products,
		inbound:  inbound,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	// 1. 在“orderrequest.WithWorkflowEngine”中计算并保存业务中间结果
	s.workflow = engine
	// 2. 返回“orderrequest.WithWorkflowEngine”的业务处理结果
	return s
}

func (s *Service) WithShipmentService(shipments shipService.Contract) *Service {
	// 1. 在“orderrequest.WithShipmentService”中计算并保存业务中间结果
	s.shipments = shipments
	// 2. 返回“orderrequest.WithShipmentService”的业务处理结果
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.OrderRequest, error) {
	// 1. 调用“errors.New”校验“orderrequest.Create”的业务前置条件或分支条件
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 调用“shared.EnsureActorRole”校验“orderrequest.Create”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 3. 调用“pickScopedStore”获取或更新“orderrequest.Create”的业务数据
	storeID, err := pickScopedStore(actor, p.StoreID)
	// 4. 在“orderrequest.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.stores.GetByID”获取或更新“orderrequest.Create”的业务数据
	store, err := s.stores.GetByID(ctx, storeID)
	// 6. 在“orderrequest.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“orderrequest.Create”的业务前置条件或分支条件
	if store == nil {
		return nil, errors.New("STORE_NOT_FOUND")
	}
	// 8. 调用“UTC”获取或更新“orderrequest.Create”的业务数据
	now := time.Now().UTC()
	// 9. 调用“uuid.NewString”获取或更新“orderrequest.Create”的业务数据
	docID := uuid.NewString()
	// 10. 调用“s.buildItems”获取或更新“orderrequest.Create”的业务数据
	items, total, err := s.buildItems(ctx, docID, p.Items)
	// 11. 在“orderrequest.Create”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 12. 调用“shared.GenerateDocNo”获取或更新“orderrequest.Create”的业务数据
	doc := &entities.OrderRequest{
		ID:                  docID,
		No:                  shared.GenerateDocNo("OR", now),
		StoreID:             store.ID,
		OrgNodeID:           store.OrgNodeID,
		Status:              statusSubmitted,
		TotalAmountCents:    total,
		Remark:              strings.TrimSpace(p.Remark),
		EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
		CreatedBy:           strings.TrimSpace(p.CreatedBy),
		CreatedAt:           now,
		UpdatedAt:           now,
		Items:               items,
	}
	// 13. 调用“s.docs.Create”校验“orderrequest.Create”的业务前置条件或分支条件
	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}
	// 14. 调用“s.workflow.Start”校验“orderrequest.Create”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	// 15. 调用“s.writeAudit”获取或更新“orderrequest.Create”的业务数据
	s.writeAudit(ctx, "order_request.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{
		"status":      doc.Status,
		"store_id":    doc.StoreID,
		"line_count":  len(doc.Items),
		"total_cents": doc.TotalAmountCents,
	})
	// 16. 返回“orderrequest.Create”的业务处理结果
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.OrderRequest, error) {
	// 1. 调用“shared.EnsureActorRole”校验“orderrequest.Resubmit”的业务前置条件或分支条件
	if err := shared.EnsureActorRole(actor, "owner", "admin", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“orderrequest.Resubmit”的业务数据
	doc, err := s.docs.GetByID(ctx, actor, documentID)
	// 3. 在“orderrequest.Resubmit”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“orderrequest.Resubmit”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“orderrequest.Resubmit”的业务前置条件或分支条件
	if doc.Status != statusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 在“orderrequest.Resubmit”中计算并保存业务中间结果
	doc.Status = statusSubmitted
	// 7. 调用“UTC”获取或更新“orderrequest.Resubmit”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 8. 调用“s.docs.Update”校验“orderrequest.Resubmit”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return nil, err
	}
	// 9. 调用“s.workflow.Start”校验“orderrequest.Resubmit”的业务前置条件或分支条件
	if _, err := s.workflow.Start(ctx, "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 10. 调用“s.writeAudit”获取或更新“orderrequest.Resubmit”的业务数据
	s.writeAudit(ctx, "order_request.resubmitted", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	// 11. 返回“orderrequest.Resubmit”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error) {
	// 1. 调用“s.docs.GetByID”生成并返回“orderrequest.Get”的业务处理结果
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error) {
	// 1. 调用“s.docs.List”生成并返回“orderrequest.List”的业务处理结果
	return s.docs.List(ctx, actor, status, limit)
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“orderrequest.HandleWorkflowApproved”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“orderrequest.HandleWorkflowApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“orderrequest.HandleWorkflowApproved”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“orderrequest.HandleWorkflowApproved”中校验业务分支条件
	if doc.Status != statusSubmitted {
		return nil
	}
	// 5. 调用“errors.New”校验“orderrequest.HandleWorkflowApproved”的业务前置条件或分支条件
	if s.shipments == nil {
		return errors.New("service unavailable")
	}
	// 6. 调用“s.shipments.PrepareOrderRequestApproval”生成并返回“orderrequest.HandleWorkflowApproved”的业务处理结果
	return s.shipments.PrepareOrderRequestApproval(ctx, documentID, actorID)
}

func (s *Service) HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.docs.GetByID”获取或更新“orderrequest.HandleWorkflowRejected”的业务数据
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	// 2. 在“orderrequest.HandleWorkflowRejected”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“orderrequest.HandleWorkflowRejected”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“orderrequest.HandleWorkflowRejected”中计算并保存业务中间结果
	doc.Status = statusDraft
	// 5. 调用“UTC”获取或更新“orderrequest.HandleWorkflowRejected”的业务数据
	doc.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.docs.Update”校验“orderrequest.HandleWorkflowRejected”的业务前置条件或分支条件
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“orderrequest.HandleWorkflowRejected”的业务数据
	s.writeAudit(ctx, "order_request.rejected", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	// 8. 返回“orderrequest.HandleWorkflowRejected”的业务处理结果
	return nil
}

func (s *Service) buildItems(ctx context.Context, requestID string, input []ItemParam) ([]entities.OrderRequestItem, int64, error) {
	// 1. 调用“len”校验“orderrequest.buildItems”的业务前置条件或分支条件
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	// 2. 调用“make”获取或更新“orderrequest.buildItems”的业务数据
	items := make([]entities.OrderRequestItem, 0, len(input))
	// 3. 在“orderrequest.buildItems”中声明业务处理所需数据
	var total int64
	// 4. 调用“errors.New”遍历并处理“orderrequest.buildItems”的业务数据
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
		items = append(items, entities.OrderRequestItem{
			ID:             uuid.NewString(),
			RequestID:      requestID,
			ProductID:      product.ID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         strings.TrimSpace(item.Remark),
		})
	}
	// 5. 返回“orderrequest.buildItems”的业务处理结果
	return items, total, nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	// 1. 在“orderrequest.writeAudit”中校验业务分支条件
	if s.audit == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“orderrequest.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.audit, action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func pickScopedStore(actor *authdomain.ActorScope, requested string) (string, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“orderrequest.pickScopedStore”的业务数据
	requested = strings.TrimSpace(requested)
	// 2. 调用“errors.New”校验“orderrequest.pickScopedStore”的业务前置条件或分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		if requested == "" {
			return "", errors.New("STORE_REQUIRED")
		}
		return requested, nil
	}
	// 3. 调用“len”校验“orderrequest.pickScopedStore”的业务前置条件或分支条件
	if requested == "" {
		if len(actor.StoreIDs) == 1 {
			return actor.StoreIDs[0], nil
		}
		return "", errors.New("STORE_REQUIRED")
	}
	// 4. 在“orderrequest.pickScopedStore”中遍历业务数据并逐项处理
	for _, storeID := range actor.StoreIDs {
		if storeID == requested {
			return requested, nil
		}
	}
	// 5. 调用“errors.New”生成并返回“orderrequest.pickScopedStore”的业务处理结果
	return "", errors.New("FORBIDDEN")
}

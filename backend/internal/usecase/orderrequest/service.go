package orderrequest

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/domain/repositories"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	statusDraft     = "draft"
	statusSubmitted = "submitted"
	statusFulfilled = "fulfilled"
	docType         = "OrderRequest"
)

type Service struct {
	db       *gorm.DB
	docs     repositories.OrderRequestRepository
	stores   repositories.StoreRepository
	products repositories.ProductRepository
	workflow workflowdomain.Engine
	inbound  piUC.Contract
}

func NewService(
	db *gorm.DB,
	docs repositories.OrderRequestRepository,
	stores repositories.StoreRepository,
	products repositories.ProductRepository,
	inbound piUC.Contract,
) Contract {
	return &Service{
		db:       db,
		docs:     docs,
		stores:   stores,
		products: products,
		inbound:  inbound,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	s.workflow = engine
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.OrderRequest, error) {
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	storeID, err := pickScopedStore(actor, p.StoreID)
	if err != nil {
		return nil, err
	}
	store, err := s.stores.GetByID(ctx, storeID)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, errors.New("STORE_NOT_FOUND")
	}
	now := time.Now().UTC()
	docID := uuid.NewString()
	items, total, err := s.buildItems(ctx, docID, p.Items)
	if err != nil {
		return nil, err
	}
	doc := &entities.OrderRequest{
		ID:               docID,
		No:               shared.GenerateDocNo("OR", now),
		StoreID:          store.ID,
		OrgNodeID:        store.OrgNodeID,
		Status:           statusSubmitted,
		TotalAmountCents: total,
		Remark:           strings.TrimSpace(p.Remark),
		CreatedBy:        strings.TrimSpace(p.CreatedBy),
		CreatedAt:        now,
		UpdatedAt:        now,
		Items:            items,
	}
	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}
	if _, err := s.workflow.Start(ctx, "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "order_request.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{
		"status":      doc.Status,
		"store_id":    doc.StoreID,
		"line_count":  len(doc.Items),
		"total_cents": doc.TotalAmountCents,
	})
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.OrderRequest, error) {
	doc, err := s.docs.GetByID(ctx, actor, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if doc.Status != statusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	doc.Status = statusSubmitted
	doc.UpdatedAt = time.Now().UTC()
	if err := s.docs.Update(ctx, doc); err != nil {
		return nil, err
	}
	if _, err := s.workflow.Start(ctx, "order_request", workflowdomain.BizRef{
		Type:      "order_request",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "order_request.resubmitted", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error) {
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error) {
	return s.docs.List(ctx, actor, status, limit)
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, documentID, actorID string) error {
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	if doc.Status != statusSubmitted {
		return nil
	}
	if s.inbound != nil {
		lines := make([]piUC.LineParam, 0, len(doc.Items))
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
			lines = append(lines, piUC.LineParam{
				ProductName:    product.Name,
				Qty:            int64(math.Round(item.Quantity)),
				UnitPriceCents: price,
			})
		}
		actorCtx := shared.WithActorRole(ctx, "buyer")
		inboundDoc, err := s.inbound.CreateDraft(actorCtx, piUC.CreateDraftParams{
			CreatedBy:    strings.TrimSpace(actorID),
			SupplierName: "供应链补货",
			Remark:       fmt.Sprintf("来源订货需求单 %s", doc.No),
			Lines:        lines,
		})
		if err != nil {
			return err
		}
		if _, err := s.inbound.Submit(actorCtx, inboundDoc.ID, strings.TrimSpace(actorID)); err != nil {
			return err
		}
		if _, err := s.inbound.Approve(ctx, inboundDoc.ID, strings.TrimSpace(actorID), "admin"); err != nil {
			return err
		}
	}
	doc.Status = statusFulfilled
	doc.UpdatedAt = time.Now().UTC()
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	s.writeAudit(ctx, "order_request.fulfilled", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	return nil
}

func (s *Service) HandleWorkflowRejected(ctx context.Context, documentID, actorID string) error {
	doc, err := s.docs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	doc.Status = statusDraft
	doc.UpdatedAt = time.Now().UTC()
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	s.writeAudit(ctx, "order_request.rejected", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	return nil
}

func (s *Service) buildItems(ctx context.Context, requestID string, input []ItemParam) ([]entities.OrderRequestItem, int64, error) {
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	items := make([]entities.OrderRequestItem, 0, len(input))
	var total int64
	for _, item := range input {
		productID := strings.TrimSpace(item.ProductID)
		if productID == "" {
			return nil, 0, errors.New("PRODUCT_REQUIRED")
		}
		if item.Quantity <= 0 {
			return nil, 0, errors.New("INVALID_QTY")
		}
		product, err := s.products.GetByID(ctx, productID)
		if err != nil {
			return nil, 0, err
		}
		if product == nil {
			return nil, 0, errors.New("PRODUCT_NOT_FOUND")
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
			ProductID:      productID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         strings.TrimSpace(item.Remark),
		})
	}
	return items, total, nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.db == nil {
		return
	}
	_ = shared.WriteAuditLog(s.db.WithContext(ctx), action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func pickScopedStore(actor *authdomain.ActorScope, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		if requested == "" {
			return "", errors.New("STORE_REQUIRED")
		}
		return requested, nil
	}
	if requested == "" {
		if len(actor.StoreIDs) == 1 {
			return actor.StoreIDs[0], nil
		}
		return "", errors.New("STORE_REQUIRED")
	}
	for _, storeID := range actor.StoreIDs {
		if storeID == requested {
			return requested, nil
		}
	}
	return "", errors.New("FORBIDDEN")
}

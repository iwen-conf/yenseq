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
	s.workflow = engine
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.AdHocPurchase, error) {
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	if err := shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager", "store_clerk"); err != nil {
		return nil, err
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
	kind, err := normalizeKind(p.Kind)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Reason) == "" {
		return nil, errors.New("REASON_REQUIRED")
	}
	now := time.Now().UTC()
	docID := uuid.NewString()
	items, total, err := s.buildItems(ctx, docID, p.Items)
	if err != nil {
		return nil, err
	}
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
	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}
	if _, err := s.workflow.Start(ctx, "ad_hoc_purchase", workflowdomain.BizRef{
		Type:      "ad_hoc_purchase",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "ad_hoc_purchase.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.AdHocPurchase, error) {
	if err := shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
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
	if _, err := s.workflow.Start(ctx, "ad_hoc_purchase", workflowdomain.BizRef{
		Type:      "ad_hoc_purchase",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "ad_hoc_purchase.resubmitted", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error) {
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error) {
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
	if doc.Kind == kindPurchase {
		if err := s.runInboundBridge(ctx, doc, actorID); err != nil {
			return err
		}
	}
	doc.Status = statusApproved
	doc.UpdatedAt = time.Now().UTC()
	if err := s.docs.Update(ctx, doc); err != nil {
		return err
	}
	s.writeAudit(ctx, "ad_hoc_purchase.approved", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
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
	s.writeAudit(ctx, "ad_hoc_purchase.rejected", doc.ID, doc.No, actorID, map[string]any{
		"status": doc.Status,
		"kind":   doc.Kind,
	})
	return nil
}

func (s *Service) buildItems(ctx context.Context, purchaseID string, input []ItemParam) ([]entities.AdHocPurchaseItem, int64, error) {
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	items := make([]entities.AdHocPurchaseItem, 0, len(input))
	var total int64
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
	return items, total, nil
}

func (s *Service) runInboundBridge(ctx context.Context, doc *entities.AdHocPurchase, actorID string) error {
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	if s.inbound == nil {
		return errors.New("service unavailable")
	}
	lines := make([]piService.LineParam, 0, len(doc.Items))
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
	actorCtx := shared.WithActorRole(ctx, "buyer")
	actorCtx = shared.WithActorScope(actorCtx, &authdomain.ActorScope{
		UserID:   strings.TrimSpace(actorID),
		BaseRole: "buyer",
		Mode:     authdomain.ScopeModeOrg,
		StoreIDs: []string{doc.StoreID},
	})
	inboundDoc, err := s.inbound.CreateDraft(actorCtx, piService.CreateDraftParams{
		CreatedBy:    strings.TrimSpace(actorID),
		SupplierName: defaultSupplierName,
		Remark:       fmt.Sprintf("来源临采/登记单 %s", doc.No),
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
	return nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.audit == nil {
		return
	}
	_ = shared.WriteAuditLog(ctx, s.audit, action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func normalizeKind(kind string) (string, error) {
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

package storetransfer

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
	shipService "cloudpsi-backend/internal/usecase/shipment"
	"github.com/google/uuid"
)

const (
	statusDraft      = "draft"
	statusSubmitted  = "submitted"
	statusAllocating = "allocating"
	statusShipped    = "shipped"
	statusFulfilled  = "fulfilled"
	docType          = "StoreTransfer"
)

type Service struct {
	audit     repositories.Querier
	docs      repositories.StoreTransfer
	stores    repositories.Store
	products  repositories.Product
	movements repositories.StockMovement
	workflow  workflowdomain.Engine
	shipments shipService.Contract
}

func New(
	audit repositories.Querier,
	docs repositories.StoreTransfer,
	stores repositories.Store,
	products repositories.Product,
	movements repositories.StockMovement,
) Contract {
	return &Service{
		audit:     audit,
		docs:      docs,
		stores:    stores,
		products:  products,
		movements: movements,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	s.workflow = engine
	return s
}

func (s *Service) WithShipmentService(shipments shipService.Contract) *Service {
	s.shipments = shipments
	return s
}

func (s *Service) Create(ctx context.Context, actor *authdomain.ActorScope, p CreateParams) (*entities.StoreTransfer, error) {
	if s.docs == nil || s.stores == nil || s.products == nil || s.workflow == nil {
		return nil, errors.New("service unavailable")
	}
	if err := shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager", "store_clerk"); err != nil {
		return nil, err
	}
	fromStoreID, err := pickScopedStore(actor, p.FromStoreID)
	if err != nil {
		return nil, err
	}
	toStoreID := strings.TrimSpace(p.ToStoreID)
	if toStoreID == "" {
		return nil, errors.New("STORE_REQUIRED")
	}
	if fromStoreID == toStoreID {
		return nil, errors.New("INVALID_STORE_TRANSFER")
	}
	fromStore, err := s.stores.GetByID(ctx, fromStoreID)
	if err != nil {
		return nil, err
	}
	toStore, err := s.stores.GetByID(ctx, toStoreID)
	if err != nil {
		return nil, err
	}
	if fromStore == nil || toStore == nil {
		return nil, errors.New("STORE_NOT_FOUND")
	}
	now := time.Now().UTC()
	docID := uuid.NewString()
	items, total, err := s.buildItems(ctx, docID, p.Items)
	if err != nil {
		return nil, err
	}
	doc := &entities.StoreTransfer{
		ID:                  docID,
		No:                  shared.GenerateDocNo("TR", now),
		FromStoreID:         fromStore.ID,
		ToStoreID:           toStore.ID,
		OrgNodeID:           fromStore.OrgNodeID,
		Status:              statusSubmitted,
		TotalAmountCents:    total,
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
	if _, err := s.workflow.Start(ctx, "store_transfer", workflowdomain.BizRef{
		Type:      "store_transfer",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{
		"total_amount_cents": doc.TotalAmountCents,
	}, doc.CreatedBy); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "store_transfer.created", doc.ID, doc.No, doc.CreatedBy, map[string]any{"status": doc.Status})
	return doc, nil
}

func (s *Service) Resubmit(ctx context.Context, actor *authdomain.ActorScope, documentID, actorID string) (*entities.StoreTransfer, error) {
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
	if _, err := s.workflow.Start(ctx, "store_transfer", workflowdomain.BizRef{
		Type:      "store_transfer",
		ID:        doc.ID,
		OrgNodeID: doc.OrgNodeID,
	}, map[string]any{"total_amount_cents": doc.TotalAmountCents}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "store_transfer.resubmitted", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	return doc, nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StoreTransfer, error) {
	return s.docs.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StoreTransfer, error) {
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
	if s.shipments == nil {
		return errors.New("service unavailable")
	}
	return s.shipments.PrepareStoreTransferApproval(ctx, documentID, actorID)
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
	s.writeAudit(ctx, "store_transfer.rejected", doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	return nil
}

func (s *Service) buildItems(ctx context.Context, transferID string, input []ItemParam) ([]entities.StoreTransferItem, int64, error) {
	if len(input) == 0 {
		return nil, 0, errors.New("LINES_REQUIRED")
	}
	items := make([]entities.StoreTransferItem, 0, len(input))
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
		items = append(items, entities.StoreTransferItem{
			ID:             uuid.NewString(),
			TransferID:     transferID,
			ProductID:      product.ID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			Remark:         strings.TrimSpace(item.Remark),
		})
	}
	return items, total, nil
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.audit == nil {
		return
	}
	_ = shared.WriteAuditLog(ctx, s.audit, action, docType, docID, docNo, strings.TrimSpace(actorID), detail)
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

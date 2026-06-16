package shipment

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
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const (
	statusAllocating = "allocating"
	statusShipped    = "shipped"
	statusReceived   = "received"

	orderRequestBizType  = "order_request"
	storeTransferBizType = "store_transfer"
	shipmentDocType      = "Shipment"
)

type Service struct {
	audit      repositories.Querier
	shipments  repositories.Shipment
	orderDocs  repositories.OrderRequest
	transferDB repositories.StoreTransfer
	stores     repositories.Store
	products   repositories.Product
	movements  repositories.StockMovement
	inbound    piService.Contract
}

func New(
	audit repositories.Querier,
	shipments repositories.Shipment,
	orderDocs repositories.OrderRequest,
	transferDocs repositories.StoreTransfer,
	stores repositories.Store,
	products repositories.Product,
	movements repositories.StockMovement,
	inbound piService.Contract,
) Contract {
	return &Service{
		audit:      audit,
		shipments:  shipments,
		orderDocs:  orderDocs,
		transferDB: transferDocs,
		stores:     stores,
		products:   products,
		movements:  movements,
		inbound:    inbound,
	}
}

func (s *Service) PrepareOrderRequestApproval(ctx context.Context, documentID, actorID string) error {
	doc, err := s.orderDocs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	existing, err := s.shipments.GetByBiz(ctx, orderRequestBizType, doc.ID)
	if err != nil {
		return err
	}
	if existing != nil || doc.Status != "submitted" {
		return nil
	}
	if existing == nil {
		now := time.Now().UTC()
		item := &entities.Shipment{
			ID:          uuid.NewString(),
			No:          shared.GenerateDocNo("SH", now),
			BizType:     orderRequestBizType,
			BizID:       doc.ID,
			OrgNodeID:   doc.OrgNodeID,
			ToStoreID:   doc.StoreID,
			Status:      statusAllocating,
			CreatedBy:   strings.TrimSpace(actorID),
			CreatedAt:   now,
			UpdatedAt:   now,
			AllocatedBy: strings.TrimSpace(actorID),
			AllocatedAt: &now,
		}
		if err := s.shipments.Create(ctx, item); err != nil {
			existing, _ = s.shipments.GetByBiz(ctx, orderRequestBizType, doc.ID)
			if existing == nil {
				return err
			}
		} else {
			s.writeAudit(ctx, "shipment.allocated", item.ID, item.No, actorID, map[string]any{
				"biz_type":    item.BizType,
				"biz_id":      item.BizID,
				"to_store_id": item.ToStoreID,
				"status":      item.Status,
			})
		}
	}
	if doc.Status == "submitted" {
		doc.Status = statusAllocating
		doc.UpdatedAt = time.Now().UTC()
		if err := s.orderDocs.Update(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) PrepareStoreTransferApproval(ctx context.Context, documentID, actorID string) error {
	doc, err := s.transferDB.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	existing, err := s.shipments.GetByBiz(ctx, storeTransferBizType, doc.ID)
	if err != nil {
		return err
	}
	if existing != nil || doc.Status != "submitted" {
		return nil
	}
	if existing == nil {
		now := time.Now().UTC()
		fromStoreID := strings.TrimSpace(doc.FromStoreID)
		item := &entities.Shipment{
			ID:          uuid.NewString(),
			No:          shared.GenerateDocNo("SH", now),
			BizType:     storeTransferBizType,
			BizID:       doc.ID,
			OrgNodeID:   doc.OrgNodeID,
			FromStoreID: &fromStoreID,
			ToStoreID:   doc.ToStoreID,
			Status:      statusAllocating,
			CreatedBy:   strings.TrimSpace(actorID),
			CreatedAt:   now,
			UpdatedAt:   now,
			AllocatedBy: strings.TrimSpace(actorID),
			AllocatedAt: &now,
		}
		if err := s.shipments.Create(ctx, item); err != nil {
			existing, _ = s.shipments.GetByBiz(ctx, storeTransferBizType, doc.ID)
			if existing == nil {
				return err
			}
		} else {
			s.writeAudit(ctx, "shipment.allocated", item.ID, item.No, actorID, map[string]any{
				"biz_type":      item.BizType,
				"biz_id":        item.BizID,
				"from_store_id": item.FromStoreID,
				"to_store_id":   item.ToStoreID,
				"status":        item.Status,
			})
		}
	}
	if doc.Status == "submitted" {
		doc.Status = statusAllocating
		doc.UpdatedAt = time.Now().UTC()
		if err := s.transferDB.Update(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error) {
	return s.shipments.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Shipment, error) {
	return s.shipments.List(ctx, actor, status, limit)
}

func (s *Service) Allocate(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error) {
	if err := ensureSupplyChainLead(actor); err != nil {
		return nil, err
	}
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != statusAllocating {
		return nil, errors.New("INVALID_STATUS")
	}
	now := time.Now().UTC()
	item.Carrier = strings.TrimSpace(p.Carrier)
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	item.Remark = strings.TrimSpace(p.Remark)
	item.AllocatedBy = strings.TrimSpace(actorID)
	item.AllocatedAt = &now
	item.UpdatedAt = now
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "shipment.allocated", item.ID, item.No, actorID, map[string]any{
		"status":      item.Status,
		"carrier":     item.Carrier,
		"tracking_no": item.TrackingNo,
	})
	return item, nil
}

func (s *Service) Ship(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error) {
	if err := ensureSupplyChainLead(actor); err != nil {
		return nil, err
	}
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != statusAllocating {
		return nil, errors.New("INVALID_STATUS")
	}
	now := time.Now().UTC()
	switch item.BizType {
	case storeTransferBizType:
		doc, err := s.transferDB.GetByID(ctx, nil, item.BizID)
		if err != nil {
			return nil, err
		}
		if doc == nil {
			return nil, errors.New("NOT_FOUND")
		}
		fromStore, err := s.stores.GetByID(ctx, doc.FromStoreID)
		if err != nil {
			return nil, err
		}
		if fromStore == nil {
			return nil, errors.New("STORE_NOT_FOUND")
		}
		movements := make([]entities.StockMovement, 0, len(doc.Items))
		for _, line := range doc.Items {
			product, err := s.products.GetByID(ctx, line.ProductID)
			if err != nil {
				return nil, err
			}
			if product == nil {
				return nil, errors.New("PRODUCT_NOT_FOUND")
			}
			cost := product.DefaultPurchasePriceCents
			if line.UnitPriceCents != nil && *line.UnitPriceCents >= 0 {
				cost = *line.UnitPriceCents
			}
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  "STORE_TRANSFER_OUT",
				StoreID:       &fromStore.ID,
				OrgNodeID:     &fromStore.OrgNodeID,
				WarehouseID:   fromStore.WarehouseID,
				ProductID:     product.ID,
				QtyDelta:      -int64(math.Round(line.Quantity)),
				UnitCostCents: cost,
				DocType:       "StoreTransfer",
				DocID:         doc.ID,
				DocNo:         doc.No,
				OccurredAt:    now,
				CreatedBy:     strings.TrimSpace(actorID),
				CreatedAt:     now,
			})
		}
		if len(movements) > 0 {
			if err := s.movements.CreateMany(ctx, movements); err != nil {
				return nil, err
			}
		}
	case orderRequestBizType:
	default:
		return nil, errors.New("INVALID_STATUS")
	}
	item.Carrier = strings.TrimSpace(p.Carrier)
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	item.Remark = strings.TrimSpace(p.Remark)
	item.Status = statusShipped
	item.ShippedBy = strings.TrimSpace(actorID)
	item.ShippedAt = &now
	item.UpdatedAt = now
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.updateParentStatus(ctx, item.BizType, item.BizID, statusShipped, now); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "shipment.shipped", item.ID, item.No, actorID, map[string]any{
		"biz_type":    item.BizType,
		"biz_id":      item.BizID,
		"status":      item.Status,
		"carrier":     item.Carrier,
		"tracking_no": item.TrackingNo,
	})
	return item, nil
}

func (s *Service) Receive(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, params ...ReceiveParams) (*entities.Shipment, error) {
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if err := ensureReceivingActor(actor, item.ToStoreID); err != nil {
		return nil, err
	}
	if item.Status != statusShipped {
		return nil, errors.New("INVALID_STATUS")
	}
	var receiptParams ReceiveParams
	if len(params) > 0 {
		receiptParams = params[0]
		if receiptParams.ReceivedPackageCount < 0 {
			return nil, errors.New("INVALID_RECEIPT_COUNT")
		}
	}
	now := time.Now().UTC()
	switch item.BizType {
	case orderRequestBizType:
		if err := s.receiveOrderRequest(ctx, item.BizID, actorID); err != nil {
			return nil, err
		}
	case storeTransferBizType:
		if err := s.receiveStoreTransfer(ctx, item.BizID, actorID, now); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("INVALID_STATUS")
	}
	item.Status = statusReceived
	item.ReceivedBy = strings.TrimSpace(actorID)
	item.ReceivedAt = &now
	if len(params) > 0 {
		item.ReceiptAttachments = shared.NormalizeAttachmentRefs(receiptParams.ReceiptAttachments)
		item.ReceivedPackageCount = receiptParams.ReceivedPackageCount
		item.ReceiptVariance = strings.TrimSpace(receiptParams.ReceiptVariance)
	}
	item.UpdatedAt = now
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.updateParentStatus(ctx, item.BizType, item.BizID, "fulfilled", now); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "shipment.received", item.ID, item.No, actorID, map[string]any{
		"biz_type":               item.BizType,
		"biz_id":                 item.BizID,
		"status":                 item.Status,
		"received_package_count": item.ReceivedPackageCount,
		"receipt_variance":       item.ReceiptVariance,
	})
	return item, nil
}

func (s *Service) receiveOrderRequest(ctx context.Context, documentID, actorID string) error {
	doc, err := s.orderDocs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	if s.inbound == nil {
		return errors.New("service unavailable")
	}
	store, err := s.stores.GetByID(ctx, doc.StoreID)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("STORE_NOT_FOUND")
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
		UserID:       strings.TrimSpace(actorID),
		BaseRole:     "buyer",
		Mode:         authdomain.ScopeModeOrg,
		OrgNodeIDs:   []string{store.OrgNodeID},
		StoreIDs:     []string{store.ID},
		WarehouseIDs: []string{store.WarehouseID},
	})
	inboundDoc, err := s.inbound.CreateDraft(actorCtx, piService.CreateDraftParams{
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
	if _, err := s.inbound.Approve(actorCtx, inboundDoc.ID, strings.TrimSpace(actorID), "admin"); err != nil {
		return err
	}
	return nil
}

func (s *Service) receiveStoreTransfer(ctx context.Context, documentID, actorID string, now time.Time) error {
	doc, err := s.transferDB.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	toStore, err := s.stores.GetByID(ctx, doc.ToStoreID)
	if err != nil {
		return err
	}
	if toStore == nil {
		return errors.New("STORE_NOT_FOUND")
	}
	movements := make([]entities.StockMovement, 0, len(doc.Items))
	for _, line := range doc.Items {
		product, err := s.products.GetByID(ctx, line.ProductID)
		if err != nil {
			return err
		}
		if product == nil {
			return errors.New("PRODUCT_NOT_FOUND")
		}
		cost := product.DefaultPurchasePriceCents
		if line.UnitPriceCents != nil && *line.UnitPriceCents >= 0 {
			cost = *line.UnitPriceCents
		}
		movements = append(movements, entities.StockMovement{
			ID:            uuid.NewString(),
			MovementType:  "STORE_TRANSFER_IN",
			StoreID:       &toStore.ID,
			OrgNodeID:     &toStore.OrgNodeID,
			WarehouseID:   toStore.WarehouseID,
			ProductID:     product.ID,
			QtyDelta:      int64(math.Round(line.Quantity)),
			UnitCostCents: cost,
			DocType:       "StoreTransfer",
			DocID:         doc.ID,
			DocNo:         doc.No,
			OccurredAt:    now,
			CreatedBy:     strings.TrimSpace(actorID),
			CreatedAt:     now,
		})
	}
	if len(movements) == 0 {
		return nil
	}
	return s.movements.CreateMany(ctx, movements)
}

func (s *Service) updateParentStatus(ctx context.Context, bizType, bizID, status string, now time.Time) error {
	switch bizType {
	case orderRequestBizType:
		doc, err := s.orderDocs.GetByID(ctx, nil, bizID)
		if err != nil {
			return err
		}
		if doc == nil {
			return errors.New("NOT_FOUND")
		}
		doc.Status = status
		doc.UpdatedAt = now
		return s.orderDocs.Update(ctx, doc)
	case storeTransferBizType:
		doc, err := s.transferDB.GetByID(ctx, nil, bizID)
		if err != nil {
			return err
		}
		if doc == nil {
			return errors.New("NOT_FOUND")
		}
		doc.Status = status
		doc.UpdatedAt = now
		return s.transferDB.Update(ctx, doc)
	default:
		return errors.New("NOT_FOUND")
	}
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.audit == nil {
		return
	}
	_ = shared.WriteAuditLog(ctx, s.audit, action, shipmentDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func ensureSupplyChainLead(actor *authdomain.ActorScope) error {
	if actor == nil || strings.TrimSpace(actor.BaseRole) != "supply_chain_lead" {
		return errors.New("FORBIDDEN")
	}
	return nil
}

func ensureReceivingActor(actor *authdomain.ActorScope, toStoreID string) error {
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	role := strings.TrimSpace(actor.BaseRole)
	if role != "store_manager" && role != "store_clerk" {
		return errors.New("FORBIDDEN")
	}
	for _, storeID := range actor.StoreIDs {
		if storeID == toStoreID {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}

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
	// 1. 返回“shipment.New”的业务处理结果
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
	// 1. 调用“s.orderDocs.GetByID”获取或更新“shipment.PrepareOrderRequestApproval”的业务数据
	doc, err := s.orderDocs.GetByID(ctx, nil, documentID)
	// 2. 在“shipment.PrepareOrderRequestApproval”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“shipment.PrepareOrderRequestApproval”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“s.shipments.GetByBiz”获取或更新“shipment.PrepareOrderRequestApproval”的业务数据
	existing, err := s.shipments.GetByBiz(ctx, orderRequestBizType, doc.ID)
	// 5. 在“shipment.PrepareOrderRequestApproval”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 在“shipment.PrepareOrderRequestApproval”中校验业务分支条件
	if existing != nil || doc.Status != "submitted" {
		return nil
	}
	// 7. 调用“UTC”校验“shipment.PrepareOrderRequestApproval”的业务前置条件或分支条件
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
	// 8. 调用“UTC”校验“shipment.PrepareOrderRequestApproval”的业务前置条件或分支条件
	if doc.Status == "submitted" {
		doc.Status = statusAllocating
		doc.UpdatedAt = time.Now().UTC()
		if err := s.orderDocs.Update(ctx, doc); err != nil {
			return err
		}
	}
	// 9. 返回“shipment.PrepareOrderRequestApproval”的业务处理结果
	return nil
}

func (s *Service) PrepareStoreTransferApproval(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.transferDB.GetByID”获取或更新“shipment.PrepareStoreTransferApproval”的业务数据
	doc, err := s.transferDB.GetByID(ctx, nil, documentID)
	// 2. 在“shipment.PrepareStoreTransferApproval”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“shipment.PrepareStoreTransferApproval”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“s.shipments.GetByBiz”获取或更新“shipment.PrepareStoreTransferApproval”的业务数据
	existing, err := s.shipments.GetByBiz(ctx, storeTransferBizType, doc.ID)
	// 5. 在“shipment.PrepareStoreTransferApproval”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 在“shipment.PrepareStoreTransferApproval”中校验业务分支条件
	if existing != nil || doc.Status != "submitted" {
		return nil
	}
	// 7. 调用“UTC”校验“shipment.PrepareStoreTransferApproval”的业务前置条件或分支条件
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
	// 8. 调用“UTC”校验“shipment.PrepareStoreTransferApproval”的业务前置条件或分支条件
	if doc.Status == "submitted" {
		doc.Status = statusAllocating
		doc.UpdatedAt = time.Now().UTC()
		if err := s.transferDB.Update(ctx, doc); err != nil {
			return err
		}
	}
	// 9. 返回“shipment.PrepareStoreTransferApproval”的业务处理结果
	return nil
}

func (s *Service) Get(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error) {
	// 1. 调用“s.shipments.GetByID”生成并返回“shipment.Get”的业务处理结果
	return s.shipments.GetByID(ctx, actor, id)
}

func (s *Service) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Shipment, error) {
	// 1. 调用“s.shipments.List”生成并返回“shipment.List”的业务处理结果
	return s.shipments.List(ctx, actor, status, limit)
}

func (s *Service) Allocate(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error) {
	// 1. 调用“ensureSupplyChainLead”校验“shipment.Allocate”的业务前置条件或分支条件
	if err := ensureSupplyChainLead(actor); err != nil {
		return nil, err
	}
	// 2. 调用“s.shipments.GetByID”获取或更新“shipment.Allocate”的业务数据
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	// 3. 在“shipment.Allocate”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“shipment.Allocate”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“shipment.Allocate”的业务前置条件或分支条件
	if item.Status != statusAllocating {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 调用“UTC”获取或更新“shipment.Allocate”的业务数据
	now := time.Now().UTC()
	// 7. 调用“strings.TrimSpace”获取或更新“shipment.Allocate”的业务数据
	item.Carrier = strings.TrimSpace(p.Carrier)
	// 8. 调用“strings.TrimSpace”获取或更新“shipment.Allocate”的业务数据
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	// 9. 调用“strings.TrimSpace”获取或更新“shipment.Allocate”的业务数据
	item.Remark = strings.TrimSpace(p.Remark)
	// 10. 调用“strings.TrimSpace”获取或更新“shipment.Allocate”的业务数据
	item.AllocatedBy = strings.TrimSpace(actorID)
	// 11. 在“shipment.Allocate”中计算并保存业务中间结果
	item.AllocatedAt = &now
	// 12. 在“shipment.Allocate”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 13. 调用“s.shipments.Update”校验“shipment.Allocate”的业务前置条件或分支条件
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	// 14. 调用“s.writeAudit”获取或更新“shipment.Allocate”的业务数据
	s.writeAudit(ctx, "shipment.allocated", item.ID, item.No, actorID, map[string]any{
		"status":      item.Status,
		"carrier":     item.Carrier,
		"tracking_no": item.TrackingNo,
	})
	// 15. 返回“shipment.Allocate”的业务处理结果
	return item, nil
}

func (s *Service) Ship(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, p UpdateParams) (*entities.Shipment, error) {
	// 1. 调用“ensureSupplyChainLead”校验“shipment.Ship”的业务前置条件或分支条件
	if err := ensureSupplyChainLead(actor); err != nil {
		return nil, err
	}
	// 2. 调用“s.shipments.GetByID”获取或更新“shipment.Ship”的业务数据
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	// 3. 在“shipment.Ship”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“shipment.Ship”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“shipment.Ship”的业务前置条件或分支条件
	if item.Status != statusAllocating {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 调用“UTC”获取或更新“shipment.Ship”的业务数据
	now := time.Now().UTC()
	// 7. 调用“s.transferDB.GetByID”获取或更新“shipment.Ship”的业务数据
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
	// 8. 调用“strings.TrimSpace”获取或更新“shipment.Ship”的业务数据
	item.Carrier = strings.TrimSpace(p.Carrier)
	// 9. 调用“strings.TrimSpace”获取或更新“shipment.Ship”的业务数据
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	// 10. 调用“strings.TrimSpace”获取或更新“shipment.Ship”的业务数据
	item.Remark = strings.TrimSpace(p.Remark)
	// 11. 在“shipment.Ship”中计算并保存业务中间结果
	item.Status = statusShipped
	// 12. 调用“strings.TrimSpace”获取或更新“shipment.Ship”的业务数据
	item.ShippedBy = strings.TrimSpace(actorID)
	// 13. 在“shipment.Ship”中计算并保存业务中间结果
	item.ShippedAt = &now
	// 14. 在“shipment.Ship”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 15. 调用“s.shipments.Update”校验“shipment.Ship”的业务前置条件或分支条件
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	// 16. 调用“s.updateParentStatus”校验“shipment.Ship”的业务前置条件或分支条件
	if err := s.updateParentStatus(ctx, item.BizType, item.BizID, statusShipped, now); err != nil {
		return nil, err
	}
	// 17. 调用“s.writeAudit”获取或更新“shipment.Ship”的业务数据
	s.writeAudit(ctx, "shipment.shipped", item.ID, item.No, actorID, map[string]any{
		"biz_type":    item.BizType,
		"biz_id":      item.BizID,
		"status":      item.Status,
		"carrier":     item.Carrier,
		"tracking_no": item.TrackingNo,
	})
	// 18. 返回“shipment.Ship”的业务处理结果
	return item, nil
}

func (s *Service) Receive(ctx context.Context, actor *authdomain.ActorScope, shipmentID, actorID string, params ...ReceiveParams) (*entities.Shipment, error) {
	// 1. 调用“s.shipments.GetByID”获取或更新“shipment.Receive”的业务数据
	item, err := s.shipments.GetByID(ctx, nil, shipmentID)
	// 2. 在“shipment.Receive”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“shipment.Receive”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“ensureReceivingActor”校验“shipment.Receive”的业务前置条件或分支条件
	if err := ensureReceivingActor(actor, item.ToStoreID); err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“shipment.Receive”的业务前置条件或分支条件
	if item.Status != statusShipped {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 在“shipment.Receive”中声明业务处理所需数据
	var receiptParams ReceiveParams
	// 7. 调用“len”校验“shipment.Receive”的业务前置条件或分支条件
	if len(params) > 0 {
		receiptParams = params[0]
		if receiptParams.ReceivedPackageCount < 0 {
			return nil, errors.New("INVALID_RECEIPT_COUNT")
		}
	}
	// 8. 调用“UTC”获取或更新“shipment.Receive”的业务数据
	now := time.Now().UTC()
	// 9. 调用“s.receiveOrderRequest”获取或更新“shipment.Receive”的业务数据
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
	// 10. 在“shipment.Receive”中计算并保存业务中间结果
	item.Status = statusReceived
	// 11. 调用“strings.TrimSpace”获取或更新“shipment.Receive”的业务数据
	item.ReceivedBy = strings.TrimSpace(actorID)
	// 12. 在“shipment.Receive”中计算并保存业务中间结果
	item.ReceivedAt = &now
	// 13. 调用“len”校验“shipment.Receive”的业务前置条件或分支条件
	if len(params) > 0 {
		item.ReceiptAttachments = shared.NormalizeAttachmentRefs(receiptParams.ReceiptAttachments)
		item.ReceivedPackageCount = receiptParams.ReceivedPackageCount
		item.ReceiptVariance = strings.TrimSpace(receiptParams.ReceiptVariance)
	}
	// 14. 在“shipment.Receive”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 15. 调用“s.shipments.Update”校验“shipment.Receive”的业务前置条件或分支条件
	if err := s.shipments.Update(ctx, item); err != nil {
		return nil, err
	}
	// 16. 调用“s.updateParentStatus”校验“shipment.Receive”的业务前置条件或分支条件
	if err := s.updateParentStatus(ctx, item.BizType, item.BizID, "fulfilled", now); err != nil {
		return nil, err
	}
	// 17. 调用“s.writeAudit”获取或更新“shipment.Receive”的业务数据
	s.writeAudit(ctx, "shipment.received", item.ID, item.No, actorID, map[string]any{
		"biz_type":               item.BizType,
		"biz_id":                 item.BizID,
		"status":                 item.Status,
		"received_package_count": item.ReceivedPackageCount,
		"receipt_variance":       item.ReceiptVariance,
	})
	// 18. 返回“shipment.Receive”的业务处理结果
	return item, nil
}

func (s *Service) receiveOrderRequest(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.orderDocs.GetByID”获取或更新“shipment.receiveOrderRequest”的业务数据
	doc, err := s.orderDocs.GetByID(ctx, nil, documentID)
	// 2. 在“shipment.receiveOrderRequest”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“shipment.receiveOrderRequest”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“shipment.receiveOrderRequest”的业务前置条件或分支条件
	if s.inbound == nil {
		return errors.New("service unavailable")
	}
	// 5. 调用“s.stores.GetByID”获取或更新“shipment.receiveOrderRequest”的业务数据
	store, err := s.stores.GetByID(ctx, doc.StoreID)
	// 6. 在“shipment.receiveOrderRequest”中校验业务分支条件
	if err != nil {
		return err
	}
	// 7. 调用“errors.New”校验“shipment.receiveOrderRequest”的业务前置条件或分支条件
	if store == nil {
		return errors.New("STORE_NOT_FOUND")
	}
	// 8. 调用“make”获取或更新“shipment.receiveOrderRequest”的业务数据
	lines := make([]piService.LineParam, 0, len(doc.Items))
	// 9. 调用“s.products.GetByID”遍历并处理“shipment.receiveOrderRequest”的业务数据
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
	// 10. 调用“shared.WithActorRole”获取或更新“shipment.receiveOrderRequest”的业务数据
	actorCtx := shared.WithActorRole(ctx, "buyer")
	// 11. 调用“shared.WithActorScope”获取或更新“shipment.receiveOrderRequest”的业务数据
	actorCtx = shared.WithActorScope(actorCtx, &authdomain.ActorScope{
		UserID:       strings.TrimSpace(actorID),
		BaseRole:     "buyer",
		Mode:         authdomain.ScopeModeOrg,
		OrgNodeIDs:   []string{store.OrgNodeID},
		StoreIDs:     []string{store.ID},
		WarehouseIDs: []string{store.WarehouseID},
	})
	// 12. 调用“s.inbound.CreateDraft”获取或更新“shipment.receiveOrderRequest”的业务数据
	inboundDoc, err := s.inbound.CreateDraft(actorCtx, piService.CreateDraftParams{
		CreatedBy:    strings.TrimSpace(actorID),
		SupplierName: "供应链补货",
		Remark:       fmt.Sprintf("来源订货需求单 %s", doc.No),
		Lines:        lines,
	})
	// 13. 在“shipment.receiveOrderRequest”中校验业务分支条件
	if err != nil {
		return err
	}
	// 14. 调用“s.inbound.Submit”校验“shipment.receiveOrderRequest”的业务前置条件或分支条件
	if _, err := s.inbound.Submit(actorCtx, inboundDoc.ID, strings.TrimSpace(actorID)); err != nil {
		return err
	}
	// 15. 调用“s.inbound.Approve”校验“shipment.receiveOrderRequest”的业务前置条件或分支条件
	if _, err := s.inbound.Approve(actorCtx, inboundDoc.ID, strings.TrimSpace(actorID), "admin"); err != nil {
		return err
	}
	// 16. 返回“shipment.receiveOrderRequest”的业务处理结果
	return nil
}

func (s *Service) receiveStoreTransfer(ctx context.Context, documentID, actorID string, now time.Time) error {
	// 1. 调用“s.transferDB.GetByID”获取或更新“shipment.receiveStoreTransfer”的业务数据
	doc, err := s.transferDB.GetByID(ctx, nil, documentID)
	// 2. 在“shipment.receiveStoreTransfer”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“shipment.receiveStoreTransfer”的业务前置条件或分支条件
	if doc == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 调用“s.stores.GetByID”获取或更新“shipment.receiveStoreTransfer”的业务数据
	toStore, err := s.stores.GetByID(ctx, doc.ToStoreID)
	// 5. 在“shipment.receiveStoreTransfer”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“errors.New”校验“shipment.receiveStoreTransfer”的业务前置条件或分支条件
	if toStore == nil {
		return errors.New("STORE_NOT_FOUND")
	}
	// 7. 调用“make”获取或更新“shipment.receiveStoreTransfer”的业务数据
	movements := make([]entities.StockMovement, 0, len(doc.Items))
	// 8. 调用“s.products.GetByID”遍历并处理“shipment.receiveStoreTransfer”的业务数据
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
	// 9. 调用“len”校验“shipment.receiveStoreTransfer”的业务前置条件或分支条件
	if len(movements) == 0 {
		return nil
	}
	// 10. 调用“s.movements.CreateMany”生成并返回“shipment.receiveStoreTransfer”的业务处理结果
	return s.movements.CreateMany(ctx, movements)
}

func (s *Service) updateParentStatus(ctx context.Context, bizType, bizID, status string, now time.Time) error {
	// 1. 调用“s.orderDocs.GetByID”获取或更新“shipment.updateParentStatus”的业务数据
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
	// 1. 在“shipment.writeAudit”中校验业务分支条件
	if s.audit == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“shipment.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.audit, action, shipmentDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func ensureSupplyChainLead(actor *authdomain.ActorScope) error {
	// 1. 调用“strings.TrimSpace”校验“shipment.ensureSupplyChainLead”的业务前置条件或分支条件
	if actor == nil || strings.TrimSpace(actor.BaseRole) != "supply_chain_lead" {
		return errors.New("FORBIDDEN")
	}
	// 2. 返回“shipment.ensureSupplyChainLead”的业务处理结果
	return nil
}

func ensureReceivingActor(actor *authdomain.ActorScope, toStoreID string) error {
	// 1. 调用“errors.New”校验“shipment.ensureReceivingActor”的业务前置条件或分支条件
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shipment.ensureReceivingActor”的业务数据
	role := strings.TrimSpace(actor.BaseRole)
	// 3. 调用“errors.New”校验“shipment.ensureReceivingActor”的业务前置条件或分支条件
	if role != "store_manager" && role != "store_clerk" {
		return errors.New("FORBIDDEN")
	}
	// 4. 在“shipment.ensureReceivingActor”中遍历业务数据并逐项处理
	for _, storeID := range actor.StoreIDs {
		if storeID == toStoreID {
			return nil
		}
	}
	// 5. 调用“errors.New”生成并返回“shipment.ensureReceivingActor”的业务处理结果
	return errors.New("FORBIDDEN")
}

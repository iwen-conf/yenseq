package purchaseinbound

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

const docType = "PurchaseInbound"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	docs      repositories.PurchaseInbound
	movements repositories.StockMovement
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.PurchaseInbound,
	movements repositories.StockMovement,
) Contract {
	// 1. 返回“purchaseinbound.New”的业务处理结果
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreatePurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if strings.TrimSpace(p.SupplierName) == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	// 4. 调用“len”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	// 5. 调用“shared.ActorRoleFromContext”获取或更新“purchaseinbound.CreateDraft”的业务数据
	role := shared.ActorRoleFromContext(ctx)
	// 6. 在“purchaseinbound.CreateDraft”中声明业务处理所需数据
	var settings *shared.AdminConsoleSettings
	// 7. 调用“shared.LoadAdminConsoleSettings”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if role != "" {
		loaded, err := shared.LoadAdminConsoleSettings(ctx, s.q)
		if err != nil {
			return nil, err
		}
		settings = loaded
	}
	// 8. 调用“strings.TrimSpace”遍历并处理“purchaseinbound.CreateDraft”的业务数据
	for _, ln := range p.Lines {
		if strings.TrimSpace(ln.ProductID) == "" && strings.TrimSpace(ln.ProductCode) == "" && strings.TrimSpace(ln.ProductName) == "" {
			return nil, errors.New("PRODUCT_REQUIRED")
		}
		if ln.Qty <= 0 {
			return nil, errors.New("INVALID_QTY")
		}
		if ln.UnitPriceCents < 0 {
			return nil, errors.New("INVALID_UNIT_PRICE")
		}
	}

	// 9. 调用“UTC”获取或更新“purchaseinbound.CreateDraft”的业务数据
	occurredAt := time.Now().UTC()
	// 10. 调用“p.OccurredAt.IsZero”校验“purchaseinbound.CreateDraft”的业务前置条件或分支条件
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	// 11. 在“purchaseinbound.CreateDraft”中声明业务处理所需数据
	var doc *entities.PurchaseInbound
	// 12. 调用“s.txManager.Exec”获取或更新“purchaseinbound.CreateDraft”的业务数据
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
		supplier, err := shared.GetOrCreateSupplier(txCtx, q, p.SupplierName)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		docID := uuid.NewString()
		lines := make([]entities.PurchaseInboundLine, 0, len(p.Lines))
		var amountExclTaxCents int64
		var amountTaxCents int64
		doc = &entities.PurchaseInbound{
			ID:                  docID,
			No:                  shared.GenerateDocNo("PI", occurredAt),
			Status:              shared.DocStatusDraft,
			SupplierID:          supplier.ID,
			SupplierName:        supplier.Name,
			StoreID:             nil,
			OrgNodeID:           nil,
			WarehouseID:         warehouse.ID,
			WarehouseName:       warehouse.Name,
			DueAt:               shared.NormalizeDueAt(occurredAt, supplier.PaymentTermDays),
			OccurredAt:          occurredAt,
			Remark:              strings.TrimSpace(p.Remark),
			EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
			CreatedBy:           p.CreatedBy,
			CreatedAt:           now,
		}
		if scopedStore != nil {
			doc.StoreID = &scopedStore.ID
			doc.OrgNodeID = &scopedStore.OrgNodeID
		}
		for _, ln := range p.Lines {
			product, err := shared.ResolveProductForDocument(txCtx, q, shared.ProductLookup{
				ProductID:         ln.ProductID,
				ProductCode:       ln.ProductCode,
				ProductName:       ln.ProductName,
				AllowCreateByName: true,
			})
			if err != nil {
				return err
			}
			defaultPurchasePriceCents := product.DefaultPurchasePriceCents
			defaultTaxRateBps := product.DefaultTaxRateBps
			quote, err := shared.FindEffectiveSupplierProduct(txCtx, q, supplier.ID, product.ID, occurredAt)
			if err != nil {
				return err
			}
			if quote != nil {
				defaultPurchasePriceCents = quote.PriceCents
				if quote.TaxRateBps > 0 {
					defaultTaxRateBps = quote.TaxRateBps
				}
			}
			requestedUnitPriceCents := ln.UnitPriceCents
			if requestedUnitPriceCents == 0 && defaultPurchasePriceCents > 0 {
				requestedUnitPriceCents = defaultPurchasePriceCents
			}
			unitPriceCents, err := shared.ResolveDocumentUnitPrice(settings, role, shared.PermissionEditPurchasePrice, requestedUnitPriceCents, defaultPurchasePriceCents)
			if err != nil {
				return err
			}
			tax := shared.CalculateTaxSummary(ln.Qty, unitPriceCents, product.TaxMode, defaultTaxRateBps)
			amountExclTaxCents += tax.LineSubtotalCents
			amountTaxCents += tax.LineTaxCents
			lines = append(lines, entities.PurchaseInboundLine{
				ID:                uuid.NewString(),
				PurchaseInboundID: doc.ID,
				ProductID:         product.ID,
				ProductName:       product.Name,
				Qty:               ln.Qty,
				UnitPriceCents:    unitPriceCents,
				TaxMode:           tax.TaxMode,
				TaxRateBps:        tax.TaxRateBps,
				LineSubtotalCents: tax.LineSubtotalCents,
				LineTaxCents:      tax.LineTaxCents,
				LineTotalCents:    tax.LineTotalCents,
				CreatedAt:         now,
			})
		}
		doc.AmountExclTaxCents = amountExclTaxCents
		doc.AmountTaxCents = amountTaxCents
		doc.AmountTotalCents = amountExclTaxCents + amountTaxCents
		doc.Lines = lines

		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_inbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"supplier_name": doc.SupplierName,
			"line_count":    len(lines),
		})
	})
	// 13. 在“purchaseinbound.CreateDraft”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 14. 返回“purchaseinbound.CreateDraft”的业务处理结果
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.Submit”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“purchaseinbound.Submit”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitPurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.transition”生成并返回“purchaseinbound.Submit”的业务处理结果
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "purchase_inbound.submitted", func(doc *entities.PurchaseInbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.Approve”的业务前置条件或分支条件
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“purchaseinbound.Approve”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewPurchaseInbound, "owner", "admin", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“purchaseinbound.Approve”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“purchaseinbound.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“purchaseinbound.Approve”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“purchaseinbound.Approve”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“purchaseinbound.Approve”的业务前置条件或分支条件
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 调用“s.txManager.Exec”获取或更新“purchaseinbound.Approve”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		now := time.Now().UTC()
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		amountDueCents := doc.AmountTotalCents
		if amountDueCents <= 0 {
			amountDueCents = 0
		}
		for _, ln := range doc.Lines {
			if amountDueCents == 0 {
				amountDueCents += ln.LineTotalCents
				if ln.LineTotalCents == 0 {
					amountDueCents += ln.Qty * ln.UnitPriceCents
				}
			}
			unitCostCents := int64(0)
			if ln.Qty > 0 {
				unitCostCents = ln.LineSubtotalCents / ln.Qty
				if unitCostCents == 0 {
					unitCostCents = ln.UnitPriceCents
				}
			}
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementInboundPurchase,
				StoreID:       doc.StoreID,
				OrgNodeID:     doc.OrgNodeID,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      ln.Qty,
				UnitCostCents: unitCostCents,
				DocType:       docType,
				DocID:         doc.ID,
				DocNo:         doc.No,
				OccurredAt:    doc.OccurredAt,
				CreatedBy:     actorID,
				CreatedAt:     now,
			})
		}
		if err := s.movements.CreateManyWithQuerier(txCtx, q, movements); err != nil {
			return err
		}
		if err := shared.CreateLedgerIfAbsent(txCtx, q, shared.CreateLedgerParams{
			Direction:        shared.SettlementDirectionPayable,
			CounterpartyType: shared.SettlementCounterpartySupplier,
			CounterpartyID:   doc.SupplierID,
			CounterpartyName: doc.SupplierName,
			SourceDocType:    docType,
			SourceDocID:      doc.ID,
			SourceDocNo:      doc.No,
			AmountDueCents:   amountDueCents,
			DueAt:            doc.DueAt,
			OccurredAt:       doc.OccurredAt,
			CreatedBy:        actorID,
		}); err != nil {
			return err
		}

		doc.Status = shared.DocStatusCompleted
		doc.ApprovedBy = actorID
		doc.ApprovedAt = now
		doc.CompletedAt = now
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_inbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	// 9. 在“purchaseinbound.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“purchaseinbound.Approve”的业务处理结果
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.Cancel”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“purchaseinbound.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelPurchaseInbound, "owner", "admin", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“purchaseinbound.Cancel”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 4. 在“purchaseinbound.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“purchaseinbound.Cancel”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“shared.EnsureWarehouseAllowed”校验“purchaseinbound.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“purchaseinbound.Cancel”的业务前置条件或分支条件
	if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
		return nil, errors.New("INVALID_STATUS")
	}
	// 8. 在“purchaseinbound.Cancel”中计算并保存业务中间结果
	doc.Status = shared.DocStatusCanceled
	// 9. 在“purchaseinbound.Cancel”中计算并保存业务中间结果
	doc.CanceledBy = actorID
	// 10. 调用“UTC”获取或更新“purchaseinbound.Cancel”的业务数据
	doc.CanceledAt = time.Now().UTC()
	// 11. 调用“s.txManager.Exec”获取或更新“purchaseinbound.Cancel”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "purchase_inbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	// 12. 在“purchaseinbound.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 13. 返回“purchaseinbound.Cancel”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.Get”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”获取或更新“purchaseinbound.Get”的业务数据
	doc, err := s.docs.GetByID(ctx, id)
	// 3. 在“purchaseinbound.Get”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“purchaseinbound.Get”中校验业务分支条件
	if doc == nil {
		return nil, nil
	}
	// 5. 调用“shared.EnsureWarehouseAllowed”校验“purchaseinbound.Get”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	// 6. 返回“purchaseinbound.Get”的业务处理结果
	return doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.PurchaseInbound, error) {
	// 1. 调用“s.ensureReady”校验“purchaseinbound.List”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.List”生成并返回“purchaseinbound.List”的业务处理结果
	return s.docs.List(ctx, shared.ActorScopeFromContext(ctx), status, limit)
}

func (s *Service) transition(
	ctx context.Context,
	documentID string,
	actorID string,
	fromStatus string,
	toStatus string,
	action string,
	mutate func(doc *entities.PurchaseInbound),
) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.docs.GetByID”获取或更新“purchaseinbound.transition”的业务数据
	doc, err := s.docs.GetByID(ctx, documentID)
	// 2. 在“purchaseinbound.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“purchaseinbound.transition”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“shared.EnsureWarehouseAllowed”校验“purchaseinbound.transition”的业务前置条件或分支条件
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“purchaseinbound.transition”的业务前置条件或分支条件
	if doc.Status != fromStatus {
		return nil, errors.New("INVALID_STATUS")
	}
	// 6. 在“purchaseinbound.transition”中计算并保存业务中间结果
	doc.Status = toStatus
	// 7. 调用“mutate”校验“purchaseinbound.transition”的业务前置条件或分支条件
	if mutate != nil {
		mutate(doc)
	}
	// 8. 调用“s.txManager.Exec”获取或更新“purchaseinbound.transition”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	// 9. 在“purchaseinbound.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 返回“purchaseinbound.transition”的业务处理结果
	return doc, nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	// 1. 调用“errors.New”校验“purchaseinbound.ensureReady”的业务前置条件或分支条件
	if s == nil || s.q == nil || s.txManager == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	// 2. 调用“errors.New”校验“purchaseinbound.ensureReady”的业务前置条件或分支条件
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	// 3. 返回“purchaseinbound.ensureReady”的业务处理结果
	return nil
}

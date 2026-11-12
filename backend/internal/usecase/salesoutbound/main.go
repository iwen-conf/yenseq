package salesoutbound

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

const docType = "SalesOutbound"

type Service struct {
	q         repositories.Querier
	txManager repositories.TxManager
	docs      repositories.SalesOutbound
	movements repositories.StockMovement
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	docs repositories.SalesOutbound,
	movements repositories.StockMovement,
) Contract {
	// 1. 返回“salesoutbound.New”的业务处理结果
	return &Service{
		q:         q,
		txManager: txManager,
		docs:      docs,
		movements: movements,
	}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionCreateSalesOutbound, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if strings.TrimSpace(p.CustomerName) == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
	}
	// 4. 调用“len”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	// 5. 调用“shared.ActorRoleFromContext”获取或更新“salesoutbound.CreateDraft”的业务数据
	role := shared.ActorRoleFromContext(ctx)
	// 6. 在“salesoutbound.CreateDraft”中声明业务处理所需数据
	var settings *shared.AdminConsoleSettings
	// 7. 调用“shared.LoadAdminConsoleSettings”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if role != "" {
		loaded, err := shared.LoadAdminConsoleSettings(ctx, s.q)
		if err != nil {
			return nil, err
		}
		settings = loaded
	}
	// 8. 调用“strings.TrimSpace”遍历并处理“salesoutbound.CreateDraft”的业务数据
	for _, ln := range p.Lines {
		if strings.TrimSpace(ln.ProductName) == "" {
			return nil, errors.New("PRODUCT_REQUIRED")
		}
		if ln.Qty <= 0 {
			return nil, errors.New("INVALID_QTY")
		}
		if ln.UnitPriceCents < 0 {
			return nil, errors.New("INVALID_UNIT_PRICE")
		}
	}

	// 9. 调用“UTC”获取或更新“salesoutbound.CreateDraft”的业务数据
	occurredAt := time.Now().UTC()
	// 10. 调用“p.OccurredAt.IsZero”校验“salesoutbound.CreateDraft”的业务前置条件或分支条件
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	// 11. 在“salesoutbound.CreateDraft”中声明业务处理所需数据
	var doc *entities.SalesOutbound
	// 12. 调用“s.txManager.Exec”获取或更新“salesoutbound.CreateDraft”的业务数据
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
		customer, err := shared.GetOrCreateCustomer(txCtx, q, p.CustomerName)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		doc = &entities.SalesOutbound{
			ID:            uuid.NewString(),
			No:            shared.GenerateDocNo("SO", occurredAt),
			Status:        shared.DocStatusDraft,
			CustomerID:    customer.ID,
			CustomerName:  customer.Name,
			StoreID:       nil,
			OrgNodeID:     nil,
			WarehouseID:   warehouse.ID,
			WarehouseName: warehouse.Name,
			DueAt:         shared.NormalizeDueAt(occurredAt, customer.PaymentTermDays),
			OccurredAt:    occurredAt,
			Remark:        strings.TrimSpace(p.Remark),
			CreatedBy:     p.CreatedBy,
			CreatedAt:     now,
		}
		if scopedStore != nil {
			doc.StoreID = &scopedStore.ID
			doc.OrgNodeID = &scopedStore.OrgNodeID
		}
		lines := make([]entities.SalesOutboundLine, 0, len(p.Lines))
		var amountExclTaxCents int64
		var amountTaxCents int64
		for _, ln := range p.Lines {
			product, err := shared.GetOrCreateProduct(txCtx, q, ln.ProductName)
			if err != nil {
				return err
			}
			unitPriceCents, err := shared.ResolveDocumentUnitPrice(settings, role, shared.PermissionEditSalesPrice, ln.UnitPriceCents, product.DefaultSalePriceCents)
			if err != nil {
				return err
			}
			tax := shared.CalculateTaxSummary(ln.Qty, unitPriceCents, product.TaxMode, product.DefaultTaxRateBps)
			amountExclTaxCents += tax.LineSubtotalCents
			amountTaxCents += tax.LineTaxCents
			lines = append(lines, entities.SalesOutboundLine{
				ID:                   uuid.NewString(),
				SalesOutboundID:      doc.ID,
				ProductID:            product.ID,
				ProductName:          product.Name,
				Qty:                  ln.Qty,
				UnitPriceCents:       unitPriceCents,
				UnitCostCents:        0,
				TaxMode:              tax.TaxMode,
				TaxRateBps:           tax.TaxRateBps,
				LineSubtotalCents:    tax.LineSubtotalCents,
				LineTaxCents:         tax.LineTaxCents,
				LineTotalCents:       tax.LineTotalCents,
				LineCostCents:        0,
				LineGrossProfitCents: 0,
				CreatedAt:            now,
			})
		}
		doc.AmountExclTaxCents = amountExclTaxCents
		doc.AmountTaxCents = amountTaxCents
		doc.AmountTotalCents = amountExclTaxCents + amountTaxCents
		doc.Lines = lines

		if err := s.docs.Create(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"customer_name": doc.CustomerName,
			"line_count":    len(lines),
		})
	})
	// 13. 在“salesoutbound.CreateDraft”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 14. 返回“salesoutbound.CreateDraft”的业务处理结果
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.Submit”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureContextAdminConsolePermission”校验“salesoutbound.Submit”的业务前置条件或分支条件
	if err := shared.EnsureContextAdminConsolePermission(ctx, s.q, shared.PermissionSubmitSalesOutbound, "owner", "admin", "seller"); err != nil {
		return nil, err
	}
	// 3. 调用“s.transition”生成并返回“salesoutbound.Submit”的业务处理结果
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "sales_outbound.submitted", func(doc *entities.SalesOutbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.Approve”的业务前置条件或分支条件
	if err := s.ensureReady(true); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“salesoutbound.Approve”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionReviewSalesOutbound, "owner", "admin"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“salesoutbound.Approve”的业务数据
	doc, err := s.docs.GetByID(ctx, shared.ActorScopeFromContext(ctx), documentID)
	// 4. 在“salesoutbound.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“salesoutbound.Approve”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“errors.New”校验“salesoutbound.Approve”的业务前置条件或分支条件
	if doc.Status != shared.DocStatusPendingReview {
		return nil, errors.New("INVALID_STATUS")
	}

	// 7. 调用“s.txManager.Exec”获取或更新“salesoutbound.Approve”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		if err := claimStatus(txCtx, tx, doc.ID, shared.DocStatusPendingReview, shared.DocStatusCompleted); err != nil {
			return err
		}
		q := shared.NewTxQuerier(tx)
		now := time.Now().UTC()
		movements := make([]entities.StockMovement, 0, len(doc.Lines))
		allocated := make(map[string]int64, len(doc.Lines))
		amountDueCents := doc.AmountTotalCents
		for index, ln := range doc.Lines {
			if amountDueCents == 0 {
				amountDueCents += ln.LineTotalCents
				if ln.LineTotalCents == 0 {
					amountDueCents += ln.Qty * ln.UnitPriceCents
				}
			}
			onHand, _, avgCostCents, err := shared.CurrentInventoryMetrics(txCtx, q, doc.WarehouseID, ln.ProductID)
			if err != nil {
				return err
			}
			if onHand-allocated[ln.ProductID] < ln.Qty {
				return errors.New("INSUFFICIENT_STOCK")
			}
			allocated[ln.ProductID] += ln.Qty
			lineCostCents := ln.Qty * avgCostCents
			lineGrossProfitCents := ln.LineSubtotalCents - lineCostCents
			if err := s.docs.UpdateLineCosts(txCtx, q, ln.ID, avgCostCents, lineCostCents, lineGrossProfitCents); err != nil {
				return err
			}
			doc.Lines[index].UnitCostCents = avgCostCents
			doc.Lines[index].LineCostCents = lineCostCents
			doc.Lines[index].LineGrossProfitCents = lineGrossProfitCents
			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  shared.MovementOutboundSale,
				StoreID:       doc.StoreID,
				OrgNodeID:     doc.OrgNodeID,
				WarehouseID:   doc.WarehouseID,
				ProductID:     ln.ProductID,
				QtyDelta:      -ln.Qty,
				UnitCostCents: avgCostCents,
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
			Direction:        shared.SettlementDirectionReceivable,
			CounterpartyType: shared.SettlementCounterpartyCustomer,
			CounterpartyID:   doc.CustomerID,
			CounterpartyName: doc.CustomerName,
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
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	// 8. 在“salesoutbound.Approve”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 返回“salesoutbound.Approve”的业务处理结果
	return doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.Cancel”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“salesoutbound.Cancel”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionCancelSalesOutbound, "owner", "admin"); err != nil {
		return nil, err
	}
	// 3. 调用“s.docs.GetByID”获取或更新“salesoutbound.Cancel”的业务数据
	doc, err := s.docs.GetByID(ctx, shared.ActorScopeFromContext(ctx), documentID)
	// 4. 在“salesoutbound.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“salesoutbound.Cancel”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 6. 调用“errors.New”校验“salesoutbound.Cancel”的业务前置条件或分支条件
	if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
		return nil, errors.New("INVALID_STATUS")
	}
	fromStatus := doc.Status
	// 7. 在“salesoutbound.Cancel”中计算并保存业务中间结果
	doc.Status = shared.DocStatusCanceled
	// 8. 在“salesoutbound.Cancel”中计算并保存业务中间结果
	doc.CanceledBy = actorID
	// 9. 调用“UTC”获取或更新“salesoutbound.Cancel”的业务数据
	doc.CanceledAt = time.Now().UTC()
	// 10. 调用“s.txManager.Exec”获取或更新“salesoutbound.Cancel”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		if err := claimStatus(txCtx, tx, doc.ID, fromStatus, shared.DocStatusCanceled); err != nil {
			return err
		}
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, "sales_outbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	// 11. 在“salesoutbound.Cancel”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 12. 返回“salesoutbound.Cancel”的业务处理结果
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.Get”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.GetByID”生成并返回“salesoutbound.Get”的业务处理结果
	return s.docs.GetByID(ctx, shared.ActorScopeFromContext(ctx), id)
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.SalesOutbound, error) {
	// 1. 调用“s.ensureReady”校验“salesoutbound.List”的业务前置条件或分支条件
	if err := s.ensureReady(false); err != nil {
		return nil, err
	}
	// 2. 调用“s.docs.List”生成并返回“salesoutbound.List”的业务处理结果
	return s.docs.List(ctx, shared.ActorScopeFromContext(ctx), status, limit)
}

func (s *Service) transition(
	ctx context.Context,
	documentID string,
	actorID string,
	fromStatus string,
	toStatus string,
	action string,
	mutate func(doc *entities.SalesOutbound),
) (*entities.SalesOutbound, error) {
	// 1. 调用“s.docs.GetByID”获取或更新“salesoutbound.transition”的业务数据
	doc, err := s.docs.GetByID(ctx, shared.ActorScopeFromContext(ctx), documentID)
	// 2. 在“salesoutbound.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“salesoutbound.transition”的业务前置条件或分支条件
	if doc == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“salesoutbound.transition”的业务前置条件或分支条件
	if doc.Status != fromStatus {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 在“salesoutbound.transition”中计算并保存业务中间结果
	doc.Status = toStatus
	// 6. 调用“mutate”校验“salesoutbound.transition”的业务前置条件或分支条件
	if mutate != nil {
		mutate(doc)
	}
	// 7. 调用“s.txManager.Exec”获取或更新“salesoutbound.transition”的业务数据
	err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		if err := claimStatus(txCtx, tx, doc.ID, fromStatus, toStatus); err != nil {
			return err
		}
		q := shared.NewTxQuerier(tx)
		if err := s.docs.Update(txCtx, q, doc); err != nil {
			return err
		}
		return shared.WriteAuditLog(txCtx, q, action, docType, doc.ID, doc.No, actorID, map[string]any{"status": doc.Status})
	})
	// 8. 在“salesoutbound.transition”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 返回“salesoutbound.transition”的业务处理结果
	return doc, nil
}

func claimStatus(ctx context.Context, tx repositories.Tx, id, fromStatus, toStatus string) error {
	result, err := tx.Exec(ctx, `UPDATE sales_outbounds SET status = $1 WHERE id = $2 AND status = $3`, toStatus, id, fromStatus)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return errors.New("INVALID_STATUS")
	}
	return nil
}

func (s *Service) ensureReady(requireMovements bool) error {
	// 1. 调用“errors.New”校验“salesoutbound.ensureReady”的业务前置条件或分支条件
	if s == nil || s.q == nil || s.txManager == nil || s.docs == nil {
		return errors.New("service unavailable")
	}
	// 2. 调用“errors.New”校验“salesoutbound.ensureReady”的业务前置条件或分支条件
	if requireMovements && s.movements == nil {
		return errors.New("service unavailable")
	}
	// 3. 返回“salesoutbound.ensureReady”的业务处理结果
	return nil
}

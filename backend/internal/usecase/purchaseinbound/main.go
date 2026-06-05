package purchaseinbound

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const docType = "PurchaseInbound"

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateDraft(ctx context.Context, p CreateDraftParams) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionCreatePurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.SupplierName) == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
	role := shared.ActorRoleFromContext(ctx)
	var settings *shared.AdminConsoleSettings
	if role != "" {
		loaded, err := shared.LoadAdminConsoleSettings(ctx, sqlitepersist.NewGormQuerier(s.db))
		if err != nil {
			return nil, err
		}
		settings = loaded
	}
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

	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	var doc *entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := sqlitepersist.NewGormTxQuerier(tx)
		scopedStore, err := shared.ResolveScopedStore(ctx, q)
		if err != nil {
			return err
		}
		warehouse, err := shared.EnsureWarehouseForStore(ctx, q, scopedStore)
		if err != nil {
			return err
		}
		supplier, err := shared.GetOrCreateSupplier(ctx, q, p.SupplierName)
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
			product, err := shared.ResolveProductForDocument(ctx, q, shared.ProductLookup{
				ProductID:         ln.ProductID,
				ProductCode:       ln.ProductCode,
				ProductName:       ln.ProductName,
				AllowCreateByName: true,
			})
			if err != nil {
				return err
			}
			unitPriceCents, err := shared.ResolveDocumentUnitPrice(settings, role, shared.PermissionEditPurchasePrice, ln.UnitPriceCents, product.DefaultPurchasePriceCents)
			if err != nil {
				return err
			}
			tax := shared.CalculateTaxSummary(ln.Qty, unitPriceCents, product.TaxMode, product.DefaultTaxRateBps)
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
		if err := tx.Create(doc).Error; err != nil {
			return err
		}
		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		doc.Lines = lines

		return shared.WriteAuditLog(ctx, q, "purchase_inbound.created", docType, doc.ID, doc.No, p.CreatedBy, map[string]any{
			"status":        doc.Status,
			"supplier_name": doc.SupplierName,
			"line_count":    len(lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Submit(ctx context.Context, documentID, actorID string) (*entities.PurchaseInbound, error) {
	if err := shared.EnsureContextAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), shared.PermissionSubmitPurchaseInbound, "owner", "admin", "buyer", "warehouse_clerk", "supply_chain_lead"); err != nil {
		return nil, err
	}
	return s.transition(ctx, documentID, actorID, shared.DocStatusDraft, shared.DocStatusPendingReview, "purchase_inbound.submitted", func(doc *entities.PurchaseInbound) {
		doc.SubmittedBy = actorID
		doc.SubmittedAt = time.Now().UTC()
	})
}

func (s *Service) Approve(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionReviewPurchaseInbound, "owner", "admin", "supply_chain_lead"); err != nil {
		return nil, err
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := sqlitepersist.NewGormTxQuerier(tx)
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
			return err
		}
		if doc.Status != shared.DocStatusPendingReview {
			return errors.New("INVALID_STATUS")
		}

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
		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}
		if err := shared.CreateLedgerIfAbsent(ctx, q, shared.CreateLedgerParams{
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
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}

		return shared.WriteAuditLog(ctx, q, "purchase_inbound.approved", docType, doc.ID, doc.No, actorID, map[string]any{
			"status":     doc.Status,
			"line_count": len(doc.Lines),
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Cancel(ctx context.Context, documentID, actorID, actorRole string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionCancelPurchaseInbound, "owner", "admin", "supply_chain_lead"); err != nil {
		return nil, err
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
			return err
		}
		if doc.Status == shared.DocStatusCompleted || doc.Status == shared.DocStatusCanceled {
			return errors.New("INVALID_STATUS")
		}
		doc.Status = shared.DocStatusCanceled
		doc.CanceledBy = actorID
		doc.CanceledAt = time.Now().UTC()
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "purchase_inbound.canceled", docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	if err := s.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
		if err.Error() == "FORBIDDEN" {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (s *Service) List(ctx context.Context, status string, limit int) ([]entities.PurchaseInbound, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	actor := shared.ActorScopeFromContext(ctx)
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		if len(actor.WarehouseIDs) == 0 {
			q = q.Where("1=0")
		} else {
			q = q.Where("warehouse_id IN ?", actor.WarehouseIDs)
		}
	}
	var docs []entities.PurchaseInbound
	if err := q.Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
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
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var doc entities.PurchaseInbound
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Lines").First(&doc, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("NOT_FOUND")
			}
			return err
		}
		if err := shared.EnsureWarehouseAllowed(shared.ActorScopeFromContext(ctx), doc.WarehouseID); err != nil {
			return err
		}
		if doc.Status != fromStatus {
			return errors.New("INVALID_STATUS")
		}
		doc.Status = toStatus
		if mutate != nil {
			mutate(&doc)
		}
		if err := tx.Save(&doc).Error; err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), action, docType, doc.ID, doc.No, actorID, map[string]any{
			"status": doc.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

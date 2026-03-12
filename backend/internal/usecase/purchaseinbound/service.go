package purchaseinbound

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultWarehouseName = "默认仓库"

	docStatusCompleted = "COMPLETED"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) CreateCompleted(ctx context.Context, p CreateCompletedParams) (*Result, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if strings.TrimSpace(p.SupplierName) == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	if len(p.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}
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

	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}

	var out *Result
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		warehouse, err := ensureDefaultWarehouse(tx)
		if err != nil {
			return err
		}
		supplier, err := getOrCreateSupplier(tx, strings.TrimSpace(p.SupplierName))
		if err != nil {
			return err
		}

		docID := uuid.NewString()
		docNo := generateDocNo("PI", occurredAt)
		now := time.Now().UTC()

		doc := &entities.PurchaseInbound{
			ID:          docID,
			No:          docNo,
			Status:      docStatusCompleted,
			SupplierID:  supplier.ID,
			WarehouseID: warehouse.ID,
			OccurredAt:  occurredAt,
			Remark:      strings.TrimSpace(p.Remark),
			CreatedBy:   p.CreatedBy,
			CreatedAt:   now,
			CompletedAt: now,
		}
		if err := tx.Create(doc).Error; err != nil {
			return err
		}

		lines := make([]entities.PurchaseInboundLine, 0, len(p.Lines))
		movements := make([]entities.StockMovement, 0, len(p.Lines))
		resultLines := make([]ResultLine, 0, len(p.Lines))

		for _, ln := range p.Lines {
			productName := strings.TrimSpace(ln.ProductName)
			product, err := getOrCreateProduct(tx, productName)
			if err != nil {
				return err
			}

			line := entities.PurchaseInboundLine{
				ID:                uuid.NewString(),
				PurchaseInboundID: docID,
				ProductID:         product.ID,
				Qty:               ln.Qty,
				UnitPriceCents:    ln.UnitPriceCents,
				CreatedAt:         now,
			}
			lines = append(lines, line)

			movements = append(movements, entities.StockMovement{
				ID:            uuid.NewString(),
				MovementType:  "INBOUND_PURCHASE",
				WarehouseID:   warehouse.ID,
				ProductID:     product.ID,
				QtyDelta:      ln.Qty,
				UnitCostCents: ln.UnitPriceCents,
				DocType:       "PurchaseInbound",
				DocID:         docID,
				DocNo:         docNo,
				OccurredAt:    occurredAt,
				CreatedBy:     p.CreatedBy,
				CreatedAt:     now,
			})

			resultLines = append(resultLines, ResultLine{
				ProductID:      product.ID,
				ProductName:    product.Name,
				Qty:            ln.Qty,
				UnitPriceCents: ln.UnitPriceCents,
			})
		}

		if err := tx.Create(&lines).Error; err != nil {
			return err
		}
		if err := tx.Create(&movements).Error; err != nil {
			return err
		}

		out = &Result{
			PurchaseInboundID: docID,
			No:                docNo,
			Status:            doc.Status,
			WarehouseID:       warehouse.ID,
			SupplierID:        supplier.ID,
			OccurredAt:        occurredAt,
			Lines:             resultLines,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func ensureDefaultWarehouse(tx *gorm.DB) (*entities.Warehouse, error) {
	var wh entities.Warehouse
	err := tx.First(&wh, "name = ?", defaultWarehouseName).Error
	if err == nil {
		return &wh, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	wh = entities.Warehouse{
		ID:        "wh_default",
		Status:    "active",
		Name:      defaultWarehouseName,
		CreatedAt: now,
	}
	if err := tx.Create(&wh).Error; err != nil {
		return nil, err
	}
	return &wh, nil
}

func getOrCreateSupplier(tx *gorm.DB, name string) (*entities.Supplier, error) {
	var s entities.Supplier
	err := tx.First(&s, "name = ?", name).Error
	if err == nil {
		return &s, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	s = entities.Supplier{ID: uuid.NewString(), Status: "active", Name: name, CreatedAt: now}
	if err := tx.Create(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func getOrCreateProduct(tx *gorm.DB, name string) (*entities.Product, error) {
	var p entities.Product
	err := tx.First(&p, "name = ?", name).Error
	if err == nil {
		return &p, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	p = entities.Product{ID: uuid.NewString(), Status: "active", Name: name, CreatedAt: now}
	if err := tx.Create(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func generateDocNo(prefix string, t time.Time) string {
	// Example: PI-20260312-A1B2
	id := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))
	suffix := id[:4]
	return fmt.Sprintf("%s-%s-%s", prefix, t.UTC().Format("20060102"), suffix)
}

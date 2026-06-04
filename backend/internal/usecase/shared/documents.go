package shared

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	DefaultWarehouseName = "默认仓库"

	DocStatusDraft         = "DRAFT"
	DocStatusPendingReview = "PENDING_REVIEW"
	DocStatusCompleted     = "COMPLETED"
	DocStatusCanceled      = "CANCELED"

	MovementInboundPurchase        = "INBOUND_PURCHASE"
	MovementOutboundSale           = "OUTBOUND_SALE"
	MovementOutboundPurchaseReturn = "OUTBOUND_PURCHASE_RETURN"
	MovementInboundSalesReturn     = "INBOUND_SALES_RETURN"
	MovementAdjustUp               = "ADJUST_UP"
	MovementAdjustDown             = "ADJUST_DOWN"
	MovementCountCorrection        = "COUNT_CORRECTION"
)

func GenerateDocNo(prefix string, t time.Time) string {
	id := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))
	return fmt.Sprintf("%s-%s-%s", prefix, t.UTC().Format("20060102"), id[:4])
}

func EnsureDefaultWarehouse(tx *gorm.DB) (*entities.Warehouse, error) {
	var wh entities.Warehouse
	err := tx.First(&wh, "name = ?", DefaultWarehouseName).Error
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
		Name:      DefaultWarehouseName,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.Create(&wh).Error; err != nil {
		return nil, err
	}
	return &wh, nil
}

func EnsureWarehouseByID(tx *gorm.DB, id, name string) (*entities.Warehouse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return EnsureDefaultWarehouse(tx)
	}

	var wh entities.Warehouse
	if err := tx.First(&wh, "id = ?", id).Error; err == nil {
		return &wh, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	label := strings.TrimSpace(name)
	if label == "" {
		label = id
	}
	now := time.Now().UTC()
	wh = entities.Warehouse{
		ID:        id,
		Status:    "active",
		Name:      label,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.Create(&wh).Error; err != nil {
		return nil, err
	}
	return &wh, nil
}

func EnsureWarehouseForStore(tx *gorm.DB, store *entities.Store) (*entities.Warehouse, error) {
	if store == nil {
		return EnsureDefaultWarehouse(tx)
	}
	name := strings.TrimSpace(store.Contact)
	if name == "" {
		name = store.ID
	}
	return EnsureWarehouseByID(tx, store.WarehouseID, name)
}

func GetOrCreateSupplier(tx *gorm.DB, name string) (*entities.Supplier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	var item entities.Supplier
	err := tx.First(&item, "name = ?", name).Error
	if err == nil {
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	item = entities.Supplier{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func GetOrCreateCustomer(tx *gorm.DB, name string) (*entities.Customer, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
	}
	var item entities.Customer
	err := tx.First(&item, "name = ?", name).Error
	if err == nil {
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	item = entities.Customer{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func GetOrCreateProduct(tx *gorm.DB, name string) (*entities.Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	var item entities.Product
	err := tx.First(&item, "name = ?", name).Error
	if err == nil {
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	item = entities.Product{
		ID:           uuid.NewString(),
		Status:       "active",
		Name:         name,
		CategoryName: "",
		TaxMode:      "EXCLUSIVE",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

type ProductLookup struct {
	ProductID        string
	ProductCode      string
	ProductName      string
	AllowCreateByName bool
}

func ResolveProductForDocument(tx *gorm.DB, lookup ProductLookup) (*entities.Product, error) {
	if tx == nil {
		return nil, errors.New("nil db")
	}
	productID := strings.TrimSpace(lookup.ProductID)
	productCode := strings.TrimSpace(lookup.ProductCode)
	productName := strings.TrimSpace(lookup.ProductName)
	if productID != "" {
		var item entities.Product
		if err := tx.First(&item, "id = ?", productID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("PRODUCT_NOT_FOUND")
			}
			return nil, err
		}
		return &item, nil
	}
	if productCode != "" {
		var item entities.Product
		if err := tx.First(&item, "sku_code = ? OR barcode = ?", productCode, productCode).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("PRODUCT_NOT_FOUND")
			}
			return nil, err
		}
		return &item, nil
	}
	if productName == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	if lookup.AllowCreateByName {
		return GetOrCreateProduct(tx, productName)
	}
	var item entities.Product
	if err := tx.First(&item, "name = ?", productName).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}
		return nil, err
	}
	return &item, nil
}

func ResolveProductByRepository(ctx context.Context, products repositories.Product, lookup ProductLookup) (*entities.Product, error) {
	if products == nil {
		return nil, errors.New("service unavailable")
	}
	productID := strings.TrimSpace(lookup.ProductID)
	productCode := strings.TrimSpace(lookup.ProductCode)
	productName := strings.TrimSpace(lookup.ProductName)
	if productID != "" {
		item, err := products.GetByID(ctx, productID)
		if err != nil {
			return nil, err
		}
		if item == nil {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}
		return item, nil
	}
	if productCode != "" {
		item, err := products.GetBySKUCode(ctx, productCode)
		if err != nil {
			return nil, err
		}
		if item == nil {
			item, err = products.GetByBarcode(ctx, productCode)
			if err != nil {
				return nil, err
			}
		}
		if item == nil {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}
		return item, nil
	}
	if productName == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	item, err := products.GetByName(ctx, productName)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("PRODUCT_NOT_FOUND")
	}
	return item, nil
}

func CurrentOnHand(tx *gorm.DB, warehouseID, productID string) (int64, error) {
	type row struct {
		Qty int64
	}
	var result row
	if err := tx.Model(&entities.StockMovement{}).
		Select("coalesce(sum(qty_delta), 0) as qty").
		Where("warehouse_id = ? AND product_id = ?", warehouseID, productID).
		Scan(&result).Error; err != nil {
		return 0, err
	}
	return result.Qty, nil
}

func CurrentInventoryMetrics(tx *gorm.DB, warehouseID, productID string) (int64, int64, int64, error) {
	type row struct {
		Qty            int64
		InventoryValue int64
	}
	var result row
	if err := tx.Model(&entities.StockMovement{}).
		Select("coalesce(sum(qty_delta), 0) as qty, coalesce(sum(qty_delta * unit_cost_cents), 0) as inventory_value").
		Where("warehouse_id = ? AND product_id = ?", warehouseID, productID).
		Scan(&result).Error; err != nil {
		return 0, 0, 0, err
	}
	avgCost := int64(0)
	if result.Qty > 0 {
		avgCost = roundDiv(result.InventoryValue, result.Qty)
	}
	return result.Qty, result.InventoryValue, avgCost, nil
}

type TaxSummary struct {
	TaxMode           string
	TaxRateBps        int
	LineSubtotalCents int64
	LineTaxCents      int64
	LineTotalCents    int64
}

func CalculateTaxSummary(qty, unitPriceCents int64, taxMode string, taxRateBps int) TaxSummary {
	lineTotal := qty * unitPriceCents
	mode := normalizeTaxMode(taxMode)
	if taxRateBps <= 0 {
		return TaxSummary{
			TaxMode:           mode,
			TaxRateBps:        0,
			LineSubtotalCents: lineTotal,
			LineTaxCents:      0,
			LineTotalCents:    lineTotal,
		}
	}
	if mode == "INCLUSIVE" {
		subtotal := roundDiv(lineTotal*10000, int64(10000+taxRateBps))
		return TaxSummary{
			TaxMode:           mode,
			TaxRateBps:        taxRateBps,
			LineSubtotalCents: subtotal,
			LineTaxCents:      lineTotal - subtotal,
			LineTotalCents:    lineTotal,
		}
	}
	tax := roundDiv(lineTotal*int64(taxRateBps), 10000)
	return TaxSummary{
		TaxMode:           mode,
		TaxRateBps:        taxRateBps,
		LineSubtotalCents: lineTotal,
		LineTaxCents:      tax,
		LineTotalCents:    lineTotal + tax,
	}
}

func NormalizeDueAt(occurredAt time.Time, paymentTermDays int) time.Time {
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	if paymentTermDays <= 0 {
		return occurredAt.UTC()
	}
	return occurredAt.UTC().AddDate(0, 0, paymentTermDays)
}

func normalizeTaxMode(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "INCLUSIVE") {
		return "INCLUSIVE"
	}
	return "EXCLUSIVE"
}

func roundDiv(numerator, denominator int64) int64 {
	if denominator == 0 {
		return 0
	}
	if numerator >= 0 {
		return (numerator + denominator/2) / denominator
	}
	return (numerator - denominator/2) / denominator
}

func WriteAuditLog(tx *gorm.DB, action, docType, docID, docNo, actorID string, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	log := &entities.AuditLog{
		ID:         uuid.NewString(),
		Action:     action,
		DocType:    docType,
		DocID:      docID,
		DocNo:      docNo,
		ActorID:    actorID,
		DetailJSON: string(raw),
		CreatedAt:  time.Now().UTC(),
	}
	return tx.Create(log).Error
}

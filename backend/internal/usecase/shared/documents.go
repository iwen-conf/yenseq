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

func EnsureDefaultWarehouse(ctx context.Context, q repositories.Querier) (*entities.Warehouse, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	var wh entities.Warehouse
	err := q.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE name = $1
	`, DefaultWarehouseName).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt)
	if err == nil {
		return &wh, nil
	}
	if !isNoRows(err) {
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
	if err := q.Exec(ctx, `
		INSERT INTO warehouses (id, status, name, remark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, wh.ID, wh.Status, wh.Name, wh.Remark, wh.CreatedAt, wh.UpdatedAt); err != nil {
		return nil, err
	}
	return &wh, nil
}

func EnsureWarehouseByID(ctx context.Context, q repositories.Querier, id, name string) (*entities.Warehouse, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return EnsureDefaultWarehouse(ctx, q)
	}

	var wh entities.Warehouse
	if err := q.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE id = $1
	`, id).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt); err == nil {
		return &wh, nil
	} else if !isNoRows(err) {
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
	if err := q.Exec(ctx, `
		INSERT INTO warehouses (id, status, name, remark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, wh.ID, wh.Status, wh.Name, wh.Remark, wh.CreatedAt, wh.UpdatedAt); err != nil {
		return nil, err
	}
	return &wh, nil
}

func EnsureWarehouseForStore(ctx context.Context, q repositories.Querier, store *entities.Store) (*entities.Warehouse, error) {
	if store == nil {
		return EnsureDefaultWarehouse(ctx, q)
	}
	name := strings.TrimSpace(store.Contact)
	if name == "" {
		name = store.ID
	}
	return EnsureWarehouseByID(ctx, q, store.WarehouseID, name)
}

func GetOrCreateSupplier(ctx context.Context, q repositories.Querier, name string) (*entities.Supplier, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	var item entities.Supplier
	err := q.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM suppliers
		WHERE name = $1
	`, name).Scan(
		&item.ID,
		&item.Status,
		&item.Name,
		&item.ContactName,
		&item.Phone,
		&item.Email,
		&item.Address,
		&item.TaxNo,
		&item.PaymentTermDays,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err == nil {
		return &item, nil
	}
	if !isNoRows(err) {
		return nil, err
	}

	item = entities.Supplier{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := q.Exec(ctx, `
		INSERT INTO suppliers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, item.ID, item.Status, item.Name, item.ContactName, item.Phone, item.Email, item.Address, item.TaxNo, item.PaymentTermDays, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func GetOrCreateCustomer(ctx context.Context, q repositories.Querier, name string) (*entities.Customer, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
	}
	var item entities.Customer
	err := q.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM customers
		WHERE name = $1
	`, name).Scan(
		&item.ID,
		&item.Status,
		&item.Name,
		&item.ContactName,
		&item.Phone,
		&item.Email,
		&item.Address,
		&item.TaxNo,
		&item.PaymentTermDays,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err == nil {
		return &item, nil
	}
	if !isNoRows(err) {
		return nil, err
	}

	item = entities.Customer{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := q.Exec(ctx, `
		INSERT INTO customers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, item.ID, item.Status, item.Name, item.ContactName, item.Phone, item.Email, item.Address, item.TaxNo, item.PaymentTermDays, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func GetOrCreateProduct(ctx context.Context, q repositories.Querier, name string) (*entities.Product, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	var item entities.Product
	err := q.QueryRow(ctx, `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
		WHERE name = $1
	`, name).Scan(
		&item.ID,
		&item.Status,
		&item.Name,
		&item.SKUCode,
		&item.Barcode,
		&item.CategoryID,
		&item.CategoryName,
		&item.UnitName,
		&item.DefaultPurchasePriceCents,
		&item.DefaultSalePriceCents,
		&item.DefaultTaxRateBps,
		&item.TaxMode,
		&item.LowStockThreshold,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err == nil {
		return &item, nil
	}
	if !isNoRows(err) {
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
	if err := q.Exec(ctx, `
		INSERT INTO products (
			id, status, name, sku_code, barcode, category_id, category_name, unit_name,
			default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
			tax_mode, low_stock_threshold, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, item.ID, item.Status, item.Name, item.SKUCode, item.Barcode, item.CategoryID, item.CategoryName, item.UnitName, item.DefaultPurchasePriceCents, item.DefaultSalePriceCents, item.DefaultTaxRateBps, item.TaxMode, item.LowStockThreshold, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

type ProductLookup struct {
	ProductID         string
	ProductCode       string
	ProductName       string
	AllowCreateByName bool
}

func ResolveProductForDocument(ctx context.Context, q repositories.Querier, lookup ProductLookup) (*entities.Product, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	productID := strings.TrimSpace(lookup.ProductID)
	productCode := strings.TrimSpace(lookup.ProductCode)
	productName := strings.TrimSpace(lookup.ProductName)
	if productID != "" {
		var item entities.Product
		if err := scanProduct(q.QueryRow(ctx, productSelectSQL()+` WHERE id = $1`, productID), &item); err != nil {
			if isNoRows(err) {
				return nil, errors.New("PRODUCT_NOT_FOUND")
			}
			return nil, err
		}
		return &item, nil
	}
	if productCode != "" {
		var item entities.Product
		if err := scanProduct(q.QueryRow(ctx, productSelectSQL()+` WHERE sku_code = $1 OR barcode = $1`, productCode), &item); err != nil {
			if isNoRows(err) {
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
		return GetOrCreateProduct(ctx, q, productName)
	}
	var item entities.Product
	if err := scanProduct(q.QueryRow(ctx, productSelectSQL()+` WHERE name = $1`, productName), &item); err != nil {
		if isNoRows(err) {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}
		return nil, err
	}
	return &item, nil
}

func productSelectSQL() string {
	return `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products`
}

func scanProduct(row repositories.Row, item *entities.Product) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.Status,
		&item.Name,
		&item.SKUCode,
		&item.Barcode,
		&item.CategoryID,
		&item.CategoryName,
		&item.UnitName,
		&item.DefaultPurchasePriceCents,
		&item.DefaultSalePriceCents,
		&item.DefaultTaxRateBps,
		&item.TaxMode,
		&item.LowStockThreshold,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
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

func CurrentOnHand(ctx context.Context, q repositories.Querier, warehouseID, productID string) (int64, error) {
	if q == nil {
		return 0, errors.New("nil db")
	}
	var qty int64
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(SUM(qty_delta), 0)
		FROM stock_movements
		WHERE warehouse_id = $1 AND product_id = $2
	`, warehouseID, productID).Scan(&qty); err != nil {
		return 0, err
	}
	return qty, nil
}

func CurrentInventoryMetrics(ctx context.Context, q repositories.Querier, warehouseID, productID string) (int64, int64, int64, error) {
	if q == nil {
		return 0, 0, 0, errors.New("nil db")
	}
	var qty, inventoryValue int64
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(SUM(qty_delta), 0), COALESCE(SUM(qty_delta * unit_cost_cents), 0)
		FROM stock_movements
		WHERE warehouse_id = $1 AND product_id = $2
	`, warehouseID, productID).Scan(&qty, &inventoryValue); err != nil {
		return 0, 0, 0, err
	}
	avgCost := int64(0)
	if qty > 0 {
		avgCost = roundDiv(inventoryValue, qty)
	}
	return qty, inventoryValue, avgCost, nil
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

func WriteAuditLog(ctx context.Context, q repositories.Querier, action, docType, docID, docNo, actorID string, detail any) error {
	if q == nil {
		return errors.New("nil db")
	}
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
	return q.Exec(ctx, `
		INSERT INTO audit_logs (id, action, doc_type, doc_id, doc_no, actor_id, detail_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, log.ID, log.Action, log.DocType, log.DocID, log.DocNo, log.ActorID, log.DetailJSON, log.CreatedAt)
}

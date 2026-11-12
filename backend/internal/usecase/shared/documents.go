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
	// 1. 调用“strings.ToUpper”获取或更新“shared.GenerateDocNo”的业务数据
	id := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))
	// 2. 调用“fmt.Sprintf”生成并返回“shared.GenerateDocNo”的业务处理结果
	return fmt.Sprintf("%s-%s-%s", prefix, t.UTC().Format("20060102"), id[:4])
}

func EnsureDefaultWarehouse(ctx context.Context, q repositories.Querier) (*entities.Warehouse, error) {
	// 1. 调用“errors.New”校验“shared.EnsureDefaultWarehouse”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 在“shared.EnsureDefaultWarehouse”中声明业务处理所需数据
	var wh entities.Warehouse
	// 3. 调用“Scan”获取或更新“shared.EnsureDefaultWarehouse”的业务数据
	err := q.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE name = $1
	`, DefaultWarehouseName).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt)
	// 4. 在“shared.EnsureDefaultWarehouse”中校验业务分支条件
	if err == nil {
		return &wh, nil
	}
	// 5. 调用“isNoRows”校验“shared.EnsureDefaultWarehouse”的业务前置条件或分支条件
	if !isNoRows(err) {
		return nil, err
	}

	// 6. 调用“UTC”获取或更新“shared.EnsureDefaultWarehouse”的业务数据
	now := time.Now().UTC()
	// 7. 在“shared.EnsureDefaultWarehouse”中计算并保存业务中间结果
	wh = entities.Warehouse{
		ID:        "wh_default",
		Status:    "active",
		Name:      DefaultWarehouseName,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 8. 调用“q.Exec”校验“shared.EnsureDefaultWarehouse”的业务前置条件或分支条件
	if err := q.Exec(ctx, `
		INSERT INTO warehouses (id, status, name, remark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING
	`, wh.ID, wh.Status, wh.Name, wh.Remark, wh.CreatedAt, wh.UpdatedAt); err != nil {
		return nil, err
	}
	if err := q.QueryRow(ctx, `SELECT id, status, name, remark, created_at, updated_at FROM warehouses WHERE name = $1`, DefaultWarehouseName).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt); err != nil {
		return nil, err
	}
	// 9. 返回“shared.EnsureDefaultWarehouse”的业务处理结果
	return &wh, nil
}

func EnsureWarehouseByID(ctx context.Context, q repositories.Querier, id, name string) (*entities.Warehouse, error) {
	// 1. 调用“errors.New”校验“shared.EnsureWarehouseByID”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.EnsureWarehouseByID”的业务数据
	id = strings.TrimSpace(id)
	// 3. 调用“EnsureDefaultWarehouse”校验“shared.EnsureWarehouseByID”的业务前置条件或分支条件
	if id == "" {
		return EnsureDefaultWarehouse(ctx, q)
	}

	// 4. 在“shared.EnsureWarehouseByID”中声明业务处理所需数据
	var wh entities.Warehouse
	// 5. 调用“Scan”校验“shared.EnsureWarehouseByID”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE id = $1
	`, id).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt); err == nil {
		return &wh, nil
	} else if !isNoRows(err) {
		return nil, err
	}

	// 6. 调用“strings.TrimSpace”获取或更新“shared.EnsureWarehouseByID”的业务数据
	label := strings.TrimSpace(name)
	// 7. 在“shared.EnsureWarehouseByID”中校验业务分支条件
	if label == "" {
		label = id
	}
	// 8. 调用“UTC”获取或更新“shared.EnsureWarehouseByID”的业务数据
	now := time.Now().UTC()
	// 9. 在“shared.EnsureWarehouseByID”中计算并保存业务中间结果
	wh = entities.Warehouse{
		ID:        id,
		Status:    "active",
		Name:      label,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 10. 调用“q.Exec”校验“shared.EnsureWarehouseByID”的业务前置条件或分支条件
	if err := q.Exec(ctx, `
		INSERT INTO warehouses (id, status, name, remark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING
	`, wh.ID, wh.Status, wh.Name, wh.Remark, wh.CreatedAt, wh.UpdatedAt); err != nil {
		return nil, err
	}
	if err := q.QueryRow(ctx, `SELECT id, status, name, remark, created_at, updated_at FROM warehouses WHERE id = $1`, id).Scan(&wh.ID, &wh.Status, &wh.Name, &wh.Remark, &wh.CreatedAt, &wh.UpdatedAt); err != nil {
		return nil, err
	}
	// 11. 返回“shared.EnsureWarehouseByID”的业务处理结果
	return &wh, nil
}

func EnsureWarehouseForStore(ctx context.Context, q repositories.Querier, store *entities.Store) (*entities.Warehouse, error) {
	// 1. 调用“EnsureDefaultWarehouse”校验“shared.EnsureWarehouseForStore”的业务前置条件或分支条件
	if store == nil {
		return EnsureDefaultWarehouse(ctx, q)
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.EnsureWarehouseForStore”的业务数据
	name := strings.TrimSpace(store.Contact)
	// 3. 在“shared.EnsureWarehouseForStore”中校验业务分支条件
	if name == "" {
		name = store.ID
	}
	// 4. 调用“EnsureWarehouseByID”生成并返回“shared.EnsureWarehouseForStore”的业务处理结果
	return EnsureWarehouseByID(ctx, q, store.WarehouseID, name)
}

func GetOrCreateSupplier(ctx context.Context, q repositories.Querier, name string) (*entities.Supplier, error) {
	// 1. 调用“errors.New”校验“shared.GetOrCreateSupplier”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.GetOrCreateSupplier”的业务数据
	name = strings.TrimSpace(name)
	// 3. 调用“errors.New”校验“shared.GetOrCreateSupplier”的业务前置条件或分支条件
	if name == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	// 4. 在“shared.GetOrCreateSupplier”中声明业务处理所需数据
	var item entities.Supplier
	// 5. 调用“Scan”获取或更新“shared.GetOrCreateSupplier”的业务数据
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
	// 6. 在“shared.GetOrCreateSupplier”中校验业务分支条件
	if err == nil {
		return &item, nil
	}
	// 7. 调用“isNoRows”校验“shared.GetOrCreateSupplier”的业务前置条件或分支条件
	if !isNoRows(err) {
		return nil, err
	}

	// 8. 调用“uuid.NewString”获取或更新“shared.GetOrCreateSupplier”的业务数据
	item = entities.Supplier{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	// 9. 调用“q.Exec”校验“shared.GetOrCreateSupplier”的业务前置条件或分支条件
	if err := q.Exec(ctx, `
		INSERT INTO suppliers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, item.ID, item.Status, item.Name, item.ContactName, item.Phone, item.Email, item.Address, item.TaxNo, item.PaymentTermDays, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	// 10. 返回“shared.GetOrCreateSupplier”的业务处理结果
	return &item, nil
}

func GetOrCreateCustomer(ctx context.Context, q repositories.Querier, name string) (*entities.Customer, error) {
	// 1. 调用“errors.New”校验“shared.GetOrCreateCustomer”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.GetOrCreateCustomer”的业务数据
	name = strings.TrimSpace(name)
	// 3. 调用“errors.New”校验“shared.GetOrCreateCustomer”的业务前置条件或分支条件
	if name == "" {
		return nil, errors.New("CUSTOMER_REQUIRED")
	}
	// 4. 在“shared.GetOrCreateCustomer”中声明业务处理所需数据
	var item entities.Customer
	// 5. 调用“Scan”获取或更新“shared.GetOrCreateCustomer”的业务数据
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
	// 6. 在“shared.GetOrCreateCustomer”中校验业务分支条件
	if err == nil {
		return &item, nil
	}
	// 7. 调用“isNoRows”校验“shared.GetOrCreateCustomer”的业务前置条件或分支条件
	if !isNoRows(err) {
		return nil, err
	}

	// 8. 调用“uuid.NewString”获取或更新“shared.GetOrCreateCustomer”的业务数据
	item = entities.Customer{
		ID:        uuid.NewString(),
		Status:    "active",
		Name:      name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	// 9. 调用“q.Exec”校验“shared.GetOrCreateCustomer”的业务前置条件或分支条件
	if err := q.Exec(ctx, `
		INSERT INTO customers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, item.ID, item.Status, item.Name, item.ContactName, item.Phone, item.Email, item.Address, item.TaxNo, item.PaymentTermDays, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	// 10. 返回“shared.GetOrCreateCustomer”的业务处理结果
	return &item, nil
}

func GetOrCreateProduct(ctx context.Context, q repositories.Querier, name string) (*entities.Product, error) {
	// 1. 调用“errors.New”校验“shared.GetOrCreateProduct”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.GetOrCreateProduct”的业务数据
	name = strings.TrimSpace(name)
	// 3. 调用“errors.New”校验“shared.GetOrCreateProduct”的业务前置条件或分支条件
	if name == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	// 4. 在“shared.GetOrCreateProduct”中声明业务处理所需数据
	var item entities.Product
	// 5. 调用“Scan”获取或更新“shared.GetOrCreateProduct”的业务数据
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
	// 6. 在“shared.GetOrCreateProduct”中校验业务分支条件
	if err == nil {
		return &item, nil
	}
	// 7. 调用“isNoRows”校验“shared.GetOrCreateProduct”的业务前置条件或分支条件
	if !isNoRows(err) {
		return nil, err
	}

	// 8. 调用“uuid.NewString”获取或更新“shared.GetOrCreateProduct”的业务数据
	item = entities.Product{
		ID:           uuid.NewString(),
		Status:       "active",
		Name:         name,
		CategoryName: "",
		TaxMode:      "EXCLUSIVE",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	// 9. 调用“q.Exec”校验“shared.GetOrCreateProduct”的业务前置条件或分支条件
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
	// 10. 返回“shared.GetOrCreateProduct”的业务处理结果
	return &item, nil
}

type ProductLookup struct {
	ProductID         string
	ProductCode       string
	ProductName       string
	AllowCreateByName bool
}

func ResolveProductForDocument(ctx context.Context, q repositories.Querier, lookup ProductLookup) (*entities.Product, error) {
	// 1. 调用“errors.New”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductForDocument”的业务数据
	productID := strings.TrimSpace(lookup.ProductID)
	// 3. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductForDocument”的业务数据
	productCode := strings.TrimSpace(lookup.ProductCode)
	// 4. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductForDocument”的业务数据
	productName := strings.TrimSpace(lookup.ProductName)
	// 5. 调用“scanProduct”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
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
	// 6. 调用“scanProduct”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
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
	// 7. 调用“errors.New”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
	if productName == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	// 8. 调用“GetOrCreateProduct”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
	if lookup.AllowCreateByName {
		return GetOrCreateProduct(ctx, q, productName)
	}
	// 9. 在“shared.ResolveProductForDocument”中声明业务处理所需数据
	var item entities.Product
	// 10. 调用“scanProduct”校验“shared.ResolveProductForDocument”的业务前置条件或分支条件
	if err := scanProduct(q.QueryRow(ctx, productSelectSQL()+` WHERE name = $1`, productName), &item); err != nil {
		if isNoRows(err) {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}
		return nil, err
	}
	// 11. 返回“shared.ResolveProductForDocument”的业务处理结果
	return &item, nil
}

func productSelectSQL() string {
	// 1. 返回“shared.productSelectSQL”的业务处理结果
	return `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products`
}

func scanProduct(row repositories.Row, item *entities.Product) error {
	// 1. 调用“errors.New”校验“shared.scanProduct”的业务前置条件或分支条件
	if row == nil {
		return errors.New("nil row")
	}
	// 2. 调用“row.Scan”生成并返回“shared.scanProduct”的业务处理结果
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
	// 1. 调用“errors.New”校验“shared.ResolveProductByRepository”的业务前置条件或分支条件
	if products == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductByRepository”的业务数据
	productID := strings.TrimSpace(lookup.ProductID)
	// 3. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductByRepository”的业务数据
	productCode := strings.TrimSpace(lookup.ProductCode)
	// 4. 调用“strings.TrimSpace”获取或更新“shared.ResolveProductByRepository”的业务数据
	productName := strings.TrimSpace(lookup.ProductName)
	// 5. 调用“products.GetByID”校验“shared.ResolveProductByRepository”的业务前置条件或分支条件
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
	// 6. 调用“products.GetBySKUCode”校验“shared.ResolveProductByRepository”的业务前置条件或分支条件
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
	// 7. 调用“errors.New”校验“shared.ResolveProductByRepository”的业务前置条件或分支条件
	if productName == "" {
		return nil, errors.New("PRODUCT_REQUIRED")
	}
	// 8. 调用“products.GetByName”获取或更新“shared.ResolveProductByRepository”的业务数据
	item, err := products.GetByName(ctx, productName)
	// 9. 在“shared.ResolveProductByRepository”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“errors.New”校验“shared.ResolveProductByRepository”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("PRODUCT_NOT_FOUND")
	}
	// 11. 返回“shared.ResolveProductByRepository”的业务处理结果
	return item, nil
}

func CurrentOnHand(ctx context.Context, q repositories.Querier, warehouseID, productID string) (int64, error) {
	// 1. 调用“errors.New”校验“shared.CurrentOnHand”的业务前置条件或分支条件
	if q == nil {
		return 0, errors.New("nil db")
	}
	// 2. 在“shared.CurrentOnHand”中声明业务处理所需数据
	var qty int64
	// 3. 调用“Scan”校验“shared.CurrentOnHand”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(SUM(qty_delta), 0)
		FROM stock_movements
		WHERE warehouse_id = $1 AND product_id = $2
	`, warehouseID, productID).Scan(&qty); err != nil {
		return 0, err
	}
	// 4. 返回“shared.CurrentOnHand”的业务处理结果
	return qty, nil
}

func CurrentInventoryMetrics(ctx context.Context, q repositories.Querier, warehouseID, productID string) (int64, int64, int64, error) {
	// 1. 调用“errors.New”校验“shared.CurrentInventoryMetrics”的业务前置条件或分支条件
	if q == nil {
		return 0, 0, 0, errors.New("nil db")
	}
	// 2. 在“shared.CurrentInventoryMetrics”中声明业务处理所需数据
	var qty, inventoryValue int64
	// 3. 调用“Scan”校验“shared.CurrentInventoryMetrics”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(SUM(qty_delta), 0), COALESCE(SUM(qty_delta * unit_cost_cents), 0)
		FROM stock_movements
		WHERE warehouse_id = $1 AND product_id = $2
	`, warehouseID, productID).Scan(&qty, &inventoryValue); err != nil {
		return 0, 0, 0, err
	}
	// 4. 调用“int64”获取或更新“shared.CurrentInventoryMetrics”的业务数据
	avgCost := int64(0)
	// 5. 调用“roundDiv”校验“shared.CurrentInventoryMetrics”的业务前置条件或分支条件
	if qty > 0 {
		avgCost = roundDiv(inventoryValue, qty)
	}
	// 6. 返回“shared.CurrentInventoryMetrics”的业务处理结果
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
	// 1. 在“shared.CalculateTaxSummary”中计算并保存业务中间结果
	lineTotal := qty * unitPriceCents
	// 2. 调用“normalizeTaxMode”获取或更新“shared.CalculateTaxSummary”的业务数据
	mode := normalizeTaxMode(taxMode)
	// 3. 在“shared.CalculateTaxSummary”中校验业务分支条件
	if taxRateBps <= 0 {
		return TaxSummary{
			TaxMode:           mode,
			TaxRateBps:        0,
			LineSubtotalCents: lineTotal,
			LineTaxCents:      0,
			LineTotalCents:    lineTotal,
		}
	}
	// 4. 调用“roundDiv”校验“shared.CalculateTaxSummary”的业务前置条件或分支条件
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
	// 5. 调用“roundDiv”获取或更新“shared.CalculateTaxSummary”的业务数据
	tax := roundDiv(lineTotal*int64(taxRateBps), 10000)
	// 6. 返回“shared.CalculateTaxSummary”的业务处理结果
	return TaxSummary{
		TaxMode:           mode,
		TaxRateBps:        taxRateBps,
		LineSubtotalCents: lineTotal,
		LineTaxCents:      tax,
		LineTotalCents:    lineTotal + tax,
	}
}

func NormalizeDueAt(occurredAt time.Time, paymentTermDays int) time.Time {
	// 1. 调用“occurredAt.IsZero”校验“shared.NormalizeDueAt”的业务前置条件或分支条件
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	// 2. 调用“occurredAt.UTC”校验“shared.NormalizeDueAt”的业务前置条件或分支条件
	if paymentTermDays <= 0 {
		return occurredAt.UTC()
	}
	// 3. 调用“AddDate”生成并返回“shared.NormalizeDueAt”的业务处理结果
	return occurredAt.UTC().AddDate(0, 0, paymentTermDays)
}

func normalizeTaxMode(raw string) string {
	// 1. 调用“strings.EqualFold”校验“shared.normalizeTaxMode”的业务前置条件或分支条件
	if strings.EqualFold(strings.TrimSpace(raw), "INCLUSIVE") {
		return "INCLUSIVE"
	}
	// 2. 返回“shared.normalizeTaxMode”的业务处理结果
	return "EXCLUSIVE"
}

func roundDiv(numerator, denominator int64) int64 {
	// 1. 在“shared.roundDiv”中校验业务分支条件
	if denominator == 0 {
		return 0
	}
	// 2. 在“shared.roundDiv”中校验业务分支条件
	if numerator >= 0 {
		return (numerator + denominator/2) / denominator
	}
	// 3. 返回“shared.roundDiv”的业务处理结果
	return (numerator - denominator/2) / denominator
}

func WriteAuditLog(ctx context.Context, q repositories.Querier, action, docType, docID, docNo, actorID string, detail any) error {
	// 1. 调用“errors.New”校验“shared.WriteAuditLog”的业务前置条件或分支条件
	if q == nil {
		return errors.New("nil db")
	}
	// 2. 调用“json.Marshal”获取或更新“shared.WriteAuditLog”的业务数据
	raw, err := json.Marshal(detail)
	// 3. 在“shared.WriteAuditLog”中校验业务分支条件
	if err != nil {
		return err
	}
	// 4. 调用“uuid.NewString”获取或更新“shared.WriteAuditLog”的业务数据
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
	// 5. 调用“q.Exec”生成并返回“shared.WriteAuditLog”的业务处理结果
	return q.Exec(ctx, `
		INSERT INTO audit_logs (id, action, doc_type, doc_id, doc_no, actor_id, detail_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, log.ID, log.Action, log.DocType, log.DocID, log.DocNo, log.ActorID, log.DetailJSON, log.CreatedAt)
}

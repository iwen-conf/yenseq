package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) repositories.Product {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Product, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
	`
	args := make([]any, 0, 2)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		query += ` WHERE name ILIKE $1 OR sku_code ILIKE $1 OR barcode ILIKE $1 OR category_name ILIKE $1`
		args = append(args, pattern)
		query += ` ORDER BY updated_at DESC, created_at DESC LIMIT $2`
		args = append(args, limit)
	} else {
		query += ` ORDER BY updated_at DESC, created_at DESC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.Product, 0)
	for rows.Next() {
		var item entities.Product
		if err := rows.Scan(&item.ID, &item.Status, &item.Name, &item.SKUCode, &item.Barcode, &item.CategoryID, &item.CategoryName, &item.UnitName, &item.DefaultPurchasePriceCents, &item.DefaultSalePriceCents, &item.DefaultTaxRateBps, &item.TaxMode, &item.LowStockThreshold, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (*entities.Product, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.Product
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
		WHERE id = $1
	`, id).Scan(&item.ID, &item.Status, &item.Name, &item.SKUCode, &item.Barcode, &item.CategoryID, &item.CategoryName, &item.UnitName, &item.DefaultPurchasePriceCents, &item.DefaultSalePriceCents, &item.DefaultTaxRateBps, &item.TaxMode, &item.LowStockThreshold, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) GetByName(ctx context.Context, name string) (*entities.Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var item entities.Product
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
		WHERE name = $1
	`, name).Scan(&item.ID, &item.Status, &item.Name, &item.SKUCode, &item.Barcode, &item.CategoryID, &item.CategoryName, &item.UnitName, &item.DefaultPurchasePriceCents, &item.DefaultSalePriceCents, &item.DefaultTaxRateBps, &item.TaxMode, &item.LowStockThreshold, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) GetBySKUCode(ctx context.Context, skuCode string) (*entities.Product, error) {
	skuCode = strings.TrimSpace(skuCode)
	if skuCode == "" {
		return nil, nil
	}
	var item entities.Product
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
		WHERE sku_code = $1
	`, skuCode).Scan(&item.ID, &item.Status, &item.Name, &item.SKUCode, &item.Barcode, &item.CategoryID, &item.CategoryName, &item.UnitName, &item.DefaultPurchasePriceCents, &item.DefaultSalePriceCents, &item.DefaultTaxRateBps, &item.TaxMode, &item.LowStockThreshold, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) GetByBarcode(ctx context.Context, barcode string) (*entities.Product, error) {
	barcode = strings.TrimSpace(barcode)
	if barcode == "" {
		return nil, nil
	}
	var item entities.Product
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, sku_code, barcode, category_id, category_name, unit_name,
		       default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
		       tax_mode, low_stock_threshold, created_at, updated_at
		FROM products
		WHERE barcode = $1
	`, barcode).Scan(&item.ID, &item.Status, &item.Name, &item.SKUCode, &item.Barcode, &item.CategoryID, &item.CategoryName, &item.UnitName, &item.DefaultPurchasePriceCents, &item.DefaultSalePriceCents, &item.DefaultTaxRateBps, &item.TaxMode, &item.LowStockThreshold, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) CountByCategoryID(ctx context.Context, categoryID string) (int64, error) {
	categoryID = strings.TrimSpace(categoryID)
	if categoryID == "" {
		return 0, nil
	}
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM products
		WHERE category_id = $1
	`, categoryID).Scan(&count)
	return count, err
}

func (r *ProductRepository) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT SUM(cnt) FROM (
			SELECT COUNT(*) AS cnt FROM purchase_inbound_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM purchase_return_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM sales_outbound_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM sales_return_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM stock_count_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM stock_adjust_lines WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM stock_movements WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM order_request_items WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM store_transfer_items WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM stock_damage_items WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM ad_hoc_purchase_items WHERE product_id = $1
			UNION ALL SELECT COUNT(*) FROM supplier_products WHERE product_id = $1
		) refs
	`, id).Scan(&count)
	return count, err
}

func (r *ProductRepository) Create(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := assignSKUIfNeeded(ctx, tx, p); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO products (
			id, status, name, sku_code, barcode, category_id, category_name, unit_name,
			default_purchase_price_cents, default_sale_price_cents, default_tax_rate_bps,
			tax_mode, low_stock_threshold, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, p.ID, p.Status, p.Name, p.SKUCode, p.Barcode, p.CategoryID, p.CategoryName, p.UnitName, p.DefaultPurchasePriceCents, p.DefaultSalePriceCents, p.DefaultTaxRateBps, p.TaxMode, p.LowStockThreshold, p.CreatedAt, p.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ProductRepository) Update(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	if p.ID == "" {
		return errors.New("missing id")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := assignSKUIfNeeded(ctx, tx, p); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE products
		SET status = $2,
		    name = $3,
		    sku_code = $4,
		    barcode = $5,
		    category_id = $6,
		    category_name = $7,
		    unit_name = $8,
		    default_purchase_price_cents = $9,
		    default_sale_price_cents = $10,
		    default_tax_rate_bps = $11,
		    tax_mode = $12,
		    low_stock_threshold = $13,
		    updated_at = $14
		WHERE id = $1
	`, p.ID, p.Status, p.Name, p.SKUCode, p.Barcode, p.CategoryID, p.CategoryName, p.UnitName, p.DefaultPurchasePriceCents, p.DefaultSalePriceCents, p.DefaultTaxRateBps, p.TaxMode, p.LowStockThreshold, p.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ProductRepository) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func assignSKUIfNeeded(ctx context.Context, tx pgx.Tx, p *entities.Product) error {
	if tx == nil || p == nil {
		return nil
	}
	if strings.TrimSpace(p.SKUCode) != "" || p.CategoryID == nil || strings.TrimSpace(*p.CategoryID) == "" {
		return nil
	}
	categoryID := strings.TrimSpace(*p.CategoryID)
	var leaf entities.ProductCategory
	if err := tx.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE id = $1
		FOR UPDATE
	`, categoryID).Scan(&leaf.ID, &leaf.ParentID, &leaf.Code, &leaf.Name, &leaf.Path, &leaf.Depth, &leaf.CodingPrefix, &leaf.SKUSequence, &leaf.SKUPadding, &leaf.SKUSeparator, &leaf.Status, &leaf.CreatedAt, &leaf.UpdatedAt); err != nil {
		if isNoRows(err) {
			return errors.New("CATEGORY_NOT_FOUND")
		}
		return err
	}

	lineage, err := loadProductCategoryLineage(ctx, tx, &leaf)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 5; attempt++ {
		nextSequence := leaf.SKUSequence + 1
		tag, err := tx.Exec(ctx, `
			UPDATE product_categories
			SET sku_sequence = $2
			WHERE id = $1 AND sku_sequence = $3
		`, leaf.ID, nextSequence, leaf.SKUSequence)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			p.SKUCode = renderSKUCode(lineage, nextSequence)
			return nil
		}
		if err := tx.QueryRow(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE id = $1
		`, categoryID).Scan(&leaf.ID, &leaf.ParentID, &leaf.Code, &leaf.Name, &leaf.Path, &leaf.Depth, &leaf.CodingPrefix, &leaf.SKUSequence, &leaf.SKUPadding, &leaf.SKUSeparator, &leaf.Status, &leaf.CreatedAt, &leaf.UpdatedAt); err != nil {
			if isNoRows(err) {
				return errors.New("CATEGORY_NOT_FOUND")
			}
			return err
		}
	}
	return errors.New("SKU_SEQUENCE_CONFLICT")
}

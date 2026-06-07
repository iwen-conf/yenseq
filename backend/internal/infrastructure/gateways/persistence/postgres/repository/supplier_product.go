package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SupplierProductRepository struct {
	pool *pgxpool.Pool
}

func NewSupplierProductRepository(pool *pgxpool.Pool) repositories.SupplierProduct {
	return &SupplierProductRepository{pool: pool}
}

func (r *SupplierProductRepository) ListBySupplier(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	if supplierID == "" {
		return []entities.SupplierProduct{}, nil
	}
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, supplierProductSelectSQL()+`
		WHERE supplier_id = $1
		ORDER BY is_primary DESC, updated_at DESC, created_at DESC
		LIMIT $2
	`, supplierID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.SupplierProduct, 0)
	for rows.Next() {
		var item entities.SupplierProduct
		if err := scanSupplierProduct(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SupplierProductRepository) GetByID(ctx context.Context, id string) (*entities.SupplierProduct, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.SupplierProduct
	if err := scanSupplierProduct(r.pool.QueryRow(ctx, supplierProductSelectSQL()+`
		WHERE id = $1
	`, id), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProductRepository) GetBySupplierAndProduct(ctx context.Context, supplierID, productID string) (*entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	productID = strings.TrimSpace(productID)
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	var item entities.SupplierProduct
	if err := scanSupplierProduct(r.pool.QueryRow(ctx, supplierProductSelectSQL()+`
		WHERE supplier_id = $1 AND product_id = $2
	`, supplierID, productID), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProductRepository) FindEffective(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	productID = strings.TrimSpace(productID)
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var item entities.SupplierProduct
	if err := scanSupplierProduct(r.pool.QueryRow(ctx, supplierProductSelectSQL()+`
		WHERE supplier_id = $1
		  AND product_id = $2
		  AND status = 'active'
		  AND (valid_from IS NULL OR valid_from <= $3)
		  AND (valid_to IS NULL OR valid_to >= $3)
		ORDER BY is_primary DESC, valid_from DESC, updated_at DESC
		LIMIT 1
	`, supplierID, productID, at), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProductRepository) Create(ctx context.Context, item *entities.SupplierProduct) error {
	if item == nil {
		return errors.New("nil supplier product")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO supplier_products (
			id, supplier_id, supplier_name, product_id, product_name, supplier_sku, status,
			is_primary, price_cents, tax_rate_bps, min_order_qty, lead_days,
			delivery_weekdays, cutoff_time, valid_from, valid_to, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`, item.ID, item.SupplierID, item.SupplierName, item.ProductID, item.ProductName, item.SupplierSKU, item.Status, item.IsPrimary, item.PriceCents, item.TaxRateBps, item.MinOrderQty, item.LeadDays, item.DeliveryWeekdays, item.CutoffTime, item.ValidFrom, item.ValidTo, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *SupplierProductRepository) Update(ctx context.Context, item *entities.SupplierProduct) error {
	if item == nil {
		return errors.New("nil supplier product")
	}
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("missing id")
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE supplier_products
		SET supplier_id = $2,
		    supplier_name = $3,
		    product_id = $4,
		    product_name = $5,
		    supplier_sku = $6,
		    status = $7,
		    is_primary = $8,
		    price_cents = $9,
		    tax_rate_bps = $10,
		    min_order_qty = $11,
		    lead_days = $12,
		    delivery_weekdays = $13,
		    cutoff_time = $14,
		    valid_from = $15,
		    valid_to = $16,
		    updated_at = $17
		WHERE id = $1
	`, item.ID, item.SupplierID, item.SupplierName, item.ProductID, item.ProductName, item.SupplierSKU, item.Status, item.IsPrimary, item.PriceCents, item.TaxRateBps, item.MinOrderQty, item.LeadDays, item.DeliveryWeekdays, item.CutoffTime, item.ValidFrom, item.ValidTo, item.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func (r *SupplierProductRepository) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM supplier_products WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *SupplierProductRepository) ClearPrimaryForProduct(ctx context.Context, productID, exceptID string) error {
	productID = strings.TrimSpace(productID)
	exceptID = strings.TrimSpace(exceptID)
	if productID == "" {
		return nil
	}
	args := []any{productID}
	query := `UPDATE supplier_products SET is_primary = FALSE WHERE product_id = $1 AND is_primary = TRUE`
	if exceptID != "" {
		args = append(args, exceptID)
		query += ` AND id <> $2`
	}
	_, err := r.pool.Exec(ctx, query, args...)
	return err
}

func supplierProductSelectSQL() string {
	return `
		SELECT id, supplier_id, supplier_name, product_id, product_name, supplier_sku, status,
		       is_primary, price_cents, tax_rate_bps, min_order_qty, lead_days,
		       delivery_weekdays, cutoff_time, valid_from, valid_to, created_at, updated_at
		FROM supplier_products
	`
}

func scanSupplierProduct(row repositories.Row, item *entities.SupplierProduct) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.SupplierID,
		&item.SupplierName,
		&item.ProductID,
		&item.ProductName,
		&item.SupplierSKU,
		&item.Status,
		&item.IsPrimary,
		&item.PriceCents,
		&item.TaxRateBps,
		&item.MinOrderQty,
		&item.LeadDays,
		&item.DeliveryWeekdays,
		&item.CutoffTime,
		&item.ValidFrom,
		&item.ValidTo,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

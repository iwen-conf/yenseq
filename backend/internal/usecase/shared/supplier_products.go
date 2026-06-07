package shared

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

func FindEffectiveSupplierProduct(ctx context.Context, q repositories.Querier, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error) {
	if q == nil {
		return nil, errors.New("nil db")
	}
	supplierID = strings.TrimSpace(supplierID)
	productID = strings.TrimSpace(productID)
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var item entities.SupplierProduct
	err := q.QueryRow(ctx, `
		SELECT id, supplier_id, supplier_name, product_id, product_name, supplier_sku, status,
		       is_primary, price_cents, tax_rate_bps, min_order_qty, lead_days,
		       delivery_weekdays, cutoff_time, valid_from, valid_to, created_at, updated_at
		FROM supplier_products
		WHERE supplier_id = $1
		  AND product_id = $2
		  AND status = 'active'
		  AND (valid_from IS NULL OR valid_from <= $3)
		  AND (valid_to IS NULL OR valid_to >= $3)
		ORDER BY is_primary DESC, valid_from DESC, updated_at DESC
		LIMIT 1
	`, supplierID, productID, at).Scan(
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
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

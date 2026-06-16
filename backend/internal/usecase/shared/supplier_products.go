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
	// 1. 调用“errors.New”校验“shared.FindEffectiveSupplierProduct”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.FindEffectiveSupplierProduct”的业务数据
	supplierID = strings.TrimSpace(supplierID)
	// 3. 调用“strings.TrimSpace”获取或更新“shared.FindEffectiveSupplierProduct”的业务数据
	productID = strings.TrimSpace(productID)
	// 4. 在“shared.FindEffectiveSupplierProduct”中校验业务分支条件
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	// 5. 调用“at.IsZero”校验“shared.FindEffectiveSupplierProduct”的业务前置条件或分支条件
	if at.IsZero() {
		at = time.Now().UTC()
	}
	// 6. 在“shared.FindEffectiveSupplierProduct”中声明业务处理所需数据
	var item entities.SupplierProduct
	// 7. 调用“Scan”获取或更新“shared.FindEffectiveSupplierProduct”的业务数据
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
	// 8. 调用“isNoRows”校验“shared.FindEffectiveSupplierProduct”的业务前置条件或分支条件
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// 9. 返回“shared.FindEffectiveSupplierProduct”的业务处理结果
	return &item, nil
}

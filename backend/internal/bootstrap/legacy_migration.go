package bootstrap

import (
	"context"

	"cloudpsi-backend/internal/domain/repositories"
)

const (
	legacyDefaultWarehouseID = "wh_default"
	legacyDefaultOrgID       = "org_legacy_default"
	legacyDefaultStoreID     = "store_legacy_default"
)

func BackfillLegacyData(ctx context.Context, q repositories.Querier) error {
	if q == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	steps := []func(context.Context, repositories.Querier) error{
		BackfillLegacyProductCategories,
		ensureLegacyDefaultStore,
		backfillLegacyDocumentFinancials,
		backfillLegacyDocumentScopes,
	}
	for _, step := range steps {
		if err := step(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func ensureLegacyDefaultStore(ctx context.Context, q repositories.Querier) error {
	nowExpr := "CURRENT_TIMESTAMP"
	if err := q.Exec(ctx, `
		INSERT INTO org_nodes (
			id, parent_id, kind, code, name, path, depth, status, created_at, updated_at
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, `+nowExpr+`, `+nowExpr+`
		WHERE EXISTS (SELECT 1 FROM warehouses WHERE id = $9)
		  AND NOT EXISTS (SELECT 1 FROM org_nodes WHERE id = $1)
	`, legacyDefaultOrgID, "org_company", "store", "legacy-default", "旧默认仓库", "/company/legacy-default", 1, "active", legacyDefaultWarehouseID); err != nil {
		return err
	}
	if err := q.Exec(ctx, `
		INSERT INTO stores (
			id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, `+nowExpr+`, `+nowExpr+`
		WHERE EXISTS (SELECT 1 FROM warehouses WHERE id = $3)
		  AND EXISTS (SELECT 1 FROM org_nodes WHERE id = $2)
		  AND NOT EXISTS (SELECT 1 FROM stores WHERE id = $1)
	`, legacyDefaultStoreID, legacyDefaultOrgID, legacyDefaultWarehouseID, "旧默认仓库", "", "Asia/Shanghai", "active"); err != nil {
		return err
	}
	return q.Exec(ctx, `
		INSERT INTO user_store_memberships (id, user_id, org_node_id, role, is_primary, created_at)
		SELECT 'usm_legacy_default_' || id, id, $1, role, $2, `+nowExpr+`
		FROM users
		WHERE trim(role) <> ''
		  AND role NOT IN ('owner', 'admin', 'product_lead', 'operations_lead', 'supply_chain_lead')
		  AND EXISTS (SELECT 1 FROM stores WHERE id = $3)
		  AND NOT EXISTS (
			SELECT 1
			FROM user_store_memberships usm
			WHERE usm.user_id = users.id
			  AND usm.org_node_id = $1
			  AND usm.role = users.role
		  )
	`, legacyDefaultOrgID, false, legacyDefaultStoreID)
}

func backfillLegacyDocumentFinancials(ctx context.Context, q repositories.Querier) error {
	steps := []func(context.Context, repositories.Querier) error{
		func(ctx context.Context, q repositories.Querier) error {
			return backfillPurchaseLikeFinancials(ctx, q, "purchase_inbounds", "purchase_inbound_lines", "purchase_inbound_id")
		},
		func(ctx context.Context, q repositories.Querier) error {
			return backfillPurchaseLikeFinancials(ctx, q, "purchase_returns", "purchase_return_lines", "purchase_return_id")
		},
		func(ctx context.Context, q repositories.Querier) error {
			return backfillSalesLikeFinancials(ctx, q, "sales_outbounds", "sales_outbound_lines", "sales_outbound_id", true)
		},
		func(ctx context.Context, q repositories.Querier) error {
			return backfillSalesLikeFinancials(ctx, q, "sales_returns", "sales_return_lines", "sales_return_id", false)
		},
		func(ctx context.Context, q repositories.Querier) error {
			return backfillDueAt(ctx, q, "settlement_ledgers")
		},
	}
	for _, step := range steps {
		if err := step(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func backfillPurchaseLikeFinancials(ctx context.Context, q repositories.Querier, table, lineTable, foreignKey string) error {
	if err := q.Exec(ctx, `
		UPDATE `+lineTable+`
		SET tax_mode = CASE WHEN tax_mode IS NULL OR trim(tax_mode) = '' THEN $1 ELSE tax_mode END,
		    tax_rate_bps = COALESCE(tax_rate_bps, 0),
		    line_subtotal_cents = CASE
		    	WHEN COALESCE(line_subtotal_cents, 0) = 0 THEN COALESCE(qty, 0) * COALESCE(unit_price_cents, 0)
		    	ELSE line_subtotal_cents
		    END,
		    line_tax_cents = COALESCE(line_tax_cents, 0)
	`, "EXCLUSIVE"); err != nil {
		return err
	}
	if err := q.Exec(ctx, `
		UPDATE `+lineTable+`
		SET line_total_cents = CASE
			WHEN COALESCE(line_total_cents, 0) = 0 THEN COALESCE(line_subtotal_cents, 0) + COALESCE(line_tax_cents, 0)
			ELSE line_total_cents
		END
	`); err != nil {
		return err
	}
	if err := backfillDocumentAmounts(ctx, q, table, lineTable, foreignKey); err != nil {
		return err
	}
	return backfillDueAt(ctx, q, table)
}

func backfillSalesLikeFinancials(ctx context.Context, q repositories.Querier, table, lineTable, foreignKey string, withGrossProfit bool) error {
	if err := q.Exec(ctx, `
		UPDATE `+lineTable+`
		SET unit_cost_cents = COALESCE(unit_cost_cents, 0),
		    tax_mode = CASE WHEN tax_mode IS NULL OR trim(tax_mode) = '' THEN $1 ELSE tax_mode END,
		    tax_rate_bps = COALESCE(tax_rate_bps, 0),
		    line_subtotal_cents = CASE
		    	WHEN COALESCE(line_subtotal_cents, 0) = 0 THEN COALESCE(qty, 0) * COALESCE(unit_price_cents, 0)
		    	ELSE line_subtotal_cents
		    END,
		    line_tax_cents = COALESCE(line_tax_cents, 0),
		    line_cost_cents = CASE
		    	WHEN COALESCE(line_cost_cents, 0) = 0 THEN COALESCE(qty, 0) * COALESCE(unit_cost_cents, 0)
		    	ELSE line_cost_cents
		    END
	`, "EXCLUSIVE"); err != nil {
		return err
	}
	if err := q.Exec(ctx, `
		UPDATE `+lineTable+`
		SET line_total_cents = CASE
			WHEN COALESCE(line_total_cents, 0) = 0 THEN COALESCE(line_subtotal_cents, 0) + COALESCE(line_tax_cents, 0)
			ELSE line_total_cents
		END
	`); err != nil {
		return err
	}
	if withGrossProfit {
		if err := q.Exec(ctx, `
			UPDATE `+lineTable+`
			SET line_gross_profit_cents = CASE
				WHEN COALESCE(line_gross_profit_cents, 0) = 0 THEN COALESCE(line_total_cents, 0) - COALESCE(line_cost_cents, 0)
				ELSE line_gross_profit_cents
			END
		`); err != nil {
			return err
		}
	}
	if err := backfillDocumentAmounts(ctx, q, table, lineTable, foreignKey); err != nil {
		return err
	}
	return backfillDueAt(ctx, q, table)
}

func backfillDocumentAmounts(ctx context.Context, q repositories.Querier, table, lineTable, foreignKey string) error {
	return q.Exec(ctx, `
		UPDATE `+table+`
		SET amount_excl_tax_cents = (
				SELECT COALESCE(SUM(line_subtotal_cents), 0)
				FROM `+lineTable+`
				WHERE `+lineTable+`.`+foreignKey+` = `+table+`.id
			),
		    amount_tax_cents = (
				SELECT COALESCE(SUM(line_tax_cents), 0)
				FROM `+lineTable+`
				WHERE `+lineTable+`.`+foreignKey+` = `+table+`.id
			),
		    amount_total_cents = (
				SELECT COALESCE(SUM(line_total_cents), 0)
				FROM `+lineTable+`
				WHERE `+lineTable+`.`+foreignKey+` = `+table+`.id
			)
		WHERE EXISTS (
			SELECT 1 FROM `+lineTable+` WHERE `+lineTable+`.`+foreignKey+` = `+table+`.id
		)
		  AND COALESCE(amount_total_cents, 0) = 0
	`)
}

func backfillDueAt(ctx context.Context, q repositories.Querier, table string) error {
	return q.Exec(ctx, `
		UPDATE `+table+`
		SET due_at = occurred_at
		WHERE `+zeroTimePredicate(q, "due_at")+`
		  AND occurred_at IS NOT NULL
	`)
}

func backfillLegacyDocumentScopes(ctx context.Context, q repositories.Querier) error {
	for _, spec := range []struct {
		table string
	}{
		{table: "purchase_inbounds"},
		{table: "purchase_returns"},
		{table: "sales_outbounds"},
		{table: "sales_returns"},
		{table: "stock_movements"},
	} {
		if err := q.Exec(ctx, `
			UPDATE `+spec.table+`
			SET store_id = (
					SELECT stores.id
					FROM stores
					WHERE stores.warehouse_id = `+spec.table+`.warehouse_id
					ORDER BY stores.id ASC
					LIMIT 1
				),
			    org_node_id = (
					SELECT stores.org_node_id
					FROM stores
					WHERE stores.warehouse_id = `+spec.table+`.warehouse_id
					ORDER BY stores.id ASC
					LIMIT 1
				)
			WHERE (store_id IS NULL OR trim(store_id) = '')
			  AND EXISTS (
				SELECT 1 FROM stores WHERE stores.warehouse_id = `+spec.table+`.warehouse_id
			  )
		`); err != nil {
			return err
		}
	}
	return nil
}

func zeroTimePredicate(q repositories.Querier, column string) string {
	if q != nil && q.Dialect() == repositories.DialectPostgres {
		return column + " IS NULL"
	}
	return "(" + column + " IS NULL OR CAST(" + column + " AS TEXT) = '' OR CAST(" + column + " AS TEXT) LIKE '0001-01-01%')"
}

package dashboard

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q            repositories.Querier
	adminConsole adminconsoleService.Contract
}

func New(q repositories.Querier, adminConsole adminconsoleService.Contract) Contract {
	// 1. 返回“dashboard.New”的业务处理结果
	return &Service{q: q, adminConsole: adminConsole}
}

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	// 1. 调用“s.Metrics”获取或更新“dashboard.Overview”的业务数据
	metrics, err := s.Metrics(ctx)
	// 2. 在“dashboard.Overview”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“s.HotProducts”获取或更新“dashboard.Overview”的业务数据
	hotProducts, err := s.HotProducts(ctx)
	// 4. 在“dashboard.Overview”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.RecentDocuments”获取或更新“dashboard.Overview”的业务数据
	recentDocuments, err := s.RecentDocuments(ctx)
	// 6. 在“dashboard.Overview”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 返回“dashboard.Overview”的业务处理结果
	return &Overview{
		Metrics:         metrics,
		HotProducts:     hotProducts,
		RecentDocuments: recentDocuments,
	}, nil
}

func (s *Service) Trends(ctx context.Context, days int) ([]TrendPoint, error) {
	// 1. 调用“errors.New”校验“dashboard.Trends”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("missing dashboard database")
	}
	// 2. 调用“AddDate”获取或更新“dashboard.Trends”的业务数据
	start := time.Now().UTC().AddDate(0, 0, -(days - 1))
	// 3. 调用“make”获取或更新“dashboard.Trends”的业务数据
	points := make(map[string]*TrendPoint, days)
	// 4. 调用“start.AddDate”遍历并处理“dashboard.Trends”的业务数据
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		points[key] = &TrendPoint{Date: key}
	}
	actor := shared.ActorScopeFromContext(ctx)

	// 5. 调用“s.queryTrendRows”获取或更新“dashboard.Trends”的业务数据
	purchaseArgs := newDashboardSQLArgs("COMPLETED", start)
	purchaseRows, err := s.queryTrendRows(ctx, fmt.Sprintf(`
		SELECT %s AS date,
		       COALESCE(SUM(
		       	CASE
		       		WHEN pi.amount_total_cents > 0 THEN pi.amount_total_cents
		       		ELSE (
		       			SELECT COALESCE(SUM(pil.qty * pil.unit_price_cents), 0)
		       			FROM purchase_inbound_lines pil
		       			WHERE pil.purchase_inbound_id = pi.id
		)
	END
		       ), 0) AS amount,
		       COUNT(*) AS doc_count,
		       0 AS profit
		FROM purchase_inbounds pi
		WHERE pi.status = $1 AND pi.occurred_at >= $2
		  %s
		GROUP BY 1
		ORDER BY 1
	`, s.dateExpression("pi.occurred_at"), purchaseArgs.warehouseCondition(actor, "pi.warehouse_id")), purchaseArgs.values...)
	// 6. 在“dashboard.Trends”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 在“dashboard.Trends”中遍历业务数据并逐项处理
	for _, item := range purchaseRows {
		if point := points[item.Date]; point != nil {
			point.PurchaseAmountCents = item.Amount
			point.PurchaseDocCount = item.DocCount
		}
	}
	// 8. 调用“s.queryTrendRows”获取或更新“dashboard.Trends”的业务数据
	purchaseReturnArgs := newDashboardSQLArgs("COMPLETED", start)
	purchaseReturnRows, err := s.queryTrendRows(ctx, fmt.Sprintf(`
		SELECT %s AS date,
		       COALESCE(SUM(pr.amount_total_cents), 0) AS amount,
		       COUNT(*) AS doc_count,
		       0 AS profit
		FROM purchase_returns pr
		WHERE pr.status = $1 AND pr.occurred_at >= $2
		  %s
		GROUP BY 1
		ORDER BY 1
	`, s.dateExpression("pr.occurred_at"), purchaseReturnArgs.warehouseCondition(actor, "pr.warehouse_id")), purchaseReturnArgs.values...)
	// 9. 在“dashboard.Trends”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 在“dashboard.Trends”中遍历业务数据并逐项处理
	for _, item := range purchaseReturnRows {
		if point := points[item.Date]; point != nil {
			point.PurchaseAmountCents -= item.Amount
		}
	}

	// 11. 调用“s.queryTrendRows”获取或更新“dashboard.Trends”的业务数据
	salesArgs := newDashboardSQLArgs("COMPLETED", start)
	salesRows, err := s.queryTrendRows(ctx, fmt.Sprintf(`
		SELECT %s AS date,
		       COALESCE(SUM(
		       	CASE
		       		WHEN so.amount_total_cents > 0 THEN so.amount_total_cents
		       		ELSE (
		       			SELECT COALESCE(SUM(sol.qty * sol.unit_price_cents), 0)
		       			FROM sales_outbound_lines sol
		       			WHERE sol.sales_outbound_id = so.id
		       		)
		       	END
		       ), 0) AS amount,
		       COUNT(*) AS doc_count,
		       COALESCE(SUM(COALESCE(sol.line_gross_profit_cents, sol.line_subtotal_cents - sol.line_cost_cents)), 0) AS profit
		FROM sales_outbounds so
		JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
		WHERE so.status = $1 AND so.occurred_at >= $2
		  %s
		GROUP BY 1
		ORDER BY 1
	`, s.dateExpression("so.occurred_at"), salesArgs.warehouseCondition(actor, "so.warehouse_id")), salesArgs.values...)
	// 12. 在“dashboard.Trends”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 13. 在“dashboard.Trends”中遍历业务数据并逐项处理
	for _, item := range salesRows {
		if point := points[item.Date]; point != nil {
			point.SalesAmountCents = item.Amount
			point.SalesDocCount = item.DocCount
			point.GrossProfitCents = item.Profit
		}
	}
	// 14. 调用“s.queryTrendRows”获取或更新“dashboard.Trends”的业务数据
	salesReturnArgs := newDashboardSQLArgs("COMPLETED", start)
	salesReturnRows, err := s.queryTrendRows(ctx, fmt.Sprintf(`
		SELECT %s AS date,
		       COALESCE(SUM(sr.amount_total_cents), 0) AS amount,
		       COUNT(*) AS doc_count,
		       COALESCE(SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0)), 0) AS profit
		FROM sales_returns sr
		JOIN sales_return_lines srl ON srl.sales_return_id = sr.id
		WHERE sr.status = $1 AND sr.occurred_at >= $2
		  %s
		GROUP BY 1
		ORDER BY 1
	`, s.dateExpression("sr.occurred_at"), salesReturnArgs.warehouseCondition(actor, "sr.warehouse_id")), salesReturnArgs.values...)
	// 15. 在“dashboard.Trends”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 16. 在“dashboard.Trends”中遍历业务数据并逐项处理
	for _, item := range salesReturnRows {
		if point := points[item.Date]; point != nil {
			point.SalesAmountCents -= item.Amount
			point.GrossProfitCents -= item.Profit
		}
	}

	// 17. 调用“make”获取或更新“dashboard.Trends”的业务数据
	result := make([]TrendPoint, 0, days)
	// 18. 调用“Format”遍历并处理“dashboard.Trends”的业务数据
	for i := 0; i < days; i++ {
		key := start.AddDate(0, 0, i).Format("2006-01-02")
		if point := points[key]; point != nil {
			result = append(result, *point)
		}
	}
	// 19. 返回“dashboard.Trends”的业务处理结果
	return result, nil
}

func (s *Service) Metrics(ctx context.Context) (*Metrics, error) {
	if s == nil || s.q == nil {
		return nil, errors.New("missing dashboard database")
	}
	var metrics Metrics
	windowStart := time.Now().UTC().AddDate(0, 0, -30)
	actor := shared.ActorScopeFromContext(ctx)
	args := newDashboardSQLArgs(windowStart, windowStart, windowStart, windowStart, windowStart, windowStart)

	err := s.q.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT id FROM purchase_inbounds WHERE status = 'PENDING_REVIEW' %s
					UNION ALL
					SELECT id FROM purchase_returns WHERE status = 'PENDING_REVIEW' %s
					UNION ALL
					SELECT id FROM sales_outbounds WHERE status = 'PENDING_REVIEW' %s
					UNION ALL
					SELECT id FROM sales_returns WHERE status = 'PENDING_REVIEW' %s
					UNION ALL
					SELECT id FROM stock_counts WHERE status = 'PENDING_REVIEW' %s
					UNION ALL
					SELECT id FROM stock_adjusts WHERE status = 'PENDING_REVIEW' %s
				) AS pending_review_docs
			) AS pending_review_count,
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT id FROM purchase_inbounds WHERE status = 'COMPLETED' %s
					UNION ALL
					SELECT id FROM purchase_returns WHERE status = 'COMPLETED' %s
					UNION ALL
					SELECT id FROM sales_outbounds WHERE status = 'COMPLETED' %s
					UNION ALL
					SELECT id FROM sales_returns WHERE status = 'COMPLETED' %s
					UNION ALL
					SELECT id FROM stock_counts WHERE status = 'COMPLETED' %s
					UNION ALL
					SELECT id FROM stock_adjusts WHERE status = 'COMPLETED' %s
				) AS completed_docs
			) AS completed_document_count,
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT product_id
					FROM stock_movements
					WHERE 1 = 1 %s
					GROUP BY product_id
					HAVING COALESCE(SUM(qty_delta), 0) <> 0
				) AS stocked_products
			) AS inventory_sku_count,
			(
				SELECT COALESCE(SUM(on_hand_qty), 0) FROM (
					SELECT COALESCE(SUM(qty_delta), 0) AS on_hand_qty
					FROM stock_movements
					WHERE 1 = 1 %s
					GROUP BY product_id
					HAVING COALESCE(SUM(qty_delta), 0) <> 0
				) AS inventory_totals
			) AS inventory_qty_total,
			(
				SELECT COALESCE(SUM(
					CASE
						WHEN pi.amount_total_cents > 0 THEN pi.amount_total_cents
						ELSE (
							SELECT COALESCE(SUM(pil.qty * pil.unit_price_cents), 0)
							FROM purchase_inbound_lines pil
							WHERE pil.purchase_inbound_id = pi.id
						)
					END
				), 0)
				FROM purchase_inbounds pi
				WHERE pi.status = 'COMPLETED' AND pi.occurred_at >= $1
				  %s
			) - (
				SELECT COALESCE(SUM(pr.amount_total_cents), 0)
				FROM purchase_returns pr
				WHERE pr.status = 'COMPLETED' AND pr.occurred_at >= $2
				  %s
			) AS purchase_amount_30d_cents,
			(
				SELECT COALESCE(SUM(
					CASE
						WHEN so.amount_total_cents > 0 THEN so.amount_total_cents
						ELSE (
							SELECT COALESCE(SUM(sol.qty * sol.unit_price_cents), 0)
							FROM sales_outbound_lines sol
							WHERE sol.sales_outbound_id = so.id
						)
					END
				), 0)
				FROM sales_outbounds so
				WHERE so.status = 'COMPLETED' AND so.occurred_at >= $3
				  %s
			) - (
				SELECT COALESCE(SUM(sr.amount_total_cents), 0)
				FROM sales_returns sr
				WHERE sr.status = 'COMPLETED' AND sr.occurred_at >= $4
				  %s
			) AS sales_amount_30d_cents,
			(
				SELECT COALESCE(SUM(COALESCE(sol.line_gross_profit_cents, sol.line_subtotal_cents - sol.line_cost_cents)), 0)
				FROM sales_outbounds so
				JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
				WHERE so.status = 'COMPLETED' AND so.occurred_at >= $5
				  %s
			) - (
				SELECT COALESCE(SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0)), 0)
				FROM sales_returns sr
				JOIN sales_return_lines srl ON srl.sales_return_id = sr.id
				WHERE sr.status = 'COMPLETED' AND sr.occurred_at >= $6
				  %s
			) AS gross_profit_30d_cents,
			(
				SELECT COALESCE(SUM(amount_outstanding_cents), 0)
				FROM settlement_ledgers
				WHERE direction = 'RECEIVABLE'
				  %s
			) AS receivable_outstanding_cents,
			(
				SELECT COALESCE(SUM(amount_outstanding_cents), 0)
				FROM settlement_ledgers
				WHERE direction = 'PAYABLE'
				  %s
			) AS payable_outstanding_cents,
			(
				SELECT COALESCE(COUNT(*), 0)
				FROM products p
				LEFT JOIN (
					SELECT product_id, COALESCE(SUM(qty_delta), 0) AS on_hand_qty
					FROM stock_movements
					WHERE 1 = 1 %s
					GROUP BY product_id
				) inventory ON inventory.product_id = p.id
				WHERE p.low_stock_threshold > 0
				  AND COALESCE(inventory.on_hand_qty, 0) <= p.low_stock_threshold
			) AS low_stock_count
	`,
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "pi.warehouse_id"),
		args.warehouseCondition(actor, "pr.warehouse_id"),
		args.warehouseCondition(actor, "so.warehouse_id"),
		args.warehouseCondition(actor, "sr.warehouse_id"),
		args.warehouseCondition(actor, "so.warehouse_id"),
		args.warehouseCondition(actor, "sr.warehouse_id"),
		args.settlementCondition(actor, "settlement_ledgers"),
		args.settlementCondition(actor, "settlement_ledgers"),
		args.warehouseCondition(actor, "warehouse_id"),
	), args.values...).Scan(
		&metrics.PendingReviewCount,
		&metrics.CompletedDocumentCount,
		&metrics.InventorySKUCount,
		&metrics.InventoryQtyTotal,
		&metrics.PurchaseAmount30dCents,
		&metrics.SalesAmount30dCents,
		&metrics.GrossProfit30dCents,
		&metrics.ReceivableOutstandingCents,
		&metrics.PayableOutstandingCents,
		&metrics.LowStockCount,
	)
	if err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (s *Service) HotProducts(ctx context.Context) ([]HotProduct, error) {
	// 1. 调用“errors.New”校验“dashboard.HotProducts”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("missing dashboard database")
	}
	actor := shared.ActorScopeFromContext(ctx)
	args := newDashboardSQLArgs()
	// 2. 调用“s.q.Query”获取或更新“dashboard.HotProducts”的业务数据
	rows, err := s.q.Query(ctx, fmt.Sprintf(`
		SELECT
			sol.product_id,
			sol.product_name,
			COALESCE(SUM(sol.qty), 0) - COALESCE((
				SELECT SUM(srl.qty)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
				  %s
			), 0) AS sold_qty,
			COALESCE(SUM(CASE WHEN sol.line_total_cents > 0 THEN sol.line_total_cents ELSE sol.qty * sol.unit_price_cents END), 0) - COALESCE((
				SELECT SUM(srl.line_total_cents)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
				  %s
			), 0) AS sales_amount_cents,
			COALESCE(SUM(COALESCE(sol.line_gross_profit_cents, sol.line_subtotal_cents - sol.line_cost_cents)), 0) - COALESCE((
				SELECT SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0))
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
				  %s
			), 0) AS gross_profit_cents
		FROM sales_outbounds so
		JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
		WHERE so.status = 'COMPLETED'
		  %s
		GROUP BY sol.product_id, sol.product_name
		ORDER BY sold_qty DESC, sales_amount_cents DESC, sol.product_name ASC
		LIMIT 5
	`,
		args.warehouseCondition(actor, "sr.warehouse_id"),
		args.warehouseCondition(actor, "sr.warehouse_id"),
		args.warehouseCondition(actor, "sr.warehouse_id"),
		args.warehouseCondition(actor, "so.warehouse_id"),
	), args.values...)
	// 3. 在“dashboard.HotProducts”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“rows.Close”获取或更新“dashboard.HotProducts”的业务数据
	defer rows.Close()

	// 5. 调用“make”获取或更新“dashboard.HotProducts”的业务数据
	items := make([]HotProduct, 0)
	// 6. 调用“rows.Next”遍历并处理“dashboard.HotProducts”的业务数据
	for rows.Next() {
		var item HotProduct
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.SoldQty, &item.SalesAmountCents, &item.GrossProfitCents); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 7. 调用“rows.Err”校验“dashboard.HotProducts”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 8. 返回“dashboard.HotProducts”的业务处理结果
	return items, nil
}

func (s *Service) RecentDocuments(ctx context.Context) ([]RecentDocument, error) {
	// 1. 调用“errors.New”校验“dashboard.RecentDocuments”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("missing dashboard database")
	}
	actor := shared.ActorScopeFromContext(ctx)
	args := newDashboardSQLArgs()
	// 2. 调用“s.q.Query”获取或更新“dashboard.RecentDocuments”的业务数据
	rows, err := s.q.Query(ctx, fmt.Sprintf(`
		SELECT doc_type, doc_id, doc_no, status, counterparty_name, occurred_at
		FROM (
			SELECT 'purchase_inbound' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_inbounds
			WHERE 1 = 1 %s
			UNION ALL
			SELECT 'purchase_return' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_returns
			WHERE 1 = 1 %s
			UNION ALL
			SELECT 'sales_outbound' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_outbounds
			WHERE 1 = 1 %s
			UNION ALL
			SELECT 'sales_return' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_returns
			WHERE 1 = 1 %s
			UNION ALL
			SELECT 'stock_count' AS doc_type, id AS doc_id, no AS doc_no, status, warehouse_name AS counterparty_name, occurred_at
			FROM stock_counts
			WHERE 1 = 1 %s
			UNION ALL
			SELECT 'stock_adjust' AS doc_type, id AS doc_id, no AS doc_no, status, reason AS counterparty_name, occurred_at
			FROM stock_adjusts
			WHERE 1 = 1 %s
		) docs
		ORDER BY occurred_at DESC
		LIMIT 8
	`,
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
		args.warehouseCondition(actor, "warehouse_id"),
	), args.values...)
	// 3. 在“dashboard.RecentDocuments”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“rows.Close”获取或更新“dashboard.RecentDocuments”的业务数据
	defer rows.Close()

	// 5. 调用“make”获取或更新“dashboard.RecentDocuments”的业务数据
	items := make([]RecentDocument, 0)
	// 6. 调用“rows.Next”遍历并处理“dashboard.RecentDocuments”的业务数据
	for rows.Next() {
		var item RecentDocument
		if err := rows.Scan(&item.DocType, &item.DocID, &item.DocNo, &item.Status, &item.CounterpartyName, &item.OccurredAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 7. 调用“rows.Err”校验“dashboard.RecentDocuments”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 8. 返回“dashboard.RecentDocuments”的业务处理结果
	return items, nil
}

func (s *Service) Alerts(ctx context.Context, limit int) ([]Alert, error) {
	// 1. 调用“errors.New”校验“dashboard.Alerts”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("missing dashboard database")
	}
	// 2. 调用“errors.New”校验“dashboard.Alerts”的业务前置条件或分支条件
	if s.adminConsole == nil {
		return nil, errors.New("missing admin console service")
	}
	actor := shared.ActorScopeFromContext(ctx)
	// 3. 调用“make”获取或更新“dashboard.Alerts”的业务数据
	alerts := make([]Alert, 0, limit)
	// 4. 调用“s.adminConsole.Get”获取或更新“dashboard.Alerts”的业务数据
	settings, err := s.adminConsole.Get(ctx)
	// 5. 在“dashboard.Alerts”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 6. 在“dashboard.Alerts”中声明业务处理所需数据
	type lowStockRow struct {
		ProductID         string
		ProductName       string
		OnHandQty         int64
		LowStockThreshold int64
		UpdatedAt         time.Time
	}
	// 7. 调用“s.q.Query”校验“dashboard.Alerts”的业务前置条件或分支条件
	if settings.Alerts.LowStockEnabled {
		lowStockArgs := newDashboardSQLArgs(limit)
		rows, err := s.q.Query(ctx, fmt.Sprintf(`
		SELECT
			p.id AS product_id,
			p.name AS product_name,
			COALESCE(inventory.on_hand_qty, 0) AS on_hand_qty,
			p.low_stock_threshold,
			p.updated_at
		FROM products p
		LEFT JOIN (
			SELECT product_id, COALESCE(SUM(qty_delta), 0) AS on_hand_qty
			FROM stock_movements
			WHERE 1 = 1 %s
			GROUP BY product_id
		) inventory ON inventory.product_id = p.id
		WHERE p.low_stock_threshold > 0
		  AND COALESCE(inventory.on_hand_qty, 0) <= p.low_stock_threshold
		ORDER BY (p.low_stock_threshold - COALESCE(inventory.on_hand_qty, 0)) DESC, p.name ASC
		LIMIT $1
		`, lowStockArgs.warehouseCondition(actor, "warehouse_id")), lowStockArgs.values...)
		if err != nil {
			return nil, err
		}
		lowStock := make([]lowStockRow, 0)
		for rows.Next() {
			var item lowStockRow
			if err := rows.Scan(&item.ProductID, &item.ProductName, &item.OnHandQty, &item.LowStockThreshold, &item.UpdatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			lowStock = append(lowStock, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, item := range lowStock {
			alerts = append(alerts, Alert{
				Type:       "LOW_STOCK",
				Severity:   "warning",
				Title:      fmt.Sprintf("%s 库存偏低", item.ProductName),
				Message:    fmt.Sprintf("当前库存 %d，预警线 %d。", item.OnHandQty, item.LowStockThreshold),
				EntityType: "Product",
				EntityID:   item.ProductID,
				OccurredAt: item.UpdatedAt,
			})
		}
	}

	// 8. 在“dashboard.Alerts”中声明业务处理所需数据
	type pendingRow struct {
		DocType          string
		DocID            string
		DocNo            string
		CounterpartyName string
		OccurredAt       time.Time
	}
	// 9. 在“dashboard.Alerts”中声明业务处理所需数据
	var pending []pendingRow
	// 10. 调用“len”获取或更新“dashboard.Alerts”的业务数据
	remaining := limit - len(alerts)
	// 11. 调用“s.q.Query”校验“dashboard.Alerts”的业务前置条件或分支条件
	if remaining > 0 && settings.Alerts.SettlementOverdueEnabled {
		type overdueRow struct {
			ID               string
			SourceDocNo      string
			CounterpartyName string
			DueAt            time.Time
		}
		graceDays := settings.Alerts.SettlementOverdueGraceDays
		overdueArgs := newDashboardSQLArgs(time.Now().UTC().AddDate(0, 0, -graceDays), remaining)
		rows, err := s.q.Query(ctx, fmt.Sprintf(`
			SELECT id, source_doc_no, counterparty_name, due_at
			FROM settlement_ledgers
			WHERE amount_outstanding_cents > 0 AND due_at < $1
			  %s
			ORDER BY due_at ASC
			LIMIT $2
		`, overdueArgs.settlementCondition(actor, "settlement_ledgers")), overdueArgs.values...)
		if err != nil {
			return nil, err
		}
		overdue := make([]overdueRow, 0)
		for rows.Next() {
			var item overdueRow
			if err := rows.Scan(&item.ID, &item.SourceDocNo, &item.CounterpartyName, &item.DueAt); err != nil {
				rows.Close()
				return nil, err
			}
			overdue = append(overdue, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, item := range overdue {
			alerts = append(alerts, Alert{
				Type:       "SETTLEMENT_OVERDUE",
				Severity:   "warning",
				Title:      fmt.Sprintf("%s 已逾期", item.SourceDocNo),
				Message:    fmt.Sprintf("%s 仍有未结金额，请尽快处理。", item.CounterpartyName),
				EntityType: "SettlementLedger",
				EntityID:   item.ID,
				OccurredAt: item.DueAt,
			})
		}
	}

	// 12. 调用“len”获取或更新“dashboard.Alerts”的业务数据
	remaining = limit - len(alerts)
	// 13. 调用“s.q.Query”校验“dashboard.Alerts”的业务前置条件或分支条件
	if remaining > 0 && settings.Alerts.PendingReviewEnabled {
		pendingArgs := newDashboardSQLArgs(remaining)
		rows, err := s.q.Query(ctx, fmt.Sprintf(`
			SELECT doc_type, doc_id, doc_no, counterparty_name, occurred_at
			FROM (
				SELECT 'purchase_inbound' AS doc_type, id AS doc_id, no AS doc_no, supplier_name AS counterparty_name, occurred_at
				FROM purchase_inbounds
				WHERE status = 'PENDING_REVIEW' %s
				UNION ALL
				SELECT 'purchase_return' AS doc_type, id AS doc_id, no AS doc_no, supplier_name AS counterparty_name, occurred_at
				FROM purchase_returns
				WHERE status = 'PENDING_REVIEW' %s
				UNION ALL
				SELECT 'sales_outbound' AS doc_type, id AS doc_id, no AS doc_no, customer_name AS counterparty_name, occurred_at
				FROM sales_outbounds
				WHERE status = 'PENDING_REVIEW' %s
				UNION ALL
				SELECT 'sales_return' AS doc_type, id AS doc_id, no AS doc_no, customer_name AS counterparty_name, occurred_at
				FROM sales_returns
				WHERE status = 'PENDING_REVIEW' %s
				UNION ALL
				SELECT 'stock_count' AS doc_type, id AS doc_id, no AS doc_no, warehouse_name AS counterparty_name, occurred_at
				FROM stock_counts
				WHERE status = 'PENDING_REVIEW' %s
				UNION ALL
				SELECT 'stock_adjust' AS doc_type, id AS doc_id, no AS doc_no, reason AS counterparty_name, occurred_at
				FROM stock_adjusts
				WHERE status = 'PENDING_REVIEW' %s
			) docs
			ORDER BY occurred_at ASC
			LIMIT $1
		`,
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
			pendingArgs.warehouseCondition(actor, "warehouse_id"),
		), pendingArgs.values...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var item pendingRow
			if err := rows.Scan(&item.DocType, &item.DocID, &item.DocNo, &item.CounterpartyName, &item.OccurredAt); err != nil {
				rows.Close()
				return nil, err
			}
			pending = append(pending, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, item := range pending {
			alerts = append(alerts, Alert{
				Type:       "PENDING_REVIEW",
				Severity:   "info",
				Title:      fmt.Sprintf("%s 待审核", item.DocNo),
				Message:    fmt.Sprintf("%s 还未完成审核。", item.CounterpartyName),
				EntityType: item.DocType,
				EntityID:   item.DocID,
				OccurredAt: item.OccurredAt,
			})
		}
	}

	// 14. 返回“dashboard.Alerts”的业务处理结果
	return alerts, nil
}

type trendRow struct {
	Date     string
	Amount   int64
	DocCount int64
	Profit   int64
}

type dashboardSQLArgs struct {
	values []any
}

func newDashboardSQLArgs(values ...any) *dashboardSQLArgs {
	copied := make([]any, 0, len(values))
	copied = append(copied, values...)
	return &dashboardSQLArgs{values: copied}
}

func (a *dashboardSQLArgs) add(value any) string {
	a.values = append(a.values, value)
	return "$" + strconv.Itoa(len(a.values))
}

func (a *dashboardSQLArgs) warehouseCondition(actor *authdomain.ActorScope, column string) string {
	predicate := a.warehousePredicate(actor, column)
	if predicate == "" {
		return ""
	}
	return "AND " + predicate
}

func (a *dashboardSQLArgs) settlementCondition(actor *authdomain.ActorScope, ledgerRef string) string {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	if strings.TrimSpace(ledgerRef) == "" {
		ledgerRef = "settlement_ledgers"
	}
	placeholderList := a.warehousePlaceholderList(actor)
	if placeholderList == "" {
		return "AND 1 = 0"
	}
	return fmt.Sprintf(`AND (
		(%[1]s.source_doc_type = 'PurchaseInbound' AND EXISTS (SELECT 1 FROM purchase_inbounds d WHERE d.id = %[1]s.source_doc_id AND d.warehouse_id IN (%[2]s)))
		OR (%[1]s.source_doc_type = 'PurchaseReturn' AND EXISTS (SELECT 1 FROM purchase_returns d WHERE d.id = %[1]s.source_doc_id AND d.warehouse_id IN (%[2]s)))
		OR (%[1]s.source_doc_type = 'SalesOutbound' AND EXISTS (SELECT 1 FROM sales_outbounds d WHERE d.id = %[1]s.source_doc_id AND d.warehouse_id IN (%[2]s)))
		OR (%[1]s.source_doc_type = 'SalesReturn' AND EXISTS (SELECT 1 FROM sales_returns d WHERE d.id = %[1]s.source_doc_id AND d.warehouse_id IN (%[2]s)))
	)`, ledgerRef, placeholderList)
}

func (a *dashboardSQLArgs) warehousePredicate(actor *authdomain.ActorScope, column string) string {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	placeholderList := a.warehousePlaceholderList(actor)
	if placeholderList == "" {
		return "1 = 0"
	}
	return fmt.Sprintf("%s IN (%s)", column, placeholderList)
}

func (a *dashboardSQLArgs) warehousePlaceholderList(actor *authdomain.ActorScope) string {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	placeholders := make([]string, 0, len(actor.WarehouseIDs))
	for _, id := range actor.WarehouseIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		placeholders = append(placeholders, a.add(id))
	}
	return strings.Join(placeholders, ", ")
}

func (s *Service) queryTrendRows(ctx context.Context, query string, args ...any) ([]trendRow, error) {
	// 1. 调用“s.q.Query”获取或更新“dashboard.queryTrendRows”的业务数据
	rows, err := s.q.Query(ctx, query, args...)
	// 2. 在“dashboard.queryTrendRows”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“rows.Close”获取或更新“dashboard.queryTrendRows”的业务数据
	defer rows.Close()

	// 4. 调用“make”获取或更新“dashboard.queryTrendRows”的业务数据
	items := make([]trendRow, 0)
	// 5. 调用“rows.Next”遍历并处理“dashboard.queryTrendRows”的业务数据
	for rows.Next() {
		var item trendRow
		if err := rows.Scan(&item.Date, &item.Amount, &item.DocCount, &item.Profit); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 6. 调用“rows.Err”校验“dashboard.queryTrendRows”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 7. 返回“dashboard.queryTrendRows”的业务处理结果
	return items, nil
}

func (s *Service) dateExpression(column string) string {
	// 1. 调用“s.q.Dialect”校验“dashboard.dateExpression”的业务前置条件或分支条件
	if s != nil && s.q != nil && s.q.Dialect() == repositories.DialectPostgres {
		return fmt.Sprintf("TO_CHAR(%s, 'YYYY-MM-DD')", column)
	}
	// 2. 调用“fmt.Sprintf”生成并返回“dashboard.dateExpression”的业务处理结果
	return fmt.Sprintf("date(%s)", column)
}

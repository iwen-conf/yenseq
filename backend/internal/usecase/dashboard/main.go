package dashboard

import (
	"context"
	"errors"
	"fmt"
	"time"

	adminconsoleUC "cloudpsi-backend/internal/usecase/adminconsole"
	"gorm.io/gorm"
)

type Service struct {
	db           *gorm.DB
	adminConsole adminconsoleUC.Contract
}

func NewService(db *gorm.DB, adminConsole adminconsoleUC.Contract) Contract {
	return &Service{db: db, adminConsole: adminConsole}
}

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	metrics, err := s.Metrics(ctx)
	if err != nil {
		return nil, err
	}
	hotProducts, err := s.HotProducts(ctx)
	if err != nil {
		return nil, err
	}
	recentDocuments, err := s.RecentDocuments(ctx)
	if err != nil {
		return nil, err
	}
	return &Overview{
		Metrics:         metrics,
		HotProducts:     hotProducts,
		RecentDocuments: recentDocuments,
	}, nil
}

func (s *Service) Trends(ctx context.Context, days int) ([]TrendPoint, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing dashboard database")
	}
	start := time.Now().UTC().AddDate(0, 0, -(days - 1))
	points := make(map[string]*TrendPoint, days)
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		points[key] = &TrendPoint{Date: key}
	}

	type row struct {
		Date     string
		Amount   int64
		DocCount int64
		Profit   int64
	}
	var purchaseRows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date(pi.occurred_at) AS date,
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
		       COUNT(*) AS doc_count
		FROM purchase_inbounds pi
		WHERE pi.status = ? AND pi.occurred_at >= ?
		GROUP BY date(pi.occurred_at)
		ORDER BY date(pi.occurred_at)
	`, "COMPLETED", start).Scan(&purchaseRows).Error; err != nil {
		return nil, err
	}
	for _, item := range purchaseRows {
		if point := points[item.Date]; point != nil {
			point.PurchaseAmountCents = item.Amount
			point.PurchaseDocCount = item.DocCount
		}
	}
	var purchaseReturnRows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date(pr.occurred_at) AS date,
		       COALESCE(SUM(pr.amount_total_cents), 0) AS amount,
		       COUNT(*) AS doc_count
		FROM purchase_returns pr
		WHERE pr.status = ? AND pr.occurred_at >= ?
		GROUP BY date(pr.occurred_at)
		ORDER BY date(pr.occurred_at)
	`, "COMPLETED", start).Scan(&purchaseReturnRows).Error; err != nil {
		return nil, err
	}
	for _, item := range purchaseReturnRows {
		if point := points[item.Date]; point != nil {
			point.PurchaseAmountCents -= item.Amount
		}
	}

	var salesRows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date(so.occurred_at) AS date,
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
		WHERE so.status = ? AND so.occurred_at >= ?
		GROUP BY date(so.occurred_at)
		ORDER BY date(so.occurred_at)
	`, "COMPLETED", start).Scan(&salesRows).Error; err != nil {
		return nil, err
	}
	for _, item := range salesRows {
		if point := points[item.Date]; point != nil {
			point.SalesAmountCents = item.Amount
			point.SalesDocCount = item.DocCount
			point.GrossProfitCents = item.Profit
		}
	}
	var salesReturnRows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date(sr.occurred_at) AS date,
		       COALESCE(SUM(sr.amount_total_cents), 0) AS amount,
		       COUNT(*) AS doc_count,
		       COALESCE(SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0)), 0) AS profit
		FROM sales_returns sr
		JOIN sales_return_lines srl ON srl.sales_return_id = sr.id
		WHERE sr.status = ? AND sr.occurred_at >= ?
		GROUP BY date(sr.occurred_at)
		ORDER BY date(sr.occurred_at)
	`, "COMPLETED", start).Scan(&salesReturnRows).Error; err != nil {
		return nil, err
	}
	for _, item := range salesReturnRows {
		if point := points[item.Date]; point != nil {
			point.SalesAmountCents -= item.Amount
			point.GrossProfitCents -= item.Profit
		}
	}

	result := make([]TrendPoint, 0, days)
	for i := 0; i < days; i++ {
		key := start.AddDate(0, 0, i).Format("2006-01-02")
		if point := points[key]; point != nil {
			result = append(result, *point)
		}
	}
	return result, nil
}

func (s *Service) Metrics(ctx context.Context) (*Metrics, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing dashboard database")
	}
	var metrics Metrics
	windowStart := time.Now().UTC().AddDate(0, 0, -30)
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT id FROM purchase_inbounds WHERE status = 'PENDING_REVIEW'
					UNION ALL
					SELECT id FROM purchase_returns WHERE status = 'PENDING_REVIEW'
					UNION ALL
					SELECT id FROM sales_outbounds WHERE status = 'PENDING_REVIEW'
					UNION ALL
					SELECT id FROM sales_returns WHERE status = 'PENDING_REVIEW'
					UNION ALL
					SELECT id FROM stock_counts WHERE status = 'PENDING_REVIEW'
					UNION ALL
					SELECT id FROM stock_adjusts WHERE status = 'PENDING_REVIEW'
				)
			) AS pending_review_count,
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT id FROM purchase_inbounds WHERE status = 'COMPLETED'
					UNION ALL
					SELECT id FROM purchase_returns WHERE status = 'COMPLETED'
					UNION ALL
					SELECT id FROM sales_outbounds WHERE status = 'COMPLETED'
					UNION ALL
					SELECT id FROM sales_returns WHERE status = 'COMPLETED'
					UNION ALL
					SELECT id FROM stock_counts WHERE status = 'COMPLETED'
					UNION ALL
					SELECT id FROM stock_adjusts WHERE status = 'COMPLETED'
				)
			) AS completed_document_count,
			(
				SELECT COALESCE(COUNT(*), 0) FROM (
					SELECT product_id
					FROM stock_movements
					GROUP BY product_id
					HAVING COALESCE(SUM(qty_delta), 0) <> 0
				)
			) AS inventory_sku_count,
			(
				SELECT COALESCE(SUM(on_hand_qty), 0) FROM (
					SELECT COALESCE(SUM(qty_delta), 0) AS on_hand_qty
					FROM stock_movements
					GROUP BY product_id
					HAVING COALESCE(SUM(qty_delta), 0) <> 0
				)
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
				WHERE pi.status = 'COMPLETED' AND pi.occurred_at >= ?
			) - (
				SELECT COALESCE(SUM(pr.amount_total_cents), 0)
				FROM purchase_returns pr
				WHERE pr.status = 'COMPLETED' AND pr.occurred_at >= ?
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
				WHERE so.status = 'COMPLETED' AND so.occurred_at >= ?
			) - (
				SELECT COALESCE(SUM(sr.amount_total_cents), 0)
				FROM sales_returns sr
				WHERE sr.status = 'COMPLETED' AND sr.occurred_at >= ?
			) AS sales_amount_30d_cents,
			(
				SELECT COALESCE(SUM(COALESCE(sol.line_gross_profit_cents, sol.line_subtotal_cents - sol.line_cost_cents)), 0)
				FROM sales_outbounds so
				JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
				WHERE so.status = 'COMPLETED' AND so.occurred_at >= ?
			) - (
				SELECT COALESCE(SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0)), 0)
				FROM sales_returns sr
				JOIN sales_return_lines srl ON srl.sales_return_id = sr.id
				WHERE sr.status = 'COMPLETED' AND sr.occurred_at >= ?
			) AS gross_profit_30d_cents,
			(
				SELECT COALESCE(SUM(amount_outstanding_cents), 0)
				FROM settlement_ledgers
				WHERE direction = 'RECEIVABLE'
			) AS receivable_outstanding_cents,
			(
				SELECT COALESCE(SUM(amount_outstanding_cents), 0)
				FROM settlement_ledgers
				WHERE direction = 'PAYABLE'
			) AS payable_outstanding_cents,
			(
				SELECT COALESCE(COUNT(*), 0)
				FROM products p
				LEFT JOIN (
					SELECT product_id, COALESCE(SUM(qty_delta), 0) AS on_hand_qty
					FROM stock_movements
					GROUP BY product_id
				) inventory ON inventory.product_id = p.id
				WHERE p.low_stock_threshold > 0
				  AND COALESCE(inventory.on_hand_qty, 0) <= p.low_stock_threshold
			) AS low_stock_count
	`, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart).Scan(&metrics).Error; err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (s *Service) HotProducts(ctx context.Context) ([]HotProduct, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing dashboard database")
	}
	var items []HotProduct
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			sol.product_id,
			sol.product_name,
			COALESCE(SUM(sol.qty), 0) - COALESCE((
				SELECT SUM(srl.qty)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
			), 0) AS sold_qty,
			COALESCE(SUM(CASE WHEN sol.line_total_cents > 0 THEN sol.line_total_cents ELSE sol.qty * sol.unit_price_cents END), 0) - COALESCE((
				SELECT SUM(srl.line_total_cents)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
			), 0) AS sales_amount_cents,
			COALESCE(SUM(COALESCE(sol.line_gross_profit_cents, sol.line_subtotal_cents - sol.line_cost_cents)), 0) - COALESCE((
				SELECT SUM(COALESCE(srl.line_subtotal_cents - srl.line_cost_cents, 0))
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id = srl.sales_return_id
				WHERE sr.status = 'COMPLETED' AND srl.product_id = sol.product_id
			), 0) AS gross_profit_cents
		FROM sales_outbounds so
		JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
		WHERE so.status = 'COMPLETED'
		GROUP BY sol.product_id, sol.product_name
		ORDER BY sold_qty DESC, sales_amount_cents DESC, sol.product_name ASC
		LIMIT 5
	`).Scan(&items).Error
	return items, err
}

func (s *Service) RecentDocuments(ctx context.Context) ([]RecentDocument, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing dashboard database")
	}
	var items []RecentDocument
	err := s.db.WithContext(ctx).Raw(`
		SELECT doc_type, doc_id, doc_no, status, counterparty_name, occurred_at
		FROM (
			SELECT 'purchase_inbound' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_inbounds
			UNION ALL
			SELECT 'purchase_return' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_returns
			UNION ALL
			SELECT 'sales_outbound' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_outbounds
			UNION ALL
			SELECT 'sales_return' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_returns
			UNION ALL
			SELECT 'stock_count' AS doc_type, id AS doc_id, no AS doc_no, status, warehouse_name AS counterparty_name, occurred_at
			FROM stock_counts
			UNION ALL
			SELECT 'stock_adjust' AS doc_type, id AS doc_id, no AS doc_no, status, reason AS counterparty_name, occurred_at
			FROM stock_adjusts
		) docs
		ORDER BY occurred_at DESC
		LIMIT 8
	`).Scan(&items).Error
	return items, err
}

func (s *Service) Alerts(ctx context.Context, limit int) ([]Alert, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing dashboard database")
	}
	if s.adminConsole == nil {
		return nil, errors.New("missing admin console service")
	}
	alerts := make([]Alert, 0, limit)
	settings, err := s.adminConsole.Get(ctx)
	if err != nil {
		return nil, err
	}

	type lowStockRow struct {
		ProductID         string
		ProductName       string
		OnHandQty         int64
		LowStockThreshold int64
		UpdatedAt         time.Time
	}
	var lowStock []lowStockRow
	if settings.Alerts.LowStockEnabled {
		if err := s.db.WithContext(ctx).Raw(`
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
			GROUP BY product_id
		) inventory ON inventory.product_id = p.id
		WHERE p.low_stock_threshold > 0
		  AND COALESCE(inventory.on_hand_qty, 0) <= p.low_stock_threshold
		ORDER BY (p.low_stock_threshold - COALESCE(inventory.on_hand_qty, 0)) DESC, p.name ASC
		LIMIT ?
		`, limit).Scan(&lowStock).Error; err != nil {
			return nil, err
		}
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

	type pendingRow struct {
		DocType          string
		DocID            string
		DocNo            string
		CounterpartyName string
		OccurredAt       time.Time
	}
	var pending []pendingRow
	remaining := limit - len(alerts)
	if remaining > 0 && settings.Alerts.SettlementOverdueEnabled {
		type overdueRow struct {
			ID               string
			SourceDocNo      string
			CounterpartyName string
			DueAt            time.Time
		}
		var overdue []overdueRow
		graceDays := settings.Alerts.SettlementOverdueGraceDays
		if err := s.db.WithContext(ctx).Raw(`
			SELECT id, source_doc_no, counterparty_name, due_at
			FROM settlement_ledgers
			WHERE amount_outstanding_cents > 0 AND due_at < ?
			ORDER BY due_at ASC
			LIMIT ?
		`, time.Now().UTC().AddDate(0, 0, -graceDays), remaining).Scan(&overdue).Error; err != nil {
			return nil, err
		}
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

	remaining = limit - len(alerts)
	if remaining > 0 && settings.Alerts.PendingReviewEnabled {
		if err := s.db.WithContext(ctx).Raw(`
			SELECT doc_type, doc_id, doc_no, counterparty_name, occurred_at
			FROM (
				SELECT 'purchase_inbound' AS doc_type, id AS doc_id, no AS doc_no, supplier_name AS counterparty_name, occurred_at
				FROM purchase_inbounds
				WHERE status = 'PENDING_REVIEW'
				UNION ALL
				SELECT 'purchase_return' AS doc_type, id AS doc_id, no AS doc_no, supplier_name AS counterparty_name, occurred_at
				FROM purchase_returns
				WHERE status = 'PENDING_REVIEW'
				UNION ALL
				SELECT 'sales_outbound' AS doc_type, id AS doc_id, no AS doc_no, customer_name AS counterparty_name, occurred_at
				FROM sales_outbounds
				WHERE status = 'PENDING_REVIEW'
				UNION ALL
				SELECT 'sales_return' AS doc_type, id AS doc_id, no AS doc_no, customer_name AS counterparty_name, occurred_at
				FROM sales_returns
				WHERE status = 'PENDING_REVIEW'
				UNION ALL
				SELECT 'stock_count' AS doc_type, id AS doc_id, no AS doc_no, warehouse_name AS counterparty_name, occurred_at
				FROM stock_counts
				WHERE status = 'PENDING_REVIEW'
				UNION ALL
				SELECT 'stock_adjust' AS doc_type, id AS doc_id, no AS doc_no, reason AS counterparty_name, occurred_at
				FROM stock_adjusts
				WHERE status = 'PENDING_REVIEW'
			) docs
			ORDER BY occurred_at ASC
			LIMIT ?
		`, remaining).Scan(&pending).Error; err != nil {
			return nil, err
		}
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

	return alerts, nil
}

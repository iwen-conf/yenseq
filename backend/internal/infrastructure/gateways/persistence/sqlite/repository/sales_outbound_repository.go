package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

type SalesOutbound struct {
	q repositories.Querier
}

func NewSalesOutboundRepository(db *gorm.DB) repositories.SalesOutbound {
	return &SalesOutbound{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *SalesOutbound) Create(ctx context.Context, q repositories.Querier, doc *entities.SalesOutbound) error {
	if doc == nil {
		return errors.New("nil sales outbound")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	if err := insertSalesOutbound(ctx, q, doc); err != nil {
		return err
	}
	return insertSalesOutboundLines(ctx, q, doc.Lines)
}

func (r *SalesOutbound) Update(ctx context.Context, q repositories.Querier, doc *entities.SalesOutbound) error {
	if doc == nil {
		return errors.New("nil sales outbound")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	var id string
	err := q.QueryRow(ctx, `
		UPDATE sales_outbounds
		SET no = $2,
		    status = $3,
		    customer_id = $4,
		    customer_name = $5,
		    store_id = $6,
		    org_node_id = $7,
		    warehouse_id = $8,
		    warehouse_name = $9,
		    amount_excl_tax_cents = $10,
		    amount_tax_cents = $11,
		    amount_total_cents = $12,
		    due_at = $13,
		    occurred_at = $14,
		    remark = $15,
		    created_by = $16,
		    created_at = $17,
		    submitted_by = $18,
		    submitted_at = $19,
		    approved_by = $20,
		    approved_at = $21,
		    canceled_by = $22,
		    canceled_at = $23,
		    completed_at = $24
		WHERE id = $1
		RETURNING id
	`, doc.ID, doc.No, doc.Status, doc.CustomerID, doc.CustomerName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *SalesOutbound) UpdateLineCosts(ctx context.Context, q repositories.Querier, lineID string, unitCostCents, lineCostCents, lineGrossProfitCents int64) error {
	lineID = strings.TrimSpace(lineID)
	if lineID == "" {
		return errors.New("missing line id")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	var id string
	err := q.QueryRow(ctx, `
		UPDATE sales_outbound_lines
		SET unit_cost_cents = $2,
		    line_cost_cents = $3,
		    line_gross_profit_cents = $4
		WHERE id = $1
		RETURNING id
	`, lineID, unitCostCents, lineCostCents, lineGrossProfitCents).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *SalesOutbound) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SalesOutbound, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := salesOutboundSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return nil, nil
	}
	var doc entities.SalesOutbound
	if err := scanSalesOutbound(q.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadSalesOutboundLines(ctx, q, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Lines = lines[doc.ID]
	return &doc, nil
}

func (r *SalesOutbound) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.SalesOutbound, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := salesOutboundSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return []entities.SalesOutbound{}, nil
	}
	if status = strings.TrimSpace(status); status != "" {
		args = append(args, status)
		query += " AND status = $" + itoa(len(args))
	}
	args = append(args, limit)
	query += " ORDER BY created_at DESC, id DESC LIMIT $" + itoa(len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]entities.SalesOutbound, 0)
	docIDs := make([]string, 0)
	for rows.Next() {
		var doc entities.SalesOutbound
		if err := scanSalesOutbound(rows, &doc); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
		docIDs = append(docIDs, doc.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	linesByDoc, err := loadSalesOutboundLines(ctx, q, docIDs)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Lines = linesByDoc[docs[i].ID]
	}
	return docs, nil
}

func (r *SalesOutbound) querier(q repositories.Querier) repositories.Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.q
}

func insertSalesOutbound(ctx context.Context, q repositories.Querier, doc *entities.SalesOutbound) error {
	return q.Exec(ctx, `
		INSERT INTO sales_outbounds (
			id, no, status, customer_id, customer_name, store_id, org_node_id,
			warehouse_id, warehouse_name, amount_excl_tax_cents, amount_tax_cents,
			amount_total_cents, due_at, occurred_at, remark, created_by, created_at,
			submitted_by, submitted_at, approved_by, approved_at, canceled_by,
			canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24
		)
	`, doc.ID, doc.No, doc.Status, doc.CustomerID, doc.CustomerName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt)
}

func insertSalesOutboundLines(ctx context.Context, q repositories.Querier, lines []entities.SalesOutboundLine) error {
	for i := range lines {
		line := &lines[i]
		if err := q.Exec(ctx, `
			INSERT INTO sales_outbound_lines (
				id, sales_outbound_id, product_id, product_name, qty, unit_price_cents,
				unit_cost_cents, tax_mode, tax_rate_bps, line_subtotal_cents,
				line_tax_cents, line_total_cents, line_cost_cents,
				line_gross_profit_cents, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		`, line.ID, line.SalesOutboundID, line.ProductID, line.ProductName, line.Qty, line.UnitPriceCents, line.UnitCostCents, line.TaxMode, line.TaxRateBps, line.LineSubtotalCents, line.LineTaxCents, line.LineTotalCents, line.LineCostCents, line.LineGrossProfitCents, line.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

func salesOutboundSelectSQL() string {
	return `
		SELECT id, no, status, customer_id, customer_name, store_id, org_node_id,
		       warehouse_id, warehouse_name, amount_excl_tax_cents, amount_tax_cents,
		       amount_total_cents, due_at, occurred_at, remark, created_by, created_at,
		       submitted_by, submitted_at, approved_by, approved_at, canceled_by,
		       canceled_at, completed_at
		FROM sales_outbounds
	`
}

func scanSalesOutbound(row repositories.Row, doc *entities.SalesOutbound) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.Status,
		&doc.CustomerID,
		&doc.CustomerName,
		&doc.StoreID,
		&doc.OrgNodeID,
		&doc.WarehouseID,
		&doc.WarehouseName,
		&doc.AmountExclTaxCents,
		&doc.AmountTaxCents,
		&doc.AmountTotalCents,
		&doc.DueAt,
		&doc.OccurredAt,
		&doc.Remark,
		&doc.CreatedBy,
		&doc.CreatedAt,
		&doc.SubmittedBy,
		&doc.SubmittedAt,
		&doc.ApprovedBy,
		&doc.ApprovedAt,
		&doc.CanceledBy,
		&doc.CanceledAt,
		&doc.CompletedAt,
	)
}

func loadSalesOutboundLines(ctx context.Context, q repositories.Querier, docIDs []string) (map[string][]entities.SalesOutboundLine, error) {
	result := make(map[string][]entities.SalesOutboundLine)
	ids := trimmedStrings(docIDs)
	if len(ids) == 0 {
		return result, nil
	}
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
		placeholders = append(placeholders, "$"+itoa(len(args)))
	}
	rows, err := q.Query(ctx, `
		SELECT id, sales_outbound_id, product_id, product_name, qty, unit_price_cents,
		       unit_cost_cents, tax_mode, tax_rate_bps, line_subtotal_cents,
		       line_tax_cents, line_total_cents, line_cost_cents,
		       line_gross_profit_cents, created_at
		FROM sales_outbound_lines
		WHERE sales_outbound_id IN (`+strings.Join(placeholders, ", ")+`)
		ORDER BY sales_outbound_id, id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var line entities.SalesOutboundLine
		if err := rows.Scan(&line.ID, &line.SalesOutboundID, &line.ProductID, &line.ProductName, &line.Qty, &line.UnitPriceCents, &line.UnitCostCents, &line.TaxMode, &line.TaxRateBps, &line.LineSubtotalCents, &line.LineTaxCents, &line.LineTotalCents, &line.LineCostCents, &line.LineGrossProfitCents, &line.CreatedAt); err != nil {
			return nil, err
		}
		result[line.SalesOutboundID] = append(result[line.SalesOutboundID], line)
	}
	return result, rows.Err()
}

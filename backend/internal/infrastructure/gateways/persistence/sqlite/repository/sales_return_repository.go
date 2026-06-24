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

type SalesReturn struct {
	q repositories.Querier
}

func NewSalesReturnRepository(db *gorm.DB) repositories.SalesReturn {
	return &SalesReturn{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *SalesReturn) Create(ctx context.Context, q repositories.Querier, doc *entities.SalesReturn) error {
	if doc == nil {
		return errors.New("nil sales return")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	if err := insertSalesReturn(ctx, q, doc); err != nil {
		return err
	}
	return insertSalesReturnLines(ctx, q, doc.Lines)
}

func (r *SalesReturn) Update(ctx context.Context, q repositories.Querier, doc *entities.SalesReturn) error {
	if doc == nil {
		return errors.New("nil sales return")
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
		UPDATE sales_returns
		SET no = $2,
		    status = $3,
		    source_doc_type = $4,
		    source_doc_id = $5,
		    source_doc_no = $6,
		    customer_id = $7,
		    customer_name = $8,
		    store_id = $9,
		    org_node_id = $10,
		    warehouse_id = $11,
		    warehouse_name = $12,
		    amount_excl_tax_cents = $13,
		    amount_tax_cents = $14,
		    amount_total_cents = $15,
		    due_at = $16,
		    occurred_at = $17,
		    remark = $18,
		    created_by = $19,
		    created_at = $20,
		    submitted_by = $21,
		    submitted_at = $22,
		    approved_by = $23,
		    approved_at = $24,
		    canceled_by = $25,
		    canceled_at = $26,
		    completed_at = $27
		WHERE id = $1
		RETURNING id
	`, doc.ID, doc.No, doc.Status, doc.SourceDocType, doc.SourceDocID, doc.SourceDocNo, doc.CustomerID, doc.CustomerName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *SalesReturn) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SalesReturn, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := salesReturnSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return nil, nil
	}
	var doc entities.SalesReturn
	if err := scanSalesReturn(q.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadSalesReturnLines(ctx, q, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Lines = lines[doc.ID]
	return &doc, nil
}

func (r *SalesReturn) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.SalesReturn, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := salesReturnSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return []entities.SalesReturn{}, nil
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

	docs := make([]entities.SalesReturn, 0)
	docIDs := make([]string, 0)
	for rows.Next() {
		var doc entities.SalesReturn
		if err := scanSalesReturn(rows, &doc); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
		docIDs = append(docIDs, doc.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	linesByDoc, err := loadSalesReturnLines(ctx, q, docIDs)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Lines = linesByDoc[docs[i].ID]
	}
	return docs, nil
}

func (r *SalesReturn) ReturnedQtyForSourceLine(ctx context.Context, q repositories.Querier, sourceDocID, sourceLineID string) (int64, error) {
	q = r.querier(q)
	if q == nil {
		return 0, errors.New("nil querier")
	}
	var qty int64
	err := q.QueryRow(ctx, `
		SELECT COALESCE(SUM(srl.qty), 0)
		FROM sales_return_lines AS srl
		JOIN sales_returns AS sr ON sr.id = srl.sales_return_id
		WHERE sr.source_doc_id = $1
		  AND srl.source_line_id = $2
		  AND sr.status <> 'CANCELED'
	`, strings.TrimSpace(sourceDocID), strings.TrimSpace(sourceLineID)).Scan(&qty)
	return qty, err
}

func (r *SalesReturn) querier(q repositories.Querier) repositories.Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.q
}

func insertSalesReturn(ctx context.Context, q repositories.Querier, doc *entities.SalesReturn) error {
	return q.Exec(ctx, `
		INSERT INTO sales_returns (
			id, no, status, source_doc_type, source_doc_id, source_doc_no,
			customer_id, customer_name, store_id, org_node_id, warehouse_id,
			warehouse_name, amount_excl_tax_cents, amount_tax_cents,
			amount_total_cents, due_at, occurred_at, remark, created_by,
			created_at, submitted_by, submitted_at, approved_by, approved_at,
			canceled_by, canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14,
			$15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24,
			$25, $26, $27
		)
	`, doc.ID, doc.No, doc.Status, doc.SourceDocType, doc.SourceDocID, doc.SourceDocNo, doc.CustomerID, doc.CustomerName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt)
}

func insertSalesReturnLines(ctx context.Context, q repositories.Querier, lines []entities.SalesReturnLine) error {
	for i := range lines {
		line := &lines[i]
		if err := q.Exec(ctx, `
			INSERT INTO sales_return_lines (
				id, sales_return_id, source_line_id, product_id, product_name,
				qty, unit_price_cents, unit_cost_cents, tax_mode, tax_rate_bps,
				line_subtotal_cents, line_tax_cents, line_total_cents,
				line_cost_cents, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		`, line.ID, line.SalesReturnID, line.SourceLineID, line.ProductID, line.ProductName, line.Qty, line.UnitPriceCents, line.UnitCostCents, line.TaxMode, line.TaxRateBps, line.LineSubtotalCents, line.LineTaxCents, line.LineTotalCents, line.LineCostCents, line.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

func salesReturnSelectSQL() string {
	return `
		SELECT id, no, status, source_doc_type, source_doc_id, source_doc_no,
		       customer_id, customer_name, store_id, org_node_id, warehouse_id,
		       warehouse_name, amount_excl_tax_cents, amount_tax_cents,
		       amount_total_cents, due_at, occurred_at, remark, created_by,
		       created_at, submitted_by, submitted_at, approved_by, approved_at,
		       canceled_by, canceled_at, completed_at
		FROM sales_returns
	`
}

func scanSalesReturn(row repositories.Row, doc *entities.SalesReturn) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.Status,
		&doc.SourceDocType,
		&doc.SourceDocID,
		&doc.SourceDocNo,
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

func loadSalesReturnLines(ctx context.Context, q repositories.Querier, docIDs []string) (map[string][]entities.SalesReturnLine, error) {
	result := make(map[string][]entities.SalesReturnLine)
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
		SELECT id, sales_return_id, source_line_id, product_id, product_name,
		       qty, unit_price_cents, unit_cost_cents, tax_mode, tax_rate_bps,
		       line_subtotal_cents, line_tax_cents, line_total_cents,
		       line_cost_cents, created_at
		FROM sales_return_lines
		WHERE sales_return_id IN (`+strings.Join(placeholders, ", ")+`)
		ORDER BY sales_return_id, id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var line entities.SalesReturnLine
		if err := rows.Scan(&line.ID, &line.SalesReturnID, &line.SourceLineID, &line.ProductID, &line.ProductName, &line.Qty, &line.UnitPriceCents, &line.UnitCostCents, &line.TaxMode, &line.TaxRateBps, &line.LineSubtotalCents, &line.LineTaxCents, &line.LineTotalCents, &line.LineCostCents, &line.CreatedAt); err != nil {
			return nil, err
		}
		result[line.SalesReturnID] = append(result[line.SalesReturnID], line)
	}
	return result, rows.Err()
}

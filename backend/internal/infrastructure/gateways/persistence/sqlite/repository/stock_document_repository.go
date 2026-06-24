package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

type StockCountDocument struct {
	q repositories.Querier
}

func NewStockCountRepository(db *gorm.DB) repositories.StockCount {
	return &StockCountDocument{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *StockCountDocument) Create(ctx context.Context, q repositories.Querier, doc *entities.StockCount) error {
	if doc == nil {
		return errors.New("nil stock count")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	attachments, err := stockDocumentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	if err := q.Exec(ctx, `
		INSERT INTO stock_counts (
			id, no, status, warehouse_id, warehouse_name, occurred_at, remark,
			evidence_attachments, created_by, created_at, submitted_by, submitted_at,
			approved_by, approved_at, canceled_by, canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17
		)
	`, doc.ID, doc.No, doc.Status, doc.WarehouseID, doc.WarehouseName, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt); err != nil {
		return err
	}
	for i := range doc.Lines {
		if err := insertStockCountLine(ctx, q, &doc.Lines[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *StockCountDocument) Update(ctx context.Context, q repositories.Querier, doc *entities.StockCount) error {
	if doc == nil {
		return errors.New("nil stock count")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	attachments, err := stockDocumentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	var id string
	err = q.QueryRow(ctx, `
		UPDATE stock_counts
		SET no = $2,
		    status = $3,
		    warehouse_id = $4,
		    warehouse_name = $5,
		    occurred_at = $6,
		    remark = $7,
		    evidence_attachments = $8,
		    created_by = $9,
		    created_at = $10,
		    submitted_by = $11,
		    submitted_at = $12,
		    approved_by = $13,
		    approved_at = $14,
		    canceled_by = $15,
		    canceled_at = $16,
		    completed_at = $17
		WHERE id = $1
		RETURNING id
	`, doc.ID, doc.No, doc.Status, doc.WarehouseID, doc.WarehouseName, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *StockCountDocument) UpdateLine(ctx context.Context, q repositories.Querier, line *entities.StockCountLine) error {
	if line == nil {
		return errors.New("nil stock count line")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	var id string
	err := q.QueryRow(ctx, `
		UPDATE stock_count_lines
		SET stock_count_id = $2,
		    product_id = $3,
		    product_name = $4,
		    count_qty = $5,
		    snapshot_qty = $6,
		    difference_qty = $7,
		    created_at = $8
		WHERE id = $1
		RETURNING id
	`, line.ID, line.StockCountID, line.ProductID, line.ProductName, line.CountQty, line.SnapshotQty, line.DifferenceQty, line.CreatedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *StockCountDocument) GetByID(ctx context.Context, id string) (*entities.StockCount, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	var doc entities.StockCount
	if err := scanStockCount(q.QueryRow(ctx, stockCountSelectSQL()+` WHERE id = $1`, id), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadStockCountLines(ctx, q, doc.ID)
	if err != nil {
		return nil, err
	}
	doc.Lines = lines
	return &doc, nil
}

func (r *StockCountDocument) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockCount, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := stockCountSelectSQL() + ` WHERE 1 = 1`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return []entities.StockCount{}, nil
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
	items := make([]entities.StockCount, 0)
	for rows.Next() {
		var doc entities.StockCount
		if err := scanStockCount(rows, &doc); err != nil {
			return nil, err
		}
		lines, err := loadStockCountLines(ctx, q, doc.ID)
		if err != nil {
			return nil, err
		}
		doc.Lines = lines
		items = append(items, doc)
	}
	return items, rows.Err()
}

func (r *StockCountDocument) querier(q repositories.Querier) repositories.Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.q
}

type StockAdjustDocument struct {
	q repositories.Querier
}

func NewStockAdjustRepository(db *gorm.DB) repositories.StockAdjust {
	return &StockAdjustDocument{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *StockAdjustDocument) Create(ctx context.Context, q repositories.Querier, doc *entities.StockAdjust) error {
	if doc == nil {
		return errors.New("nil stock adjust")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	attachments, err := stockDocumentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	if err := q.Exec(ctx, `
		INSERT INTO stock_adjusts (
			id, no, status, warehouse_id, warehouse_name, reason, occurred_at, remark,
			evidence_attachments, created_by, created_at, submitted_by, submitted_at,
			approved_by, approved_at, canceled_by, canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18
		)
	`, doc.ID, doc.No, doc.Status, doc.WarehouseID, doc.WarehouseName, doc.Reason, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt); err != nil {
		return err
	}
	for i := range doc.Lines {
		if err := insertStockAdjustLine(ctx, q, &doc.Lines[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *StockAdjustDocument) Update(ctx context.Context, q repositories.Querier, doc *entities.StockAdjust) error {
	if doc == nil {
		return errors.New("nil stock adjust")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	attachments, err := stockDocumentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	var id string
	err = q.QueryRow(ctx, `
		UPDATE stock_adjusts
		SET no = $2,
		    status = $3,
		    warehouse_id = $4,
		    warehouse_name = $5,
		    reason = $6,
		    occurred_at = $7,
		    remark = $8,
		    evidence_attachments = $9,
		    created_by = $10,
		    created_at = $11,
		    submitted_by = $12,
		    submitted_at = $13,
		    approved_by = $14,
		    approved_at = $15,
		    canceled_by = $16,
		    canceled_at = $17,
		    completed_at = $18
		WHERE id = $1
		RETURNING id
	`, doc.ID, doc.No, doc.Status, doc.WarehouseID, doc.WarehouseName, doc.Reason, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *StockAdjustDocument) GetByID(ctx context.Context, id string) (*entities.StockAdjust, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	var doc entities.StockAdjust
	if err := scanStockAdjust(q.QueryRow(ctx, stockAdjustSelectSQL()+` WHERE id = $1`, id), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadStockAdjustLines(ctx, q, doc.ID)
	if err != nil {
		return nil, err
	}
	doc.Lines = lines
	return &doc, nil
}

func (r *StockAdjustDocument) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockAdjust, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := stockAdjustSelectSQL() + ` WHERE 1 = 1`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return []entities.StockAdjust{}, nil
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
	items := make([]entities.StockAdjust, 0)
	for rows.Next() {
		var doc entities.StockAdjust
		if err := scanStockAdjust(rows, &doc); err != nil {
			return nil, err
		}
		lines, err := loadStockAdjustLines(ctx, q, doc.ID)
		if err != nil {
			return nil, err
		}
		doc.Lines = lines
		items = append(items, doc)
	}
	return items, rows.Err()
}

func (r *StockAdjustDocument) querier(q repositories.Querier) repositories.Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.q
}

func stockDocumentAttachmentsValue(value entities.StringList) (any, error) {
	raw, err := value.Value()
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return "[]", nil
	}
	return raw, nil
}

func stockCountSelectSQL() string {
	return `
		SELECT id, no, status, warehouse_id, warehouse_name, occurred_at, remark,
		       evidence_attachments, created_by, created_at, submitted_by, submitted_at,
		       approved_by, approved_at, canceled_by, canceled_at, completed_at
		FROM stock_counts`
}

func stockAdjustSelectSQL() string {
	return `
		SELECT id, no, status, warehouse_id, warehouse_name, reason, occurred_at, remark,
		       evidence_attachments, created_by, created_at, submitted_by, submitted_at,
		       approved_by, approved_at, canceled_by, canceled_at, completed_at
		FROM stock_adjusts`
}

func scanStockCount(row repositories.Row, doc *entities.StockCount) error {
	return row.Scan(&doc.ID, &doc.No, &doc.Status, &doc.WarehouseID, &doc.WarehouseName, &doc.OccurredAt, &doc.Remark, &doc.EvidenceAttachments, &doc.CreatedBy, &doc.CreatedAt, &doc.SubmittedBy, &doc.SubmittedAt, &doc.ApprovedBy, &doc.ApprovedAt, &doc.CanceledBy, &doc.CanceledAt, &doc.CompletedAt)
}

func scanStockAdjust(row repositories.Row, doc *entities.StockAdjust) error {
	return row.Scan(&doc.ID, &doc.No, &doc.Status, &doc.WarehouseID, &doc.WarehouseName, &doc.Reason, &doc.OccurredAt, &doc.Remark, &doc.EvidenceAttachments, &doc.CreatedBy, &doc.CreatedAt, &doc.SubmittedBy, &doc.SubmittedAt, &doc.ApprovedBy, &doc.ApprovedAt, &doc.CanceledBy, &doc.CanceledAt, &doc.CompletedAt)
}

func insertStockCountLine(ctx context.Context, q repositories.Querier, line *entities.StockCountLine) error {
	return q.Exec(ctx, `
		INSERT INTO stock_count_lines (
			id, stock_count_id, product_id, product_name, count_qty,
			snapshot_qty, difference_qty, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, line.ID, line.StockCountID, line.ProductID, line.ProductName, line.CountQty, line.SnapshotQty, line.DifferenceQty, line.CreatedAt)
}

func insertStockAdjustLine(ctx context.Context, q repositories.Querier, line *entities.StockAdjustLine) error {
	return q.Exec(ctx, `
		INSERT INTO stock_adjust_lines (
			id, stock_adjust_id, product_id, product_name, qty_delta, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, line.ID, line.StockAdjustID, line.ProductID, line.ProductName, line.QtyDelta, line.CreatedAt)
}

func loadStockCountLines(ctx context.Context, q repositories.Querier, docID string) ([]entities.StockCountLine, error) {
	rows, err := q.Query(ctx, `
		SELECT id, stock_count_id, product_id, product_name, count_qty,
		       snapshot_qty, difference_qty, created_at
		FROM stock_count_lines
		WHERE stock_count_id = $1
		ORDER BY id ASC
	`, docID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.StockCountLine, 0)
	for rows.Next() {
		var item entities.StockCountLine
		if err := rows.Scan(&item.ID, &item.StockCountID, &item.ProductID, &item.ProductName, &item.CountQty, &item.SnapshotQty, &item.DifferenceQty, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func loadStockAdjustLines(ctx context.Context, q repositories.Querier, docID string) ([]entities.StockAdjustLine, error) {
	rows, err := q.Query(ctx, `
		SELECT id, stock_adjust_id, product_id, product_name, qty_delta, created_at
		FROM stock_adjust_lines
		WHERE stock_adjust_id = $1
		ORDER BY id ASC
	`, docID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.StockAdjustLine, 0)
	for rows.Next() {
		var item entities.StockAdjustLine
		if err := rows.Scan(&item.ID, &item.StockAdjustID, &item.ProductID, &item.ProductName, &item.QtyDelta, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func appendWarehouseScopeSQL(query string, args []any, actor *authdomain.ActorScope, column string) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	ids := trimmedStrings(actor.WarehouseIDs)
	if len(ids) == 0 {
		return query, args, true
	}
	placeholders := make([]string, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
		placeholders = append(placeholders, "$"+itoa(len(args)))
	}
	query += " AND " + strings.TrimSpace(column) + " IN (" + strings.Join(placeholders, ", ") + ")"
	return query, args, false
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func trimmedStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func itoa(value int) string {
	switch value {
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	default:
		return strconv.Itoa(value)
	}
}

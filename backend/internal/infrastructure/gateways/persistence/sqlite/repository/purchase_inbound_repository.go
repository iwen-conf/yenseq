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

type PurchaseInbound struct {
	q repositories.Querier
}

func NewPurchaseInboundRepository(db *gorm.DB) repositories.PurchaseInbound {
	return &PurchaseInbound{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *PurchaseInbound) Create(ctx context.Context, q repositories.Querier, doc *entities.PurchaseInbound) error {
	if doc == nil {
		return errors.New("nil purchase inbound")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	if err := insertPurchaseInbound(ctx, q, doc); err != nil {
		return err
	}
	return insertPurchaseInboundLines(ctx, q, doc.Lines)
}

func (r *PurchaseInbound) Update(ctx context.Context, q repositories.Querier, doc *entities.PurchaseInbound) error {
	if doc == nil {
		return errors.New("nil purchase inbound")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	attachments, err := purchaseInboundAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	var id string
	err = q.QueryRow(ctx, `
		UPDATE purchase_inbounds
		SET no = $2,
		    status = $3,
		    supplier_id = $4,
		    supplier_name = $5,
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
		    evidence_attachments = $16,
		    created_by = $17,
		    idempotency_key = $18,
		    idempotency_fingerprint = $19,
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
	`, doc.ID, doc.No, doc.Status, doc.SupplierID, doc.SupplierName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.IdempotencyKey, doc.IdempotencyFingerprint, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt).Scan(&id)
	if err != nil {
		if isNoRows(err) {
			return errors.New("NOT_FOUND")
		}
		return err
	}
	return nil
}

func (r *PurchaseInbound) GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	var doc entities.PurchaseInbound
	if err := scanPurchaseInbound(q.QueryRow(ctx, purchaseInboundSelectSQL()+`
		WHERE id = $1
	`, id), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadPurchaseInboundLines(ctx, q, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Lines = lines[doc.ID]
	return &doc, nil
}

func (r *PurchaseInbound) GetByIdempotencyKey(ctx context.Context, q repositories.Querier, createdBy, key string) (*entities.PurchaseInbound, error) {
	createdBy = strings.TrimSpace(createdBy)
	key = strings.TrimSpace(key)
	if createdBy == "" || key == "" {
		return nil, nil
	}
	q = r.querier(q)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	var doc entities.PurchaseInbound
	if err := scanPurchaseInbound(q.QueryRow(ctx, purchaseInboundSelectSQL()+`
		WHERE created_by = $1 AND idempotency_key = $2
	`, createdBy, key), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadPurchaseInboundLines(ctx, q, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Lines = lines[doc.ID]
	return &doc, nil
}

func (r *PurchaseInbound) GetActionIdempotency(ctx context.Context, q repositories.Querier, createdBy, key string) (*entities.PurchaseInboundActionIdempotency, error) {
	createdBy = strings.TrimSpace(createdBy)
	key = strings.TrimSpace(key)
	if createdBy == "" || key == "" {
		return nil, nil
	}
	q = r.querier(q)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	var item entities.PurchaseInboundActionIdempotency
	err := q.QueryRow(ctx, `
		SELECT id, created_by, idempotency_key, document_id, action, fingerprint, created_at
		FROM purchase_inbound_action_idempotencies
		WHERE created_by = $1 AND idempotency_key = $2
	`, createdBy, key).Scan(&item.ID, &item.CreatedBy, &item.Key, &item.DocumentID, &item.Action, &item.Fingerprint, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *PurchaseInbound) CreateActionIdempotency(ctx context.Context, q repositories.Querier, item *entities.PurchaseInboundActionIdempotency) error {
	if item == nil {
		return errors.New("nil purchase inbound action idempotency")
	}
	q = r.querier(q)
	if q == nil {
		return errors.New("nil querier")
	}
	return q.Exec(ctx, `
		INSERT INTO purchase_inbound_action_idempotencies (
			id, created_by, idempotency_key, document_id, action, fingerprint, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, item.ID, item.CreatedBy, item.Key, item.DocumentID, item.Action, item.Fingerprint, item.CreatedAt)
}

func (r *PurchaseInbound) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.PurchaseInbound, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := purchaseInboundSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendWarehouseScopeSQL(query, args, actor, "warehouse_id")
	if blocked {
		return []entities.PurchaseInbound{}, nil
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

	docs := make([]entities.PurchaseInbound, 0)
	docIDs := make([]string, 0)
	for rows.Next() {
		var doc entities.PurchaseInbound
		if err := scanPurchaseInbound(rows, &doc); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
		docIDs = append(docIDs, doc.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	linesByDoc, err := loadPurchaseInboundLines(ctx, q, docIDs)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Lines = linesByDoc[docs[i].ID]
	}
	return docs, nil
}

func (r *PurchaseInbound) ListRecent(ctx context.Context, limit int) ([]entities.PurchaseInbound, error) {
	if limit <= 0 {
		limit = 50
	}
	q := r.querier(nil)
	if q == nil {
		return nil, errors.New("nil querier")
	}
	rows, err := q.Query(ctx, purchaseInboundSelectSQL()+`
		ORDER BY created_at DESC, id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]entities.PurchaseInbound, 0)
	for rows.Next() {
		var doc entities.PurchaseInbound
		if err := scanPurchaseInbound(rows, &doc); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, rows.Err()
}

func (r *PurchaseInbound) querier(q repositories.Querier) repositories.Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.q
}

func purchaseInboundAttachmentsValue(value entities.StringList) (any, error) {
	raw, err := value.Value()
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return "[]", nil
	}
	return raw, nil
}

func insertPurchaseInbound(ctx context.Context, q repositories.Querier, doc *entities.PurchaseInbound) error {
	attachments, err := purchaseInboundAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	return q.Exec(ctx, `
		INSERT INTO purchase_inbounds (
			id, no, status, supplier_id, supplier_name, store_id, org_node_id,
			warehouse_id, warehouse_name, amount_excl_tax_cents, amount_tax_cents,
			amount_total_cents, due_at, occurred_at, remark, evidence_attachments,
			created_by, idempotency_key, idempotency_fingerprint, created_at, submitted_by, submitted_at, approved_by, approved_at,
			canceled_by, canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27
		)
	`, doc.ID, doc.No, doc.Status, doc.SupplierID, doc.SupplierName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.IdempotencyKey, doc.IdempotencyFingerprint, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt)
}

func insertPurchaseInboundLines(ctx context.Context, q repositories.Querier, lines []entities.PurchaseInboundLine) error {
	for i := range lines {
		line := &lines[i]
		if err := q.Exec(ctx, `
			INSERT INTO purchase_inbound_lines (
				id, purchase_inbound_id, product_id, product_name, qty, unit_price_cents,
				tax_mode, tax_rate_bps, line_subtotal_cents, line_tax_cents,
				line_total_cents, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, line.ID, line.PurchaseInboundID, line.ProductID, line.ProductName, line.Qty, line.UnitPriceCents, line.TaxMode, line.TaxRateBps, line.LineSubtotalCents, line.LineTaxCents, line.LineTotalCents, line.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

func purchaseInboundSelectSQL() string {
	return `
		SELECT id, no, status, supplier_id, supplier_name, store_id, org_node_id,
		       warehouse_id, warehouse_name, amount_excl_tax_cents, amount_tax_cents,
		       amount_total_cents, due_at, occurred_at, remark, evidence_attachments,
		       created_by, idempotency_key, COALESCE(idempotency_fingerprint, ''), created_at, submitted_by, submitted_at, approved_by, approved_at,
		       canceled_by, canceled_at, completed_at
		FROM purchase_inbounds
	`
}

func scanPurchaseInbound(row repositories.Row, doc *entities.PurchaseInbound) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.Status,
		&doc.SupplierID,
		&doc.SupplierName,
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
		&doc.EvidenceAttachments,
		&doc.CreatedBy,
		&doc.IdempotencyKey,
		&doc.IdempotencyFingerprint,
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

func loadPurchaseInboundLines(ctx context.Context, q repositories.Querier, docIDs []string) (map[string][]entities.PurchaseInboundLine, error) {
	result := make(map[string][]entities.PurchaseInboundLine)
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
		SELECT id, purchase_inbound_id, product_id, product_name, qty, unit_price_cents,
		       tax_mode, tax_rate_bps, line_subtotal_cents, line_tax_cents,
		       line_total_cents, created_at
		FROM purchase_inbound_lines
		WHERE purchase_inbound_id IN (`+strings.Join(placeholders, ", ")+`)
		ORDER BY purchase_inbound_id, id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var line entities.PurchaseInboundLine
		if err := rows.Scan(&line.ID, &line.PurchaseInboundID, &line.ProductID, &line.ProductName, &line.Qty, &line.UnitPriceCents, &line.TaxMode, &line.TaxRateBps, &line.LineSubtotalCents, &line.LineTaxCents, &line.LineTotalCents, &line.CreatedAt); err != nil {
			return nil, err
		}
		result[line.PurchaseInboundID] = append(result[line.PurchaseInboundID], line)
	}
	return result, rows.Err()
}

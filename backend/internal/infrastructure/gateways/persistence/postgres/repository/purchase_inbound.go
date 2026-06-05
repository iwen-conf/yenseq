package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PurchaseInboundRepository struct {
	pool *pgxpool.Pool
}

func NewPurchaseInboundRepository(pool *pgxpool.Pool) repositories.PurchaseInbound {
	return &PurchaseInboundRepository{pool: pool}
}

func (r *PurchaseInboundRepository) Create(ctx context.Context, doc *entities.PurchaseInbound) error {
	if doc == nil {
		return errors.New("nil purchase inbound")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertPurchaseInbound(ctx, tx, doc); err != nil {
		return err
	}
	if err := insertPurchaseInboundLines(ctx, tx, doc.Lines); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PurchaseInboundRepository) GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var doc entities.PurchaseInbound
	if err := scanPurchaseInbound(r.pool.QueryRow(ctx, purchaseInboundSelectSQL()+`
		WHERE id = $1
	`, id), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	lines, err := loadPurchaseInboundLines(ctx, r.pool, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Lines = lines[doc.ID]
	return &doc, nil
}

func (r *PurchaseInboundRepository) ListRecent(ctx context.Context, limit int) ([]entities.PurchaseInbound, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, purchaseInboundSelectSQL()+`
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

func insertPurchaseInbound(ctx context.Context, q pgxQuerier, doc *entities.PurchaseInbound) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO purchase_inbounds (
			id, no, status, supplier_id, supplier_name, store_id, org_node_id,
			warehouse_id, warehouse_name, amount_excl_tax_cents, amount_tax_cents,
			amount_total_cents, due_at, occurred_at, remark, evidence_attachments,
			created_by, created_at, submitted_by, submitted_at, approved_by, approved_at,
			canceled_by, canceled_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24, $25
		)
	`, doc.ID, doc.No, doc.Status, doc.SupplierID, doc.SupplierName, doc.StoreID, doc.OrgNodeID, doc.WarehouseID, doc.WarehouseName, doc.AmountExclTaxCents, doc.AmountTaxCents, doc.AmountTotalCents, doc.DueAt, doc.OccurredAt, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.SubmittedBy, doc.SubmittedAt, doc.ApprovedBy, doc.ApprovedAt, doc.CanceledBy, doc.CanceledAt, doc.CompletedAt)
	return err
}

func insertPurchaseInboundLines(ctx context.Context, q pgxQuerier, lines []entities.PurchaseInboundLine) error {
	for i := range lines {
		line := &lines[i]
		if _, err := q.Exec(ctx, `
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
		       created_by, created_at, submitted_by, submitted_at, approved_by, approved_at,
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

func loadPurchaseInboundLines(ctx context.Context, q pgxQuerier, docIDs []string) (map[string][]entities.PurchaseInboundLine, error) {
	result := make(map[string][]entities.PurchaseInboundLine)
	ids := trimmedStrings(docIDs)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, purchase_inbound_id, product_id, product_name, qty, unit_price_cents,
		       tax_mode, tax_rate_bps, line_subtotal_cents, line_tax_cents,
		       line_total_cents, created_at
		FROM purchase_inbound_lines
		WHERE purchase_inbound_id = ANY($1::text[])
		ORDER BY purchase_inbound_id, id
	`, ids)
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

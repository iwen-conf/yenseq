package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdHocPurchaseRepository struct {
	pool *pgxpool.Pool
}

func NewAdHocPurchaseRepository(pool *pgxpool.Pool) repositories.AdHocPurchase {
	return &AdHocPurchaseRepository{pool: pool}
}

func (r *AdHocPurchaseRepository) Create(ctx context.Context, doc *entities.AdHocPurchase) error {
	if doc == nil {
		return errors.New("nil ad hoc purchase")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertAdHocPurchase(ctx, tx, doc); err != nil {
		return err
	}
	if err := insertAdHocPurchaseItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdHocPurchaseRepository) Update(ctx context.Context, doc *entities.AdHocPurchase) error {
	if doc == nil {
		return errors.New("nil ad hoc purchase")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := updateAdHocPurchase(ctx, tx, doc); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM ad_hoc_purchase_items WHERE purchase_id = $1`, doc.ID); err != nil {
		return err
	}
	if err := insertAdHocPurchaseItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdHocPurchaseRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := adHocPurchaseSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return nil, nil
	}
	var doc entities.AdHocPurchase
	if err := scanAdHocPurchase(r.pool.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	items, err := loadAdHocPurchaseItems(ctx, r.pool, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Items = items[doc.ID]
	return &doc, nil
}

func (r *AdHocPurchaseRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error) {
	if limit <= 0 {
		limit = 100
	}
	query := adHocPurchaseSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return []entities.AdHocPurchase{}, nil
	}
	if status = strings.TrimSpace(status); status != "" {
		args = append(args, status)
		query += " AND status = $" + itoa(len(args))
	}
	args = append(args, limit)
	query += " ORDER BY created_at DESC, id DESC LIMIT $" + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]entities.AdHocPurchase, 0)
	ids := make([]string, 0)
	for rows.Next() {
		var doc entities.AdHocPurchase
		if err := scanAdHocPurchase(rows, &doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.ID)
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := loadAdHocPurchaseItems(ctx, r.pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Items = items[docs[i].ID]
	}
	return docs, nil
}

func insertAdHocPurchase(ctx context.Context, q pgxQuerier, doc *entities.AdHocPurchase) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO ad_hoc_purchases (
			id, no, store_id, org_node_id, kind, status, total_amount_cents,
			reason, remark, evidence_attachments, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Kind, doc.Status, doc.TotalAmountCents, doc.Reason, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	return err
}

func updateAdHocPurchase(ctx context.Context, q pgxQuerier, doc *entities.AdHocPurchase) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE ad_hoc_purchases
		SET no = $2,
		    store_id = $3,
		    org_node_id = $4,
		    kind = $5,
		    status = $6,
		    total_amount_cents = $7,
		    reason = $8,
		    remark = $9,
		    evidence_attachments = $10,
		    created_by = $11,
		    created_at = $12,
		    updated_at = $13
		WHERE id = $1
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Kind, doc.Status, doc.TotalAmountCents, doc.Reason, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func insertAdHocPurchaseItems(ctx context.Context, q pgxQuerier, items []entities.AdHocPurchaseItem) error {
	for i := range items {
		item := &items[i]
		if _, err := q.Exec(ctx, `
			INSERT INTO ad_hoc_purchase_items (id, purchase_id, product_id, quantity, unit_price_cents, remark)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.PurchaseID, item.ProductID, item.Quantity, item.UnitPriceCents, item.Remark); err != nil {
			return err
		}
	}
	return nil
}

func adHocPurchaseSelectSQL() string {
	return `
		SELECT id, no, store_id, org_node_id, kind, status, total_amount_cents,
		       reason, remark, evidence_attachments, created_by, created_at, updated_at
		FROM ad_hoc_purchases
	`
}

func scanAdHocPurchase(row repositories.Row, doc *entities.AdHocPurchase) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.StoreID,
		&doc.OrgNodeID,
		&doc.Kind,
		&doc.Status,
		&doc.TotalAmountCents,
		&doc.Reason,
		&doc.Remark,
		&doc.EvidenceAttachments,
		&doc.CreatedBy,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)
}

func loadAdHocPurchaseItems(ctx context.Context, q pgxQuerier, purchaseIDs []string) (map[string][]entities.AdHocPurchaseItem, error) {
	result := make(map[string][]entities.AdHocPurchaseItem)
	ids := trimmedStrings(purchaseIDs)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, purchase_id, product_id, quantity, unit_price_cents, remark
		FROM ad_hoc_purchase_items
		WHERE purchase_id = ANY($1::text[])
		ORDER BY purchase_id, id
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item entities.AdHocPurchaseItem
		if err := rows.Scan(&item.ID, &item.PurchaseID, &item.ProductID, &item.Quantity, &item.UnitPriceCents, &item.Remark); err != nil {
			return nil, err
		}
		result[item.PurchaseID] = append(result[item.PurchaseID], item)
	}
	return result, rows.Err()
}

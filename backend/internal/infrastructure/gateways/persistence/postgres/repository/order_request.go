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

type OrderRequestRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRequestRepository(pool *pgxpool.Pool) repositories.OrderRequest {
	return &OrderRequestRepository{pool: pool}
}

func (r *OrderRequestRepository) Create(ctx context.Context, doc *entities.OrderRequest) error {
	if doc == nil {
		return errors.New("nil order request")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertOrderRequest(ctx, tx, doc); err != nil {
		return err
	}
	if err := insertOrderRequestItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *OrderRequestRepository) Update(ctx context.Context, doc *entities.OrderRequest) error {
	if doc == nil {
		return errors.New("nil order request")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := updateOrderRequest(ctx, tx, doc); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM order_request_items WHERE request_id = $1`, doc.ID); err != nil {
		return err
	}
	if err := insertOrderRequestItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *OrderRequestRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := orderRequestSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return nil, nil
	}
	var doc entities.OrderRequest
	if err := scanOrderRequest(r.pool.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	items, err := loadOrderRequestItems(ctx, r.pool, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Items = items[doc.ID]
	return &doc, nil
}

func (r *OrderRequestRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error) {
	if limit <= 0 {
		limit = 100
	}
	query := orderRequestSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return []entities.OrderRequest{}, nil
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

	docs := make([]entities.OrderRequest, 0)
	ids := make([]string, 0)
	for rows.Next() {
		var doc entities.OrderRequest
		if err := scanOrderRequest(rows, &doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.ID)
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := loadOrderRequestItems(ctx, r.pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Items = items[docs[i].ID]
	}
	return docs, nil
}

type StoreTransferRepository struct {
	pool *pgxpool.Pool
}

func NewStoreTransferRepository(pool *pgxpool.Pool) repositories.StoreTransfer {
	return &StoreTransferRepository{pool: pool}
}

func (r *StoreTransferRepository) Create(ctx context.Context, doc *entities.StoreTransfer) error {
	if doc == nil {
		return errors.New("nil store transfer")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertStoreTransfer(ctx, tx, doc); err != nil {
		return err
	}
	if err := insertStoreTransferItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *StoreTransferRepository) Update(ctx context.Context, doc *entities.StoreTransfer) error {
	if doc == nil {
		return errors.New("nil store transfer")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := updateStoreTransfer(ctx, tx, doc); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM store_transfer_items WHERE transfer_id = $1`, doc.ID); err != nil {
		return err
	}
	if err := insertStoreTransferItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *StoreTransferRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StoreTransfer, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := storeTransferSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "from_store_id")
	if blocked {
		return nil, nil
	}
	var doc entities.StoreTransfer
	if err := scanStoreTransfer(r.pool.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	items, err := loadStoreTransferItems(ctx, r.pool, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Items = items[doc.ID]
	return &doc, nil
}

func (r *StoreTransferRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StoreTransfer, error) {
	if limit <= 0 {
		limit = 100
	}
	query := storeTransferSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "from_store_id")
	if blocked {
		return []entities.StoreTransfer{}, nil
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

	docs := make([]entities.StoreTransfer, 0)
	ids := make([]string, 0)
	for rows.Next() {
		var doc entities.StoreTransfer
		if err := scanStoreTransfer(rows, &doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.ID)
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := loadStoreTransferItems(ctx, r.pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Items = items[docs[i].ID]
	}
	return docs, nil
}

type StockDamageRepository struct {
	pool *pgxpool.Pool
}

func NewStockDamageRepository(pool *pgxpool.Pool) repositories.StockDamage {
	return &StockDamageRepository{pool: pool}
}

func (r *StockDamageRepository) Create(ctx context.Context, doc *entities.StockDamage) error {
	if doc == nil {
		return errors.New("nil stock damage")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertStockDamage(ctx, tx, doc); err != nil {
		return err
	}
	if err := insertStockDamageItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *StockDamageRepository) Update(ctx context.Context, doc *entities.StockDamage) error {
	if doc == nil {
		return errors.New("nil stock damage")
	}
	if strings.TrimSpace(doc.ID) == "" {
		return errors.New("missing id")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := updateStockDamage(ctx, tx, doc); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM stock_damage_items WHERE damage_id = $1`, doc.ID); err != nil {
		return err
	}
	if err := insertStockDamageItems(ctx, tx, doc.Items); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *StockDamageRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StockDamage, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := stockDamageSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return nil, nil
	}
	var doc entities.StockDamage
	if err := scanStockDamage(r.pool.QueryRow(ctx, query, args...), &doc); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	items, err := loadStockDamageItems(ctx, r.pool, []string{doc.ID})
	if err != nil {
		return nil, err
	}
	doc.Items = items[doc.ID]
	return &doc, nil
}

func (r *StockDamageRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockDamage, error) {
	if limit <= 0 {
		limit = 100
	}
	query := stockDamageSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "store_id")
	if blocked {
		return []entities.StockDamage{}, nil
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

	docs := make([]entities.StockDamage, 0)
	ids := make([]string, 0)
	for rows.Next() {
		var doc entities.StockDamage
		if err := scanStockDamage(rows, &doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.ID)
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := loadStockDamageItems(ctx, r.pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range docs {
		docs[i].Items = items[docs[i].ID]
	}
	return docs, nil
}

func insertOrderRequest(ctx context.Context, q pgxQuerier, doc *entities.OrderRequest) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO order_requests (
			id, no, store_id, org_node_id, status, total_amount_cents, remark,
			evidence_attachments, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	return err
}

func updateOrderRequest(ctx context.Context, q pgxQuerier, doc *entities.OrderRequest) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE order_requests
		SET no = $2,
		    store_id = $3,
		    org_node_id = $4,
		    status = $5,
		    total_amount_cents = $6,
		    remark = $7,
		    evidence_attachments = $8,
		    created_by = $9,
		    created_at = $10,
		    updated_at = $11
		WHERE id = $1
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func insertOrderRequestItems(ctx context.Context, q pgxQuerier, items []entities.OrderRequestItem) error {
	for i := range items {
		item := &items[i]
		if _, err := q.Exec(ctx, `
			INSERT INTO order_request_items (id, request_id, product_id, quantity, unit_price_cents, remark)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.RequestID, item.ProductID, item.Quantity, item.UnitPriceCents, item.Remark); err != nil {
			return err
		}
	}
	return nil
}

func insertStoreTransfer(ctx context.Context, q pgxQuerier, doc *entities.StoreTransfer) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO store_transfers (
			id, no, from_store_id, to_store_id, org_node_id, status, total_amount_cents,
			remark, evidence_attachments, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, doc.ID, doc.No, doc.FromStoreID, doc.ToStoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	return err
}

func updateStoreTransfer(ctx context.Context, q pgxQuerier, doc *entities.StoreTransfer) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE store_transfers
		SET no = $2,
		    from_store_id = $3,
		    to_store_id = $4,
		    org_node_id = $5,
		    status = $6,
		    total_amount_cents = $7,
		    remark = $8,
		    evidence_attachments = $9,
		    created_by = $10,
		    created_at = $11,
		    updated_at = $12
		WHERE id = $1
	`, doc.ID, doc.No, doc.FromStoreID, doc.ToStoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func insertStoreTransferItems(ctx context.Context, q pgxQuerier, items []entities.StoreTransferItem) error {
	for i := range items {
		item := &items[i]
		if _, err := q.Exec(ctx, `
			INSERT INTO store_transfer_items (id, transfer_id, product_id, quantity, unit_price_cents, remark)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.TransferID, item.ProductID, item.Quantity, item.UnitPriceCents, item.Remark); err != nil {
			return err
		}
	}
	return nil
}

func insertStockDamage(ctx context.Context, q pgxQuerier, doc *entities.StockDamage) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO stock_damages (
			id, no, store_id, org_node_id, status, total_amount_cents, reason, remark,
			evidence_attachments, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Reason, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	return err
}

func updateStockDamage(ctx context.Context, q pgxQuerier, doc *entities.StockDamage) error {
	attachments, err := documentAttachmentsValue(doc.EvidenceAttachments)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE stock_damages
		SET no = $2,
		    store_id = $3,
		    org_node_id = $4,
		    status = $5,
		    total_amount_cents = $6,
		    reason = $7,
		    remark = $8,
		    evidence_attachments = $9,
		    created_by = $10,
		    created_at = $11,
		    updated_at = $12
		WHERE id = $1
	`, doc.ID, doc.No, doc.StoreID, doc.OrgNodeID, doc.Status, doc.TotalAmountCents, doc.Reason, doc.Remark, attachments, doc.CreatedBy, doc.CreatedAt, doc.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func insertStockDamageItems(ctx context.Context, q pgxQuerier, items []entities.StockDamageItem) error {
	for i := range items {
		item := &items[i]
		if _, err := q.Exec(ctx, `
			INSERT INTO stock_damage_items (id, damage_id, product_id, quantity, unit_price_cents, remark)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, item.ID, item.DamageID, item.ProductID, item.Quantity, item.UnitPriceCents, item.Remark); err != nil {
			return err
		}
	}
	return nil
}

func orderRequestSelectSQL() string {
	return `
		SELECT id, no, store_id, org_node_id, status, total_amount_cents, remark,
		       evidence_attachments, created_by, created_at, updated_at
		FROM order_requests
	`
}

func storeTransferSelectSQL() string {
	return `
		SELECT id, no, from_store_id, to_store_id, org_node_id, status, total_amount_cents,
		       remark, evidence_attachments, created_by, created_at, updated_at
		FROM store_transfers
	`
}

func stockDamageSelectSQL() string {
	return `
		SELECT id, no, store_id, org_node_id, status, total_amount_cents, reason, remark,
		       evidence_attachments, created_by, created_at, updated_at
		FROM stock_damages
	`
}

func scanOrderRequest(row repositories.Row, doc *entities.OrderRequest) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.StoreID,
		&doc.OrgNodeID,
		&doc.Status,
		&doc.TotalAmountCents,
		&doc.Remark,
		&doc.EvidenceAttachments,
		&doc.CreatedBy,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)
}

func scanStoreTransfer(row repositories.Row, doc *entities.StoreTransfer) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.FromStoreID,
		&doc.ToStoreID,
		&doc.OrgNodeID,
		&doc.Status,
		&doc.TotalAmountCents,
		&doc.Remark,
		&doc.EvidenceAttachments,
		&doc.CreatedBy,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)
}

func scanStockDamage(row repositories.Row, doc *entities.StockDamage) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&doc.ID,
		&doc.No,
		&doc.StoreID,
		&doc.OrgNodeID,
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

func loadOrderRequestItems(ctx context.Context, q pgxQuerier, requestIDs []string) (map[string][]entities.OrderRequestItem, error) {
	result := make(map[string][]entities.OrderRequestItem)
	ids := trimmedStrings(requestIDs)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, request_id, product_id, quantity, unit_price_cents, remark
		FROM order_request_items
		WHERE request_id = ANY($1::text[])
		ORDER BY request_id, id
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item entities.OrderRequestItem
		if err := rows.Scan(&item.ID, &item.RequestID, &item.ProductID, &item.Quantity, &item.UnitPriceCents, &item.Remark); err != nil {
			return nil, err
		}
		result[item.RequestID] = append(result[item.RequestID], item)
	}
	return result, rows.Err()
}

func loadStoreTransferItems(ctx context.Context, q pgxQuerier, transferIDs []string) (map[string][]entities.StoreTransferItem, error) {
	result := make(map[string][]entities.StoreTransferItem)
	ids := trimmedStrings(transferIDs)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, transfer_id, product_id, quantity, unit_price_cents, remark
		FROM store_transfer_items
		WHERE transfer_id = ANY($1::text[])
		ORDER BY transfer_id, id
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item entities.StoreTransferItem
		if err := rows.Scan(&item.ID, &item.TransferID, &item.ProductID, &item.Quantity, &item.UnitPriceCents, &item.Remark); err != nil {
			return nil, err
		}
		result[item.TransferID] = append(result[item.TransferID], item)
	}
	return result, rows.Err()
}

func loadStockDamageItems(ctx context.Context, q pgxQuerier, damageIDs []string) (map[string][]entities.StockDamageItem, error) {
	result := make(map[string][]entities.StockDamageItem)
	ids := trimmedStrings(damageIDs)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, `
		SELECT id, damage_id, product_id, quantity, unit_price_cents, remark
		FROM stock_damage_items
		WHERE damage_id = ANY($1::text[])
		ORDER BY damage_id, id
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item entities.StockDamageItem
		if err := rows.Scan(&item.ID, &item.DamageID, &item.ProductID, &item.Quantity, &item.UnitPriceCents, &item.Remark); err != nil {
			return nil, err
		}
		result[item.DamageID] = append(result[item.DamageID], item)
	}
	return result, rows.Err()
}

func documentAttachmentsValue(value entities.StringList) (any, error) {
	raw, err := value.Value()
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return "[]", nil
	}
	return raw, nil
}

func appendStoreScopeSQL(query string, args []any, actor *authdomain.ActorScope, column string) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	ids := trimmedStrings(actor.StoreIDs)
	if len(ids) == 0 {
		return query, args, true
	}
	args = append(args, ids)
	query += " AND " + strings.TrimSpace(column) + " = ANY($" + itoa(len(args)) + "::text[])"
	return query, args, false
}

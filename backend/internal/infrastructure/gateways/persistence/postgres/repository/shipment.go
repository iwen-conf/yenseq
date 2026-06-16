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

type ShipmentRepository struct {
	pool *pgxpool.Pool
}

func NewShipmentRepository(pool *pgxpool.Pool) repositories.Shipment {
	return &ShipmentRepository{pool: pool}
}

func (r *ShipmentRepository) Create(ctx context.Context, item *entities.Shipment) error {
	if item == nil {
		return errors.New("nil shipment")
	}
	attachments, err := documentAttachmentsValue(item.ReceiptAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO shipments (
			id, no, biz_type, biz_id, org_node_id, from_store_id, to_store_id,
			status, carrier, tracking_no, remark, allocated_by, allocated_at,
			shipped_by, shipped_at, received_by, received_at, receipt_attachments,
			received_package_count, receipt_variance, created_by, created_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23
		)
	`, item.ID, item.No, item.BizType, item.BizID, item.OrgNodeID, item.FromStoreID, item.ToStoreID, item.Status, item.Carrier, item.TrackingNo, item.Remark, item.AllocatedBy, item.AllocatedAt, item.ShippedBy, item.ShippedAt, item.ReceivedBy, item.ReceivedAt, attachments, item.ReceivedPackageCount, item.ReceiptVariance, item.CreatedBy, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *ShipmentRepository) Update(ctx context.Context, item *entities.Shipment) error {
	if item == nil {
		return errors.New("nil shipment")
	}
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("missing id")
	}
	attachments, err := documentAttachmentsValue(item.ReceiptAttachments)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE shipments
		SET no = $2,
		    biz_type = $3,
		    biz_id = $4,
		    org_node_id = $5,
		    from_store_id = $6,
		    to_store_id = $7,
		    status = $8,
		    carrier = $9,
		    tracking_no = $10,
		    remark = $11,
		    allocated_by = $12,
		    allocated_at = $13,
		    shipped_by = $14,
		    shipped_at = $15,
		    received_by = $16,
		    received_at = $17,
		    receipt_attachments = $18,
		    received_package_count = $19,
		    receipt_variance = $20,
		    created_by = $21,
		    created_at = $22,
		    updated_at = $23
		WHERE id = $1
	`, item.ID, item.No, item.BizType, item.BizID, item.OrgNodeID, item.FromStoreID, item.ToStoreID, item.Status, item.Carrier, item.TrackingNo, item.Remark, item.AllocatedBy, item.AllocatedAt, item.ShippedBy, item.ShippedAt, item.ReceivedBy, item.ReceivedAt, attachments, item.ReceivedPackageCount, item.ReceiptVariance, item.CreatedBy, item.CreatedAt, item.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("NOT_FOUND")
	}
	return nil
}

func (r *ShipmentRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := shipmentSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "to_store_id")
	if blocked {
		return nil, nil
	}
	var item entities.Shipment
	if err := scanShipment(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ShipmentRepository) GetByBiz(ctx context.Context, bizType, bizID string) (*entities.Shipment, error) {
	bizType = strings.TrimSpace(bizType)
	bizID = strings.TrimSpace(bizID)
	if bizType == "" || bizID == "" {
		return nil, nil
	}
	var item entities.Shipment
	if err := scanShipment(r.pool.QueryRow(ctx, shipmentSelectSQL()+`
		WHERE biz_type = $1 AND biz_id = $2
	`, bizType, bizID), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ShipmentRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Shipment, error) {
	if limit <= 0 {
		limit = 100
	}
	query := shipmentSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendStoreScopeSQL(query, args, actor, "to_store_id")
	if blocked {
		return []entities.Shipment{}, nil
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

	items := make([]entities.Shipment, 0)
	for rows.Next() {
		var item entities.Shipment
		if err := scanShipment(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func shipmentSelectSQL() string {
	return `
		SELECT id, no, biz_type, biz_id, org_node_id, from_store_id, to_store_id,
		       status, carrier, tracking_no, remark, allocated_by, allocated_at,
		       shipped_by, shipped_at, received_by, received_at, receipt_attachments,
		       received_package_count, receipt_variance, created_by, created_at, updated_at
		FROM shipments
	`
}

func scanShipment(row repositories.Row, item *entities.Shipment) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.No,
		&item.BizType,
		&item.BizID,
		&item.OrgNodeID,
		&item.FromStoreID,
		&item.ToStoreID,
		&item.Status,
		&item.Carrier,
		&item.TrackingNo,
		&item.Remark,
		&item.AllocatedBy,
		&item.AllocatedAt,
		&item.ShippedBy,
		&item.ShippedAt,
		&item.ReceivedBy,
		&item.ReceivedAt,
		&item.ReceiptAttachments,
		&item.ReceivedPackageCount,
		&item.ReceiptVariance,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

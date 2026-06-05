package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FreightRecordRepository struct {
	pool *pgxpool.Pool
}

func NewFreightRecordRepository(pool *pgxpool.Pool) repositories.FreightRecord {
	return &FreightRecordRepository{pool: pool}
}

func (r *FreightRecordRepository) Create(ctx context.Context, item *entities.FreightRecord) error {
	if item == nil {
		return errors.New("nil freight record")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO freight_records (
			id, no, biz_type, biz_id, org_node_id, carrier, tracking_no,
			amount_cents, payment_status, paid_at, payer_user_id, remark,
			attachment_url, created_by, created_at, updated_at, deleted_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, item.ID, item.No, item.BizType, item.BizID, item.OrgNodeID, item.Carrier, item.TrackingNo, item.AmountCents, item.PaymentStatus, item.PaidAt, item.PayerUserID, item.Remark, item.AttachmentURL, item.CreatedBy, item.CreatedAt, item.UpdatedAt, item.DeletedAt)
	return err
}

func (r *FreightRecordRepository) Update(ctx context.Context, item *entities.FreightRecord) error {
	if item == nil {
		return errors.New("nil freight record")
	}
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE freight_records
		SET no = $2,
		    biz_type = $3,
		    biz_id = $4,
		    org_node_id = $5,
		    carrier = $6,
		    tracking_no = $7,
		    amount_cents = $8,
		    payment_status = $9,
		    paid_at = $10,
		    payer_user_id = $11,
		    remark = $12,
		    attachment_url = $13,
		    created_by = $14,
		    created_at = $15,
		    updated_at = $16,
		    deleted_at = $17
		WHERE id = $1
	`, item.ID, item.No, item.BizType, item.BizID, item.OrgNodeID, item.Carrier, item.TrackingNo, item.AmountCents, item.PaymentStatus, item.PaidAt, item.PayerUserID, item.Remark, item.AttachmentURL, item.CreatedBy, item.CreatedAt, item.UpdatedAt, item.DeletedAt)
	return err
}

func (r *FreightRecordRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := freightRecordSelectSQL() + `
		WHERE deleted_at IS NULL AND id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendOrgScopeSQL(query, args, actor, "org_node_id")
	if blocked {
		return nil, nil
	}
	var item entities.FreightRecord
	if err := scanFreightRecord(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *FreightRecordRepository) List(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID, paymentStatus string, limit int) ([]entities.FreightRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	query := freightRecordSelectSQL() + `
		WHERE deleted_at IS NULL
	`
	args := make([]any, 0, 5)
	var blocked bool
	query, args, blocked = appendOrgScopeSQL(query, args, actor, "org_node_id")
	if blocked {
		return []entities.FreightRecord{}, nil
	}
	if bizType = strings.TrimSpace(bizType); bizType != "" {
		args = append(args, bizType)
		query += " AND biz_type = $" + itoa(len(args))
	}
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		args = append(args, bizID)
		query += " AND biz_id = $" + itoa(len(args))
	}
	if paymentStatus = strings.TrimSpace(paymentStatus); paymentStatus != "" {
		args = append(args, paymentStatus)
		query += " AND payment_status = $" + itoa(len(args))
	}
	args = append(args, limit)
	query += " ORDER BY created_at DESC LIMIT $" + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.FreightRecord, 0)
	for rows.Next() {
		var item entities.FreightRecord
		if err := scanFreightRecord(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *FreightRecordRepository) Summarize(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error) {
	query := `
		SELECT COUNT(*),
		       COALESCE(SUM(amount_cents), 0),
		       COALESCE(SUM(CASE WHEN payment_status = 'unpaid' THEN amount_cents ELSE 0 END), 0)
		FROM freight_records
		WHERE deleted_at IS NULL
	`
	args := make([]any, 0, 3)
	var blocked bool
	query, args, blocked = appendOrgScopeSQL(query, args, actor, "org_node_id")
	if blocked {
		return &entities.FreightSummary{}, nil
	}
	if bizType = strings.TrimSpace(bizType); bizType != "" {
		args = append(args, bizType)
		query += " AND biz_type = $" + itoa(len(args))
	}
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		args = append(args, bizID)
		query += " AND biz_id = $" + itoa(len(args))
	}
	var result entities.FreightSummary
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&result.Count, &result.TotalCents, &result.UnpaidCents); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *FreightRecordRepository) FindOverdueUnpaidByCreator(ctx context.Context, actor *authdomain.ActorScope, userID string, createdBefore time.Time, limit int) ([]entities.FreightRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	query := freightRecordSelectSQL() + `
		WHERE deleted_at IS NULL
		  AND payment_status = $1
		  AND created_by = $2
		  AND created_at <= $3
	`
	args := []any{"unpaid", strings.TrimSpace(userID), createdBefore}
	var blocked bool
	query, args, blocked = appendOrgScopeSQL(query, args, actor, "org_node_id")
	if blocked {
		return []entities.FreightRecord{}, nil
	}
	args = append(args, limit)
	query += " ORDER BY created_at ASC LIMIT $" + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.FreightRecord, 0)
	for rows.Next() {
		var item entities.FreightRecord
		if err := scanFreightRecord(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func freightRecordSelectSQL() string {
	return `
		SELECT id, no, biz_type, biz_id, org_node_id, carrier, tracking_no,
		       amount_cents, payment_status, paid_at, payer_user_id, remark,
		       attachment_url, created_by, created_at, updated_at, deleted_at
		FROM freight_records
	`
}

func scanFreightRecord(row repositories.Row, item *entities.FreightRecord) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.No,
		&item.BizType,
		&item.BizID,
		&item.OrgNodeID,
		&item.Carrier,
		&item.TrackingNo,
		&item.AmountCents,
		&item.PaymentStatus,
		&item.PaidAt,
		&item.PayerUserID,
		&item.Remark,
		&item.AttachmentURL,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	)
}

func appendOrgScopeSQL(query string, args []any, actor *authdomain.ActorScope, column string) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	ids := trimmedStrings(actor.OrgNodeIDs)
	if len(ids) == 0 {
		return query, args, true
	}
	args = append(args, ids)
	query += " AND " + strings.TrimSpace(column) + " = ANY($" + itoa(len(args)) + "::text[])"
	return query, args, false
}

type NotificationStateRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationStateRepository(pool *pgxpool.Pool) repositories.NotificationState {
	return &NotificationStateRepository{pool: pool}
}

func (r *NotificationStateRepository) Get(ctx context.Context, userID, sourceType, sourceID string) (*entities.NotificationState, error) {
	var item entities.NotificationState
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, source_type, source_id, read_at, dismissed_at, created_at
		FROM notification_states
		WHERE user_id = $1 AND source_type = $2 AND source_id = $3
	`, strings.TrimSpace(userID), strings.TrimSpace(sourceType), strings.TrimSpace(sourceID)).Scan(&item.ID, &item.UserID, &item.SourceType, &item.SourceID, &item.ReadAt, &item.DismissedAt, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *NotificationStateRepository) UpsertRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notification_states (id, user_id, source_type, source_id, read_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, source_type, source_id) DO UPDATE
		SET read_at = EXCLUDED.read_at
	`, uuid.NewString(), strings.TrimSpace(userID), strings.TrimSpace(sourceType), strings.TrimSpace(sourceID), at, at)
	return err
}

func (r *NotificationStateRepository) UpsertDismiss(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notification_states (id, user_id, source_type, source_id, dismissed_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, source_type, source_id) DO UPDATE
		SET dismissed_at = EXCLUDED.dismissed_at
	`, uuid.NewString(), strings.TrimSpace(userID), strings.TrimSpace(sourceType), strings.TrimSpace(sourceID), at, at)
	return err
}

func (r *NotificationStateRepository) MarkAllRead(ctx context.Context, userID string, items []repositories.NotificationSourceRef, at time.Time) error {
	for _, item := range items {
		if err := r.UpsertRead(ctx, userID, item.SourceType, item.SourceID, at); err != nil {
			return err
		}
	}
	return nil
}

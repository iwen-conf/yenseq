package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/persistence/scopes"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FreightRecordRepository struct {
	db *gorm.DB
}

func NewFreightRecordRepository(db *gorm.DB) repositories.FreightRecordRepository {
	return &FreightRecordRepository{db: db}
}

func (r *FreightRecordRepository) Create(ctx context.Context, item *entities.FreightRecord) error {
	if item == nil {
		return errors.New("nil freight record")
	}
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *FreightRecordRepository) Update(ctx context.Context, item *entities.FreightRecord) error {
	if item == nil {
		return errors.New("nil freight record")
	}
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *FreightRecordRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.FreightRecord
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyOrgScope(actor, "org_node_id")).
		Where("deleted_at IS NULL")
	if err := q.First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyOrgScope(actor, "org_node_id")).
		Where("deleted_at IS NULL").
		Order("created_at desc").
		Limit(limit)
	if bizType = strings.TrimSpace(bizType); bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		q = q.Where("biz_id = ?", bizID)
	}
	if paymentStatus = strings.TrimSpace(paymentStatus); paymentStatus != "" {
		q = q.Where("payment_status = ?", paymentStatus)
	}
	var items []entities.FreightRecord
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *FreightRecordRepository) Summarize(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error) {
	type row struct {
		Count       int64
		TotalCents  int64
		UnpaidCents int64
	}
	var result row
	q := r.db.WithContext(ctx).
		Model(&entities.FreightRecord{}).
		Scopes(scopes.ApplyOrgScope(actor, "org_node_id")).
		Where("deleted_at IS NULL")
	if bizType = strings.TrimSpace(bizType); bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		q = q.Where("biz_id = ?", bizID)
	}
	if err := q.Select(
		"count(*) as count, coalesce(sum(amount_cents), 0) as total_cents, coalesce(sum(case when payment_status = 'unpaid' then amount_cents else 0 end), 0) as unpaid_cents",
	).Scan(&result).Error; err != nil {
		return nil, err
	}
	return &entities.FreightSummary{
		Count:       result.Count,
		TotalCents:  result.TotalCents,
		UnpaidCents: result.UnpaidCents,
	}, nil
}

func (r *FreightRecordRepository) FindOverdueUnpaidByCreator(ctx context.Context, actor *authdomain.ActorScope, userID string, createdBefore time.Time, limit int) ([]entities.FreightRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	var items []entities.FreightRecord
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyOrgScope(actor, "org_node_id")).
		Where("deleted_at IS NULL").
		Where("payment_status = ?", "unpaid").
		Where("created_by = ?", strings.TrimSpace(userID)).
		Where("created_at <= ?", createdBefore).
		Order("created_at asc").
		Limit(limit)
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type NotificationStateRepository struct {
	db *gorm.DB
}

func NewNotificationStateRepository(db *gorm.DB) repositories.NotificationStateRepository {
	return &NotificationStateRepository{db: db}
}

func (r *NotificationStateRepository) Get(ctx context.Context, userID, sourceType, sourceID string) (*entities.NotificationState, error) {
	var item entities.NotificationState
	err := r.db.WithContext(ctx).First(&item, "user_id = ? AND source_type = ? AND source_id = ?", strings.TrimSpace(userID), strings.TrimSpace(sourceType), strings.TrimSpace(sourceID)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *NotificationStateRepository) UpsertRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	state := &entities.NotificationState{
		ID:         uuid.NewString(),
		UserID:     strings.TrimSpace(userID),
		SourceType: strings.TrimSpace(sourceType),
		SourceID:   strings.TrimSpace(sourceID),
		ReadAt:     &at,
		CreatedAt:  at,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "source_type"}, {Name: "source_id"}},
		DoUpdates: clause.Assignments(map[string]any{"read_at": at}),
	}).Create(state).Error
}

func (r *NotificationStateRepository) UpsertDismiss(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	state := &entities.NotificationState{
		ID:          uuid.NewString(),
		UserID:      strings.TrimSpace(userID),
		SourceType:  strings.TrimSpace(sourceType),
		SourceID:    strings.TrimSpace(sourceID),
		DismissedAt: &at,
		CreatedAt:   at,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "source_type"}, {Name: "source_id"}},
		DoUpdates: clause.Assignments(map[string]any{"dismissed_at": at}),
	}).Create(state).Error
}

func (r *NotificationStateRepository) MarkAllRead(ctx context.Context, userID string, items []repositories.NotificationSourceRef, at time.Time) error {
	if len(items) == 0 {
		return nil
	}
	states := make([]entities.NotificationState, 0, len(items))
	for _, item := range items {
		states = append(states, entities.NotificationState{
			ID:         uuid.NewString(),
			UserID:     strings.TrimSpace(userID),
			SourceType: strings.TrimSpace(item.SourceType),
			SourceID:   strings.TrimSpace(item.SourceID),
			ReadAt:     &at,
			CreatedAt:  at,
		})
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "source_type"}, {Name: "source_id"}},
		DoUpdates: clause.Assignments(map[string]any{"read_at": at}),
	}).Create(&states).Error
}

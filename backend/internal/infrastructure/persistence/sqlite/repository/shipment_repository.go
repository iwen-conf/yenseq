package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/persistence/scopes"
	"gorm.io/gorm"
)

type ShipmentRepository struct {
	db *gorm.DB
}

func NewShipmentRepository(db *gorm.DB) repositories.ShipmentRepository {
	return &ShipmentRepository{db: db}
}

func (r *ShipmentRepository) Create(ctx context.Context, item *entities.Shipment) error {
	if item == nil {
		return errors.New("nil shipment")
	}
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *ShipmentRepository) Update(ctx context.Context, item *entities.Shipment) error {
	if item == nil {
		return errors.New("nil shipment")
	}
	return r.db.WithContext(ctx).Updates(item).Error
}

func (r *ShipmentRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Shipment, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.Shipment
	err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "to_store_id")).
		First(&item, "id = ?", id).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ShipmentRepository) GetByBiz(ctx context.Context, bizType, bizID string) (*entities.Shipment, error) {
	if strings.TrimSpace(bizType) == "" || strings.TrimSpace(bizID) == "" {
		return nil, nil
	}
	var item entities.Shipment
	err := r.db.WithContext(ctx).
		First(&item, "biz_type = ? AND biz_id = ?", bizType, bizID).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "to_store_id")).
		Order("created_at desc, id desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.Shipment
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

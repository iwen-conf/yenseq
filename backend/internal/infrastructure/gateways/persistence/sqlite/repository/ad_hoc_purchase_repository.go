package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/support/scopes"
	"gorm.io/gorm"
)

type AdHocPurchase struct {
	db *gorm.DB
}

func NewAdHocPurchaseRepository(db *gorm.DB) repositories.AdHocPurchase {
	return &AdHocPurchase{db: db}
}

func (r *AdHocPurchase) Create(ctx context.Context, doc *entities.AdHocPurchase) error {
	if doc == nil {
		return errors.New("nil ad hoc purchase")
	}
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *AdHocPurchase) Update(ctx context.Context, doc *entities.AdHocPurchase) error {
	if doc == nil {
		return errors.New("nil ad hoc purchase")
	}
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Updates(doc).Error
}

func (r *AdHocPurchase) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AdHocPurchase, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.AdHocPurchase
	err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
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

func (r *AdHocPurchase) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AdHocPurchase, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
		Order("created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.AdHocPurchase
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

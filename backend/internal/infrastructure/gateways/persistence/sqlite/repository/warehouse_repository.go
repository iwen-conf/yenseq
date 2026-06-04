package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type Warehouse struct {
	db *gorm.DB
}

func NewWarehouseRepository(db *gorm.DB) repositories.Warehouse {
	return &Warehouse{db: db}
}

func (r *Warehouse) List(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("created_at asc").Limit(limit)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR remark LIKE ?", pattern, pattern)
	}
	var items []entities.Warehouse
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Warehouse) GetFirst(ctx context.Context) (*entities.Warehouse, error) {
	var wh entities.Warehouse
	err := r.db.WithContext(ctx).Order("created_at asc").First(&wh).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wh, nil
}

func (r *Warehouse) GetByID(ctx context.Context, id string) (*entities.Warehouse, error) {
	if id == "" {
		return nil, nil
	}
	var wh entities.Warehouse
	err := r.db.WithContext(ctx).First(&wh, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wh, nil
}

func (r *Warehouse) GetByName(ctx context.Context, name string) (*entities.Warehouse, error) {
	if name == "" {
		return nil, nil
	}
	var wh entities.Warehouse
	err := r.db.WithContext(ctx).First(&wh, "name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wh, nil
}

func (r *Warehouse) Create(ctx context.Context, wh *entities.Warehouse) error {
	if wh == nil {
		return errors.New("nil warehouse")
	}
	return r.db.WithContext(ctx).Create(wh).Error
}

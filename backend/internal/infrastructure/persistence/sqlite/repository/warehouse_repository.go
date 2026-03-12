package repository

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type WarehouseRepository struct {
	db *gorm.DB
}

func NewWarehouseRepository(db *gorm.DB) repositories.WarehouseRepository {
	return &WarehouseRepository{db: db}
}

func (r *WarehouseRepository) GetFirst(ctx context.Context) (*entities.Warehouse, error) {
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

func (r *WarehouseRepository) GetByID(ctx context.Context, id string) (*entities.Warehouse, error) {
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

func (r *WarehouseRepository) GetByName(ctx context.Context, name string) (*entities.Warehouse, error) {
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

func (r *WarehouseRepository) Create(ctx context.Context, wh *entities.Warehouse) error {
	if wh == nil {
		return errors.New("nil warehouse")
	}
	return r.db.WithContext(ctx).Create(wh).Error
}

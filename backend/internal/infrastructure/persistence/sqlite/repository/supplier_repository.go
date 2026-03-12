package repository

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type SupplierRepository struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) repositories.SupplierRepository {
	return &SupplierRepository{db: db}
}

func (r *SupplierRepository) GetByID(ctx context.Context, id string) (*entities.Supplier, error) {
	if id == "" {
		return nil, nil
	}
	var s entities.Supplier
	err := r.db.WithContext(ctx).First(&s, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *SupplierRepository) GetByName(ctx context.Context, name string) (*entities.Supplier, error) {
	if name == "" {
		return nil, nil
	}
	var s entities.Supplier
	err := r.db.WithContext(ctx).First(&s, "name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *SupplierRepository) Create(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	return r.db.WithContext(ctx).Create(s).Error
}

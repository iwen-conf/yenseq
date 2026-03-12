package repository

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (*entities.Product, error) {
	if id == "" {
		return nil, nil
	}
	var p entities.Product
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) GetByName(ctx context.Context, name string) (*entities.Product, error) {
	if name == "" {
		return nil, nil
	}
	var p entities.Product
	err := r.db.WithContext(ctx).First(&p, "name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) Create(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	return r.db.WithContext(ctx).Create(p).Error
}

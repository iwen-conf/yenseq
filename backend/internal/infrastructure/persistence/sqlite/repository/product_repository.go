package repository

import (
	"context"
	"errors"
	"strings"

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

func (r *ProductRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Product, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("updated_at desc, created_at desc").Limit(limit)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		q = q.Where(
			"name LIKE ? OR sku_code LIKE ? OR barcode LIKE ? OR category_name LIKE ?",
			pattern,
			pattern,
			pattern,
			pattern,
		)
	}
	var items []entities.Product
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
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

func (r *ProductRepository) GetBySKUCode(ctx context.Context, skuCode string) (*entities.Product, error) {
	if skuCode == "" {
		return nil, nil
	}
	var p entities.Product
	err := r.db.WithContext(ctx).First(&p, "sku_code = ?", skuCode).Error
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

func (r *ProductRepository) Update(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	if p.ID == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(p).Error
}

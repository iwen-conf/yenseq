package repository

import (
	"context"
	"errors"
	"strings"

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

func (r *SupplierRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("updated_at desc, created_at desc").Limit(limit)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR contact_name LIKE ? OR phone LIKE ? OR tax_no LIKE ?", pattern, pattern, pattern, pattern)
	}
	var items []entities.Supplier
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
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

func (r *SupplierRepository) Update(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	if s.ID == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(s).Error
}

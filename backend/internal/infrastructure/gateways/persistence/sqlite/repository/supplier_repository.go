package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type Supplier struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) repositories.Supplier {
	return &Supplier{db: db}
}

func (r *Supplier) List(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error) {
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

func (r *Supplier) GetByID(ctx context.Context, id string) (*entities.Supplier, error) {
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

func (r *Supplier) GetByName(ctx context.Context, name string) (*entities.Supplier, error) {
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

func (r *Supplier) Create(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *Supplier) Update(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	if s.ID == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *Supplier) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	result := r.db.WithContext(ctx).Delete(&entities.Supplier{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *Supplier) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM purchase_inbounds WHERE supplier_id = ?) +
			(SELECT COUNT(*) FROM purchase_returns WHERE supplier_id = ?) +
			(SELECT COUNT(*) FROM supplier_products WHERE supplier_id = ?) +
			(SELECT COUNT(*) FROM settlement_ledgers WHERE counterparty_type = 'SUPPLIER' AND counterparty_id = ?) +
			(SELECT COUNT(*) FROM assets WHERE supplier_id = ?)
	`, id, id, id, id, id).Scan(&count).Error
	return count, err
}

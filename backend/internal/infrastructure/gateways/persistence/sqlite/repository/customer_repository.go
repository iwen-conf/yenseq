package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type Customer struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) repositories.Customer {
	return &Customer{db: db}
}

func (r *Customer) List(ctx context.Context, limit int, keyword string) ([]entities.Customer, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("updated_at desc, created_at desc").Limit(limit)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR contact_name LIKE ? OR phone LIKE ? OR tax_no LIKE ?", pattern, pattern, pattern, pattern)
	}
	var items []entities.Customer
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Customer) GetByID(ctx context.Context, id string) (*entities.Customer, error) {
	if id == "" {
		return nil, nil
	}
	var item entities.Customer
	err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Customer) GetByName(ctx context.Context, name string) (*entities.Customer, error) {
	if name == "" {
		return nil, nil
	}
	var item entities.Customer
	err := r.db.WithContext(ctx).First(&item, "name = ?", name).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Customer) Create(ctx context.Context, c *entities.Customer) error {
	if c == nil {
		return errors.New("nil customer")
	}
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *Customer) Update(ctx context.Context, c *entities.Customer) error {
	if c == nil {
		return errors.New("nil customer")
	}
	if c.ID == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *Customer) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	result := r.db.WithContext(ctx).Delete(&entities.Customer{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *Customer) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM sales_outbounds WHERE customer_id = ?) +
			(SELECT COUNT(*) FROM sales_returns WHERE customer_id = ?) +
			(SELECT COUNT(*) FROM settlement_ledgers WHERE counterparty_type = 'CUSTOMER' AND counterparty_id = ?)
	`, id, id, id).Scan(&count).Error
	return count, err
}

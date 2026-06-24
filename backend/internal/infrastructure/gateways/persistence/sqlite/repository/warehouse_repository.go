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

func (r *Warehouse) ListByIDs(ctx context.Context, ids []string, limit int, keyword string) ([]entities.Warehouse, error) {
	ids = trimmedStrings(ids)
	if len(ids) == 0 {
		return []entities.Warehouse{}, nil
	}
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Where("id IN ?", ids).Order("created_at asc").Limit(limit)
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

func (r *Warehouse) Update(ctx context.Context, wh *entities.Warehouse) error {
	if wh == nil {
		return errors.New("nil warehouse")
	}
	return r.db.WithContext(ctx).Save(wh).Error
}

func (r *Warehouse) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	return r.db.WithContext(ctx).Delete(&entities.Warehouse{}, "id = ?", id).Error
}

func (r *Warehouse) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM stores WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM purchase_inbounds WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM purchase_returns WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM sales_outbounds WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM sales_returns WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM stock_counts WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM stock_adjusts WHERE warehouse_id = ?) +
			(SELECT COUNT(*) FROM stock_movements WHERE warehouse_id = ?)
	`, id, id, id, id, id, id, id, id).Scan(&count).Error
	return count, err
}

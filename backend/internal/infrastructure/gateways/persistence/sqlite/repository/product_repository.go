package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Product struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.Product {
	return &Product{db: db}
}

func (r *Product) List(ctx context.Context, limit int, keyword string) ([]entities.Product, error) {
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

func (r *Product) GetByID(ctx context.Context, id string) (*entities.Product, error) {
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

func (r *Product) GetByName(ctx context.Context, name string) (*entities.Product, error) {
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

func (r *Product) GetBySKUCode(ctx context.Context, skuCode string) (*entities.Product, error) {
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

func (r *Product) GetByBarcode(ctx context.Context, barcode string) (*entities.Product, error) {
	if barcode == "" {
		return nil, nil
	}
	var p entities.Product
	err := r.db.WithContext(ctx).First(&p, "barcode = ?", barcode).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *Product) CountByCategoryID(ctx context.Context, categoryID string) (int64, error) {
	categoryID = strings.TrimSpace(categoryID)
	if categoryID == "" {
		return 0, nil
	}
	var count int64
	if err := r.db.WithContext(ctx).Model(&entities.Product{}).
		Where("category_id = ?", categoryID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Product) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT SUM(cnt) FROM (
			SELECT COUNT(*) AS cnt FROM purchase_inbound_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM purchase_return_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM sales_outbound_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM sales_return_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM stock_count_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM stock_adjust_lines WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM stock_movements WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM order_request_items WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM store_transfer_items WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM stock_damage_items WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM ad_hoc_purchase_items WHERE product_id = ?
			UNION ALL SELECT COUNT(*) FROM supplier_products WHERE product_id = ?
		)
	`, id, id, id, id, id, id, id, id, id, id, id, id).Scan(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Product) Create(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	return runWithSQLiteRetry(func() error {
		return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := assignSKUIfNeeded(tx, p); err != nil {
				return err
			}
			return tx.Create(p).Error
		})
	})
}

func (r *Product) Update(ctx context.Context, p *entities.Product) error {
	if p == nil {
		return errors.New("nil product")
	}
	if p.ID == "" {
		return errors.New("missing id")
	}
	return runWithSQLiteRetry(func() error {
		return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := assignSKUIfNeeded(tx, p); err != nil {
				return err
			}
			return tx.Save(p).Error
		})
	})
}

func (r *Product) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	result := r.db.WithContext(ctx).Delete(&entities.Product{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func runWithSQLiteRetry(fn func() error) error {
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		err = fn()
		if !isSQLiteBusyError(err) {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
	}
	return err
}

func isSQLiteBusyError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") ||
		strings.Contains(message, "database table is locked") ||
		strings.Contains(message, "database is deadlocked")
}

func assignSKUIfNeeded(tx *gorm.DB, p *entities.Product) error {
	if tx == nil || p == nil {
		return nil
	}
	if strings.TrimSpace(p.SKUCode) != "" || p.CategoryID == nil || strings.TrimSpace(*p.CategoryID) == "" {
		return nil
	}

	categoryID := strings.TrimSpace(*p.CategoryID)
	var leaf entities.ProductCategory
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&leaf, "id = ?", categoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("CATEGORY_NOT_FOUND")
		}
		return err
	}

	lineage, err := loadCategoryLineage(tx, &leaf)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 5; attempt++ {
		nextSequence := leaf.SKUSequence + 1
		result := tx.Model(&entities.ProductCategory{}).
			Where("id = ? AND sku_sequence = ?", leaf.ID, leaf.SKUSequence).
			Update("sku_sequence", nextSequence)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			p.SKUCode = renderSKUCode(lineage, nextSequence)
			return nil
		}
		if err := tx.First(&leaf, "id = ?", categoryID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("CATEGORY_NOT_FOUND")
			}
			return err
		}
	}
	return errors.New("SKU_SEQUENCE_CONFLICT")
}

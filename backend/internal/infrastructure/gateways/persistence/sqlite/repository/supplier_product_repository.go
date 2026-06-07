package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type SupplierProduct struct {
	db *gorm.DB
}

func NewSupplierProductRepository(db *gorm.DB) repositories.SupplierProduct {
	return &SupplierProduct{db: db}
}

func (r *SupplierProduct) ListBySupplier(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	if supplierID == "" {
		return []entities.SupplierProduct{}, nil
	}
	if limit <= 0 {
		limit = 100
	}
	var items []entities.SupplierProduct
	err := r.db.WithContext(ctx).
		Where("supplier_id = ?", supplierID).
		Order("is_primary desc, updated_at desc, created_at desc").
		Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *SupplierProduct) GetByID(ctx context.Context, id string) (*entities.SupplierProduct, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.SupplierProduct
	err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProduct) GetBySupplierAndProduct(ctx context.Context, supplierID, productID string) (*entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	productID = strings.TrimSpace(productID)
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	var item entities.SupplierProduct
	err := r.db.WithContext(ctx).First(&item, "supplier_id = ? AND product_id = ?", supplierID, productID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProduct) FindEffective(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	productID = strings.TrimSpace(productID)
	if supplierID == "" || productID == "" {
		return nil, nil
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var item entities.SupplierProduct
	err := r.db.WithContext(ctx).
		Where("supplier_id = ? AND product_id = ? AND status = ?", supplierID, productID, "active").
		Where("(valid_from IS NULL OR valid_from <= ?) AND (valid_to IS NULL OR valid_to >= ?)", at, at).
		Order("is_primary desc, valid_from desc, updated_at desc").
		First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierProduct) Create(ctx context.Context, item *entities.SupplierProduct) error {
	if item == nil {
		return errors.New("nil supplier product")
	}
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *SupplierProduct) Update(ctx context.Context, item *entities.SupplierProduct) error {
	if item == nil {
		return errors.New("nil supplier product")
	}
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *SupplierProduct) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	result := r.db.WithContext(ctx).Delete(&entities.SupplierProduct{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *SupplierProduct) ClearPrimaryForProduct(ctx context.Context, productID, exceptID string) error {
	productID = strings.TrimSpace(productID)
	exceptID = strings.TrimSpace(exceptID)
	if productID == "" {
		return nil
	}
	q := r.db.WithContext(ctx).Model(&entities.SupplierProduct{}).
		Where("product_id = ? AND is_primary = ?", productID, true)
	if exceptID != "" {
		q = q.Where("id <> ?", exceptID)
	}
	return q.Update("is_primary", false).Error
}

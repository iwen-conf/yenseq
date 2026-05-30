package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductCategoryRepository struct {
	db *gorm.DB
}

func NewProductCategoryRepository(db *gorm.DB) repositories.ProductCategoryRepository {
	return &ProductCategoryRepository{db: db}
}

func (r *ProductCategoryRepository) List(ctx context.Context) ([]entities.ProductCategory, error) {
	var items []entities.ProductCategory
	if err := r.db.WithContext(ctx).
		Order("depth asc, path asc, name asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ProductCategoryRepository) GetByID(ctx context.Context, id string) (*entities.ProductCategory, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.ProductCategory
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductCategoryRepository) GetByName(ctx context.Context, name string) (*entities.ProductCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var item entities.ProductCategory
	if err := r.db.WithContext(ctx).
		Order("depth asc, created_at asc").
		First(&item, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductCategoryRepository) GetByParentAndCode(ctx context.Context, parentID *string, code string) (*entities.ProductCategory, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var item entities.ProductCategory
	q := r.db.WithContext(ctx)
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", strings.TrimSpace(*parentID))
	}
	if err := q.First(&item, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductCategoryRepository) ListChildren(ctx context.Context, parentID *string) ([]entities.ProductCategory, error) {
	var items []entities.ProductCategory
	q := r.db.WithContext(ctx).Order("name asc")
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", strings.TrimSpace(*parentID))
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ProductCategoryRepository) Create(ctx context.Context, category *entities.ProductCategory) error {
	if category == nil {
		return errors.New("nil product category")
	}
	return r.db.WithContext(ctx).Create(category).Error
}

func (r *ProductCategoryRepository) Update(ctx context.Context, category *entities.ProductCategory) error {
	if category == nil {
		return errors.New("nil product category")
	}
	if strings.TrimSpace(category.ID) == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Save(category).Error
}

func (r *ProductCategoryRepository) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("missing id")
	}
	return r.db.WithContext(ctx).Delete(&entities.ProductCategory{}, "id = ?", id).Error
}

func (r *ProductCategoryRepository) PeekNextSKU(ctx context.Context, categoryID string) (string, error) {
	return r.buildNextSKU(ctx, categoryID, false)
}

func (r *ProductCategoryRepository) NextSKU(ctx context.Context, categoryID string) (string, error) {
	return r.buildNextSKU(ctx, categoryID, true)
}

func (r *ProductCategoryRepository) buildNextSKU(ctx context.Context, categoryID string, consume bool) (string, error) {
	if strings.TrimSpace(categoryID) == "" {
		return "", errors.New("CATEGORY_ID_REQUIRED")
	}

	var code string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var leaf entities.ProductCategory
		locking := clause.Locking{Strength: "UPDATE"}
		if err := tx.Clauses(locking).First(&leaf, "id = ?", categoryID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("CATEGORY_NOT_FOUND")
			}
			return err
		}

		lineage, err := loadCategoryLineage(tx, &leaf)
		if err != nil {
			return err
		}
		nextSequence := leaf.SKUSequence + 1
		code = renderSKUCode(lineage, nextSequence)
		if !consume {
			return nil
		}
		if err := tx.Model(&entities.ProductCategory{}).
			Where("id = ?", leaf.ID).
			Update("sku_sequence", nextSequence).Error; err != nil {
			return err
		}
		return nil
	})
	return code, err
}

func loadCategoryLineage(tx *gorm.DB, leaf *entities.ProductCategory) ([]entities.ProductCategory, error) {
	if leaf == nil {
		return nil, errors.New("nil leaf category")
	}
	lineage := []entities.ProductCategory{*leaf}
	current := leaf
	for current.ParentID != nil && strings.TrimSpace(*current.ParentID) != "" {
		var parent entities.ProductCategory
		if err := tx.First(&parent, "id = ?", strings.TrimSpace(*current.ParentID)).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("CATEGORY_PARENT_NOT_FOUND")
			}
			return nil, err
		}
		lineage = append([]entities.ProductCategory{parent}, lineage...)
		current = &parent
	}
	return lineage, nil
}

func renderSKUCode(lineage []entities.ProductCategory, nextSequence int) string {
	if len(lineage) == 0 {
		return ""
	}
	parts := make([]string, 0, len(lineage)+1)
	separator := "-"
	padding := 4
	for _, item := range lineage {
		if strings.TrimSpace(item.SKUSeparator) != "" {
			separator = item.SKUSeparator
		}
		if item.SKUPadding > 0 {
			padding = item.SKUPadding
		}
		prefix := strings.TrimSpace(item.CodingPrefix)
		if prefix == "" {
			prefix = strings.ToUpper(strings.TrimSpace(item.Code))
		}
		if prefix != "" {
			parts = append(parts, prefix)
		}
	}
	parts = append(parts, fmt.Sprintf("%0*d", padding, nextSequence))
	return strings.Join(parts, separator)
}

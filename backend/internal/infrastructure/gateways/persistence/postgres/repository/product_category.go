package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductCategoryRepository struct {
	pool *pgxpool.Pool
}

func NewProductCategoryRepository(pool *pgxpool.Pool) repositories.ProductCategory {
	return &ProductCategoryRepository{pool: pool}
}

func (r *ProductCategoryRepository) List(ctx context.Context) ([]entities.ProductCategory, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		ORDER BY depth ASC, path ASC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProductCategories(rows)
}

func (r *ProductCategoryRepository) GetByID(ctx context.Context, id string) (*entities.ProductCategory, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.ProductCategory
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE id = $1
	`, id).Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.Path, &item.Depth, &item.CodingPrefix, &item.SKUSequence, &item.SKUPadding, &item.SKUSeparator, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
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
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE name = $1
		ORDER BY depth ASC, created_at ASC
		LIMIT 1
	`, name).Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.Path, &item.Depth, &item.CodingPrefix, &item.SKUSequence, &item.SKUPadding, &item.SKUSeparator, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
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
	var err error
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		err = r.pool.QueryRow(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE parent_id IS NULL AND code = $1
		`, code).Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.Path, &item.Depth, &item.CodingPrefix, &item.SKUSequence, &item.SKUPadding, &item.SKUSeparator, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	} else {
		err = r.pool.QueryRow(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE parent_id = $1 AND code = $2
		`, strings.TrimSpace(*parentID), code).Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.Path, &item.Depth, &item.CodingPrefix, &item.SKUSequence, &item.SKUPadding, &item.SKUSeparator, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	}
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *ProductCategoryRepository) ListChildren(ctx context.Context, parentID *string) ([]entities.ProductCategory, error) {
	var rows pgx.Rows
	var err error
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		rows, err = r.pool.Query(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE parent_id IS NULL
			ORDER BY name ASC
		`)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE parent_id = $1
			ORDER BY name ASC
		`, strings.TrimSpace(*parentID))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProductCategories(rows)
}

func (r *ProductCategoryRepository) Create(ctx context.Context, category *entities.ProductCategory) error {
	if category == nil {
		return errors.New("nil product category")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO product_categories (id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, category.ID, category.ParentID, category.Code, category.Name, category.Path, category.Depth, category.CodingPrefix, category.SKUSequence, category.SKUPadding, category.SKUSeparator, category.Status, category.CreatedAt, category.UpdatedAt)
	return err
}

func (r *ProductCategoryRepository) Update(ctx context.Context, category *entities.ProductCategory) error {
	if category == nil {
		return errors.New("nil product category")
	}
	if strings.TrimSpace(category.ID) == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE product_categories
		SET parent_id = $2,
		    code = $3,
		    name = $4,
		    path = $5,
		    depth = $6,
		    coding_prefix = $7,
		    sku_sequence = $8,
		    sku_padding = $9,
		    sku_separator = $10,
		    status = $11,
		    updated_at = $12
		WHERE id = $1
	`, category.ID, category.ParentID, category.Code, category.Name, category.Path, category.Depth, category.CodingPrefix, category.SKUSequence, category.SKUPadding, category.SKUSeparator, category.Status, category.UpdatedAt)
	return err
}

func (r *ProductCategoryRepository) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM product_categories WHERE id = $1`, id)
	return err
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
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var leaf entities.ProductCategory
	if err := tx.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE id = $1
		FOR UPDATE
	`, categoryID).Scan(&leaf.ID, &leaf.ParentID, &leaf.Code, &leaf.Name, &leaf.Path, &leaf.Depth, &leaf.CodingPrefix, &leaf.SKUSequence, &leaf.SKUPadding, &leaf.SKUSeparator, &leaf.Status, &leaf.CreatedAt, &leaf.UpdatedAt); err != nil {
		if isNoRows(err) {
			return "", errors.New("CATEGORY_NOT_FOUND")
		}
		return "", err
	}

	lineage, err := loadProductCategoryLineage(ctx, tx, &leaf)
	if err != nil {
		return "", err
	}
	nextSequence := leaf.SKUSequence + 1
	code := renderSKUCode(lineage, nextSequence)
	if consume {
		if _, err := tx.Exec(ctx, `UPDATE product_categories SET sku_sequence = $2 WHERE id = $1`, leaf.ID, nextSequence); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return code, nil
}

func loadProductCategoryLineage(ctx context.Context, tx pgx.Tx, leaf *entities.ProductCategory) ([]entities.ProductCategory, error) {
	if leaf == nil {
		return nil, errors.New("nil leaf category")
	}
	lineage := []entities.ProductCategory{*leaf}
	current := leaf
	for current.ParentID != nil && strings.TrimSpace(*current.ParentID) != "" {
		var parent entities.ProductCategory
		if err := tx.QueryRow(ctx, `
			SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
			FROM product_categories
			WHERE id = $1
		`, strings.TrimSpace(*current.ParentID)).Scan(&parent.ID, &parent.ParentID, &parent.Code, &parent.Name, &parent.Path, &parent.Depth, &parent.CodingPrefix, &parent.SKUSequence, &parent.SKUPadding, &parent.SKUSeparator, &parent.Status, &parent.CreatedAt, &parent.UpdatedAt); err != nil {
			if isNoRows(err) {
				return nil, errors.New("CATEGORY_PARENT_NOT_FOUND")
			}
			return nil, err
		}
		lineage = append([]entities.ProductCategory{parent}, lineage...)
		current = &parent
	}
	return lineage, nil
}

func scanProductCategories(rows pgx.Rows) ([]entities.ProductCategory, error) {
	items := make([]entities.ProductCategory, 0)
	for rows.Next() {
		var item entities.ProductCategory
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.Path, &item.Depth, &item.CodingPrefix, &item.SKUSequence, &item.SKUPadding, &item.SKUSeparator, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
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

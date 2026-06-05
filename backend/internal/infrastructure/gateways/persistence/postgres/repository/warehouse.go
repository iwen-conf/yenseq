package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WarehouseRepository struct {
	pool *pgxpool.Pool
}

func NewWarehouseRepository(pool *pgxpool.Pool) repositories.Warehouse {
	return &WarehouseRepository{pool: pool}
}

func (r *WarehouseRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
	`
	args := make([]any, 0, 2)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		query += ` WHERE name ILIKE $1 OR remark ILIKE $1`
		args = append(args, pattern)
		query += ` ORDER BY created_at ASC LIMIT $2`
		args = append(args, limit)
	} else {
		query += ` ORDER BY created_at ASC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.Warehouse, 0)
	for rows.Next() {
		var item entities.Warehouse
		if err := rows.Scan(&item.ID, &item.Status, &item.Name, &item.Remark, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *WarehouseRepository) GetFirst(ctx context.Context) (*entities.Warehouse, error) {
	var item entities.Warehouse
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		ORDER BY created_at ASC
		LIMIT 1
	`).Scan(&item.ID, &item.Status, &item.Name, &item.Remark, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WarehouseRepository) GetByID(ctx context.Context, id string) (*entities.Warehouse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.Warehouse
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE id = $1
	`, id).Scan(&item.ID, &item.Status, &item.Name, &item.Remark, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WarehouseRepository) GetByName(ctx context.Context, name string) (*entities.Warehouse, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var item entities.Warehouse
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, remark, created_at, updated_at
		FROM warehouses
		WHERE name = $1
	`, name).Scan(&item.ID, &item.Status, &item.Name, &item.Remark, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *WarehouseRepository) Create(ctx context.Context, wh *entities.Warehouse) error {
	if wh == nil {
		return errors.New("nil warehouse")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO warehouses (id, status, name, remark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, wh.ID, wh.Status, wh.Name, wh.Remark, wh.CreatedAt, wh.UpdatedAt)
	return err
}

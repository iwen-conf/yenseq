package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SupplierRepository struct {
	pool *pgxpool.Pool
}

func NewSupplierRepository(pool *pgxpool.Pool) repositories.Supplier {
	return &SupplierRepository{pool: pool}
}

func (r *SupplierRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM suppliers
	`
	args := make([]any, 0, 2)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		query += ` WHERE name ILIKE $1 OR contact_name ILIKE $1 OR phone ILIKE $1 OR tax_no ILIKE $1`
		args = append(args, pattern)
		query += ` ORDER BY updated_at DESC, created_at DESC LIMIT $2`
		args = append(args, limit)
	} else {
		query += ` ORDER BY updated_at DESC, created_at DESC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.Supplier, 0)
	for rows.Next() {
		var item entities.Supplier
		if err := rows.Scan(&item.ID, &item.Status, &item.Name, &item.ContactName, &item.Phone, &item.Email, &item.Address, &item.TaxNo, &item.PaymentTermDays, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SupplierRepository) GetByID(ctx context.Context, id string) (*entities.Supplier, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.Supplier
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM suppliers
		WHERE id = $1
	`, id).Scan(&item.ID, &item.Status, &item.Name, &item.ContactName, &item.Phone, &item.Email, &item.Address, &item.TaxNo, &item.PaymentTermDays, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierRepository) GetByName(ctx context.Context, name string) (*entities.Supplier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var item entities.Supplier
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM suppliers
		WHERE name = $1
	`, name).Scan(&item.ID, &item.Status, &item.Name, &item.ContactName, &item.Phone, &item.Email, &item.Address, &item.TaxNo, &item.PaymentTermDays, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *SupplierRepository) Create(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO suppliers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, s.ID, s.Status, s.Name, s.ContactName, s.Phone, s.Email, s.Address, s.TaxNo, s.PaymentTermDays, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *SupplierRepository) Update(ctx context.Context, s *entities.Supplier) error {
	if s == nil {
		return errors.New("nil supplier")
	}
	if s.ID == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE suppliers
		SET status = $2,
		    name = $3,
		    contact_name = $4,
		    phone = $5,
		    email = $6,
		    address = $7,
		    tax_no = $8,
		    payment_term_days = $9,
		    updated_at = $10
		WHERE id = $1
	`, s.ID, s.Status, s.Name, s.ContactName, s.Phone, s.Email, s.Address, s.TaxNo, s.PaymentTermDays, s.UpdatedAt)
	return err
}

func (r *SupplierRepository) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM suppliers WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *SupplierRepository) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM purchase_inbounds WHERE supplier_id = $1) +
			(SELECT COUNT(*) FROM purchase_returns WHERE supplier_id = $1) +
			(SELECT COUNT(*) FROM supplier_products WHERE supplier_id = $1) +
			(SELECT COUNT(*) FROM settlement_ledgers WHERE counterparty_type = 'SUPPLIER' AND counterparty_id = $1) +
			(SELECT COUNT(*) FROM assets WHERE supplier_id = $1)
	`, id).Scan(&count)
	return count, err
}

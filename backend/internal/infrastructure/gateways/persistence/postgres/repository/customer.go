package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerRepository struct {
	pool *pgxpool.Pool
}

func NewCustomerRepository(pool *pgxpool.Pool) repositories.Customer {
	return &CustomerRepository{pool: pool}
}

func (r *CustomerRepository) List(ctx context.Context, limit int, keyword string) ([]entities.Customer, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM customers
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

	items := make([]entities.Customer, 0)
	for rows.Next() {
		var item entities.Customer
		if err := rows.Scan(&item.ID, &item.Status, &item.Name, &item.ContactName, &item.Phone, &item.Email, &item.Address, &item.TaxNo, &item.PaymentTermDays, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CustomerRepository) GetByID(ctx context.Context, id string) (*entities.Customer, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.Customer
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM customers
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

func (r *CustomerRepository) GetByName(ctx context.Context, name string) (*entities.Customer, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var item entities.Customer
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at
		FROM customers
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

func (r *CustomerRepository) Create(ctx context.Context, c *entities.Customer) error {
	if c == nil {
		return errors.New("nil customer")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO customers (id, status, name, contact_name, phone, email, address, tax_no, payment_term_days, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, c.ID, c.Status, c.Name, c.ContactName, c.Phone, c.Email, c.Address, c.TaxNo, c.PaymentTermDays, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *CustomerRepository) Update(ctx context.Context, c *entities.Customer) error {
	if c == nil {
		return errors.New("nil customer")
	}
	if c.ID == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE customers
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
	`, c.ID, c.Status, c.Name, c.ContactName, c.Phone, c.Email, c.Address, c.TaxNo, c.PaymentTermDays, c.UpdatedAt)
	return err
}

func (r *CustomerRepository) Delete(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM customers WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *CustomerRepository) CountReferences(ctx context.Context, id string) (int64, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, nil
	}
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM sales_outbounds WHERE customer_id = $1) +
			(SELECT COUNT(*) FROM sales_returns WHERE customer_id = $1) +
			(SELECT COUNT(*) FROM settlement_ledgers WHERE counterparty_type = 'CUSTOMER' AND counterparty_id = $1)
	`, id).Scan(&count)
	return count, err
}

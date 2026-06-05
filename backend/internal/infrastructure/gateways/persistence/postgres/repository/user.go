package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) repositories.User {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *entities.User) error {
	if u == nil {
		return errors.New("nil user")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, u.ID, u.Status, strings.ToLower(strings.TrimSpace(u.Email)), u.Nickname, u.Role, u.AuthProvider, u.OIDCSubject, u.PasswordHash, u.CreatedAt)
	return err
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (r *UserRepository) List(ctx context.Context, limit int, keyword string) ([]entities.User, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at
		FROM users
	`
	args := make([]any, 0, 2)
	if v := strings.TrimSpace(keyword); v != "" {
		like := "%" + v + "%"
		query += ` WHERE email ILIKE $1 OR nickname ILIKE $1 OR role ILIKE $1`
		args = append(args, like)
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
	items := make([]entities.User, 0)
	for rows.Next() {
		var item entities.User
		if err := rows.Scan(&item.ID, &item.Status, &item.Email, &item.Nickname, &item.Role, &item.AuthProvider, &item.OIDCSubject, &item.PasswordHash, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*entities.User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at
		FROM users
		WHERE id = $1
	`, id).Scan(&item.ID, &item.Status, &item.Email, &item.Nickname, &item.Role, &item.AuthProvider, &item.OIDCSubject, &item.PasswordHash, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, nil
	}
	var item entities.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at
		FROM users
		WHERE email = $1
	`, email).Scan(&item.ID, &item.Status, &item.Email, &item.Nickname, &item.Role, &item.AuthProvider, &item.OIDCSubject, &item.PasswordHash, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *UserRepository) GetByOIDCSubject(ctx context.Context, subject string) (*entities.User, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, nil
	}
	var item entities.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at
		FROM users
		WHERE oidc_subject = $1
	`, subject).Scan(&item.ID, &item.Status, &item.Email, &item.Nickname, &item.Role, &item.AuthProvider, &item.OIDCSubject, &item.PasswordHash, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *UserRepository) Update(ctx context.Context, u *entities.User) error {
	if u == nil {
		return errors.New("nil user")
	}
	if strings.TrimSpace(u.ID) == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET status = $2,
		    email = $3,
		    nickname = $4,
		    role = $5,
		    auth_provider = $6,
		    oidc_subject = $7,
		    password_hash = $8
		WHERE id = $1
	`, u.ID, u.Status, u.Email, u.Nickname, u.Role, u.AuthProvider, u.OIDCSubject, u.PasswordHash)
	return err
}

func (r *UserRepository) UpdateRole(ctx context.Context, id string, role string) error {
	if id == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `UPDATE users SET role = $2 WHERE id = $1`, id, role)
	return err
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	if id == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, id, status)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	if id == "" {
		return errors.New("missing id")
	}
	_, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, passwordHash)
	return err
}

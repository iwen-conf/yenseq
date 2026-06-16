package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserIdentityBindingRepository struct {
	pool *pgxpool.Pool
}

func NewUserIdentityBindingRepository(pool *pgxpool.Pool) repositories.UserIdentityBinding {
	return &UserIdentityBindingRepository{pool: pool}
}

func (r *UserIdentityBindingRepository) Create(ctx context.Context, binding *entities.UserIdentityBinding) error {
	if binding == nil {
		return errors.New("nil user identity binding")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_identity_bindings (id, user_id, provider, subject, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, binding.ID, strings.TrimSpace(binding.UserID), normalizeIdentityPart(binding.Provider), strings.TrimSpace(binding.Subject), binding.CreatedAt)
	return err
}

func (r *UserIdentityBindingRepository) GetByProviderSubject(ctx context.Context, provider, subject string) (*entities.UserIdentityBinding, error) {
	provider = normalizeIdentityPart(provider)
	subject = strings.TrimSpace(subject)
	if provider == "" || subject == "" {
		return nil, nil
	}
	var item entities.UserIdentityBinding
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, provider, subject, created_at
		FROM user_identity_bindings
		WHERE provider = $1 AND subject = $2
	`, provider, subject).Scan(&item.ID, &item.UserID, &item.Provider, &item.Subject, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *UserIdentityBindingRepository) GetByUserProvider(ctx context.Context, userID, provider string) (*entities.UserIdentityBinding, error) {
	userID = strings.TrimSpace(userID)
	provider = normalizeIdentityPart(provider)
	if userID == "" || provider == "" {
		return nil, nil
	}
	var item entities.UserIdentityBinding
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, provider, subject, created_at
		FROM user_identity_bindings
		WHERE user_id = $1 AND provider = $2
		ORDER BY created_at ASC
		LIMIT 1
	`, userID, provider).Scan(&item.ID, &item.UserID, &item.Provider, &item.Subject, &item.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func normalizeIdentityPart(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

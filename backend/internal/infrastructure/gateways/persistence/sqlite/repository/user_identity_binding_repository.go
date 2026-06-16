package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type UserIdentityBinding struct {
	db *gorm.DB
}

func NewUserIdentityBindingRepository(db *gorm.DB) repositories.UserIdentityBinding {
	return &UserIdentityBinding{db: db}
}

func (r *UserIdentityBinding) Create(ctx context.Context, binding *entities.UserIdentityBinding) error {
	if binding == nil {
		return errors.New("nil user identity binding")
	}
	binding.Provider = normalizeIdentityPart(binding.Provider)
	binding.Subject = strings.TrimSpace(binding.Subject)
	binding.UserID = strings.TrimSpace(binding.UserID)
	return r.db.WithContext(ctx).Create(binding).Error
}

func (r *UserIdentityBinding) GetByProviderSubject(ctx context.Context, provider, subject string) (*entities.UserIdentityBinding, error) {
	provider = normalizeIdentityPart(provider)
	subject = strings.TrimSpace(subject)
	if provider == "" || subject == "" {
		return nil, nil
	}
	var item entities.UserIdentityBinding
	err := r.db.WithContext(ctx).First(&item, "provider = ? AND subject = ?", provider, subject).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *UserIdentityBinding) GetByUserProvider(ctx context.Context, userID, provider string) (*entities.UserIdentityBinding, error) {
	userID = strings.TrimSpace(userID)
	provider = normalizeIdentityPart(provider)
	if userID == "" || provider == "" {
		return nil, nil
	}
	var item entities.UserIdentityBinding
	err := r.db.WithContext(ctx).First(&item, "user_id = ? AND provider = ?", userID, provider).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func normalizeIdentityPart(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

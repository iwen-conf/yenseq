package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type UserIdentityBinding interface {
	Create(ctx context.Context, binding *entities.UserIdentityBinding) error
	GetByProviderSubject(ctx context.Context, provider, subject string) (*entities.UserIdentityBinding, error)
	GetByUserProvider(ctx context.Context, userID, provider string) (*entities.UserIdentityBinding, error)
}

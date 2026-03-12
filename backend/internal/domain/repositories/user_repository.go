package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, u *entities.User) error
	GetByID(ctx context.Context, id string) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	UpdatePassword(ctx context.Context, id string, passwordHash string) error
}

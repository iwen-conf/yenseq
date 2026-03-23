package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, u *entities.User) error
	Count(ctx context.Context) (int64, error)
	List(ctx context.Context, limit int, keyword string) ([]entities.User, error)
	GetByID(ctx context.Context, id string) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByOIDCSubject(ctx context.Context, subject string) (*entities.User, error)
	Update(ctx context.Context, u *entities.User) error
	UpdateRole(ctx context.Context, id string, role string) error
	UpdateStatus(ctx context.Context, id string, status string) error
	UpdatePassword(ctx context.Context, id string, passwordHash string) error
}

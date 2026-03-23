package useradmin

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListUsers(ctx context.Context, actorRole string, limit int, keyword string) ([]entities.User, error)
	CreateUser(ctx context.Context, actorID, actorRole string, p CreateUserParams) (*entities.User, error)
	UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error)
	UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error)
	ResetUserPassword(ctx context.Context, actorID, actorRole, targetID, nextPassword string) (*entities.User, error)
}

type CreateUserParams struct {
	Email    string
	Nickname string
	Password string
	Role     string
}

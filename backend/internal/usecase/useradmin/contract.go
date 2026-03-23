package useradmin

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListUsers(ctx context.Context, limit int, keyword string) ([]entities.User, error)
	UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error)
	UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error)
}

package useradmin

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	GetCurrentUser(ctx context.Context, userID string) (*entities.User, error)
	GetCurrentUserScope(ctx context.Context, scope *authdomain.ActorScope) (*CurrentUserScope, error)
	ListUsers(ctx context.Context, actorRole string, limit int, keyword string) ([]entities.User, error)
	CreateUser(ctx context.Context, actorID, actorRole string, p CreateUserParams) (*entities.User, error)
	UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error)
	UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error)
	ResetUserPassword(ctx context.Context, actorID, actorRole, targetID, nextPassword string) (*entities.User, error)
}

type CurrentUserScopeStoreItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CurrentUserScope struct {
	Mode           string                      `json:"mode"`
	BaseRole       string                      `json:"base_role"`
	AvailableRoles []string                    `json:"available_roles"`
	StoreIDs       []string                    `json:"store_ids"`
	OrgNodeIDs     []string                    `json:"org_node_ids"`
	Stores         []CurrentUserScopeStoreItem `json:"stores"`
}

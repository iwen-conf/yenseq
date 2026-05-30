package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type OrgNodeRepository interface {
	Create(ctx context.Context, node *entities.OrgNode) error
	GetByID(ctx context.Context, id string) (*entities.OrgNode, error)
	GetByCode(ctx context.Context, code string) (*entities.OrgNode, error)
	ListChildren(ctx context.Context, parentID string) ([]entities.OrgNode, error)
	ListSubtree(ctx context.Context, path string) ([]entities.OrgNode, error)
}

type StoreRepository interface {
	Create(ctx context.Context, store *entities.Store) error
	GetByID(ctx context.Context, id string) (*entities.Store, error)
	GetByOrgNodeID(ctx context.Context, orgNodeID string) (*entities.Store, error)
	ListByIDs(ctx context.Context, ids []string) ([]entities.Store, error)
	List(ctx context.Context) ([]entities.Store, error)
}

type UserStoreMembershipRepository interface {
	Create(ctx context.Context, membership *entities.UserStoreMembership) error
	ListByUserID(ctx context.Context, userID string) ([]entities.UserStoreMembership, error)
	ListByOrgNodeID(ctx context.Context, orgNodeID string) ([]entities.UserStoreMembership, error)
	ListByRole(ctx context.Context, role string) ([]entities.UserStoreMembership, error)
}

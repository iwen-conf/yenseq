package sqlite

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	supportscopes "cloudpsi-backend/internal/infrastructure/support/scopes"
)

func NewScopeResolver(
	users repositories.User,
	orgs repositories.OrgNode,
	stores repositories.Store,
	memberships repositories.UserStoreMembership,
) authdomain.ScopeResolver {
	return supportscopes.NewScopeResolver(users, orgs, stores, memberships)
}

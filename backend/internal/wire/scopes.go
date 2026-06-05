package wire

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	supportscopes "cloudpsi-backend/internal/infrastructure/support/scopes"
)

func newScopeResolver(repos repositorySet) authdomain.ScopeResolver {
	return supportscopes.NewScopeResolver(repos.users, repos.orgNodes, repos.stores, repos.userMemberships)
}

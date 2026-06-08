package scopes

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type ScopeResolver struct {
	users       repositories.User
	orgs        repositories.OrgNode
	stores      repositories.Store
	memberships repositories.UserStoreMembership
}

func NewScopeResolver(
	users repositories.User,
	orgs repositories.OrgNode,
	stores repositories.Store,
	memberships repositories.UserStoreMembership,
) authdomain.ScopeResolver {
	return &ScopeResolver{
		users:       users,
		orgs:        orgs,
		stores:      stores,
		memberships: memberships,
	}
}

func (r *ScopeResolver) Resolve(ctx context.Context, userID string, activeRole string) (*authdomain.ActorScope, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg}, nil
	}
	scope := &authdomain.ActorScope{
		UserID: userID,
		Mode:   authdomain.ScopeModeOrg,
	}
	if r.users == nil {
		return scope, nil
	}
	user, err := r.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return scope, nil
	}
	baseRole := strings.TrimSpace(user.Role)
	links, err := r.userMemberships(ctx, userID)
	if err != nil {
		return nil, err
	}
	available := availableRoles(baseRole, links)
	requestedRole := strings.TrimSpace(activeRole)
	if requestedRole == "" {
		requestedRole = baseRole
	}
	if requestedRole == "" && len(available) > 0 {
		requestedRole = available[0]
	}
	if requestedRole != "" && !containsRole(available, requestedRole) {
		return nil, errors.New("ROLE_NOT_AVAILABLE")
	}
	scope.BaseRole = requestedRole
	scope.AvailableRoles = available
	switch scope.BaseRole {
	case "owner", "admin", "product_lead", "operations_lead", "supply_chain_lead":
		scope.Mode = authdomain.ScopeModeGlobal
		return scope, nil
	}
	if len(links) == 0 {
		return scope, nil
	}
	orgNodeIDs := make(map[string]struct{})
	storeIDs := make(map[string]struct{})
	warehouseIDs := make(map[string]struct{})
	for _, link := range links {
		if strings.TrimSpace(link.Role) != scope.BaseRole {
			continue
		}
		if strings.TrimSpace(link.OrgNodeID) == "" {
			continue
		}
		if r.orgs == nil {
			orgNodeIDs[link.OrgNodeID] = struct{}{}
			continue
		}
		node, err := r.orgs.GetByID(ctx, link.OrgNodeID)
		if err != nil {
			return nil, err
		}
		if node == nil {
			continue
		}
		subtree, err := r.orgs.ListSubtree(ctx, node.Path)
		if err != nil {
			return nil, err
		}
		for _, item := range subtree {
			orgNodeIDs[item.ID] = struct{}{}
			if r.stores == nil {
				continue
			}
			store, err := r.stores.GetByOrgNodeID(ctx, item.ID)
			if err != nil {
				return nil, err
			}
			if store == nil {
				continue
			}
			storeIDs[store.ID] = struct{}{}
			if strings.TrimSpace(store.WarehouseID) != "" {
				warehouseIDs[store.WarehouseID] = struct{}{}
			}
		}
	}
	scope.OrgNodeIDs = sortedKeys(orgNodeIDs)
	scope.StoreIDs = sortedKeys(storeIDs)
	scope.WarehouseIDs = sortedKeys(warehouseIDs)
	return scope, nil
}

func (r *ScopeResolver) userMemberships(ctx context.Context, userID string) ([]entities.UserStoreMembership, error) {
	if r.memberships == nil {
		return nil, nil
	}
	return r.memberships.ListByUserID(ctx, userID)
}

func availableRoles(baseRole string, links []entities.UserStoreMembership) []string {
	roles := make(map[string]struct{})
	if role := strings.TrimSpace(baseRole); role != "" {
		roles[role] = struct{}{}
	}
	for _, link := range links {
		if role := strings.TrimSpace(link.Role); role != "" {
			roles[role] = struct{}{}
		}
	}
	return sortedKeys(roles)
}

func containsRole(roles []string, role string) bool {
	role = strings.TrimSpace(role)
	if role == "" {
		return false
	}
	for _, item := range roles {
		if strings.TrimSpace(item) == role {
			return true
		}
	}
	return false
}

func sortedKeys(items map[string]struct{}) []string {
	if len(items) == 0 {
		return nil
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		key = strings.TrimSpace(key)
		if key != "" {
			keys = append(keys, key)
		}
	}
	if len(keys) <= 1 {
		return keys
	}
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

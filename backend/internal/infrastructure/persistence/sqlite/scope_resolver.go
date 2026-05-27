package sqlite

import (
	"context"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
)

type ScopeResolver struct {
	users       repositories.UserRepository
	orgs        repositories.OrgNodeRepository
	stores      repositories.StoreRepository
	memberships repositories.UserStoreMembershipRepository
}

func NewScopeResolver(
	users repositories.UserRepository,
	orgs repositories.OrgNodeRepository,
	stores repositories.StoreRepository,
	memberships repositories.UserStoreMembershipRepository,
) authdomain.ScopeResolver {
	return &ScopeResolver{
		users:       users,
		orgs:        orgs,
		stores:      stores,
		memberships: memberships,
	}
}

func (r *ScopeResolver) Resolve(ctx context.Context, userID string) (*authdomain.ActorScope, error) {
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
	scope.BaseRole = strings.TrimSpace(user.Role)
	switch scope.BaseRole {
	case "owner", "admin", "product_lead", "operations_lead", "supply_chain_lead":
		scope.Mode = authdomain.ScopeModeGlobal
		return scope, nil
	}
	if r.memberships == nil {
		return scope, nil
	}
	links, err := r.memberships.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	orgNodeIDs := make(map[string]struct{})
	storeIDs := make(map[string]struct{})
	warehouseIDs := make(map[string]struct{})
	for _, link := range links {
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

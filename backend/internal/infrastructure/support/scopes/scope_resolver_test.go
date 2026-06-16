package scopes_test

import (
	"context"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqliteinfra "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	supportscopes "cloudpsi-backend/internal/infrastructure/support/scopes"
	"gorm.io/gorm"
)

func TestResolveActiveRoleFiltersMembershipScope(t *testing.T) {
	t.Parallel()

	db := openScopeResolverTestDB(t)
	now := time.Now().UTC()
	seedScopeResolverFixtures(t, db, now)

	resolver := supportscopes.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)

	scope, err := resolver.Resolve(context.Background(), "multi-role-user", "buyer")
	if err != nil {
		t.Fatalf("resolve buyer scope: %v", err)
	}
	if scope.BaseRole != "buyer" {
		t.Fatalf("expected active role buyer, got %q", scope.BaseRole)
	}
	if len(scope.AvailableRoles) != 2 || scope.AvailableRoles[0] != "buyer" || scope.AvailableRoles[1] != "store_manager" {
		t.Fatalf("unexpected available roles: %+v", scope.AvailableRoles)
	}
	if len(scope.StoreIDs) != 1 || scope.StoreIDs[0] != "store_b" {
		t.Fatalf("expected buyer scope to see only store_b, got %+v", scope.StoreIDs)
	}
	if len(scope.WarehouseIDs) != 1 || scope.WarehouseIDs[0] != "wh_b" {
		t.Fatalf("expected buyer scope to see only wh_b, got %+v", scope.WarehouseIDs)
	}
}

func TestResolveRejectsUnavailableActiveRole(t *testing.T) {
	t.Parallel()

	db := openScopeResolverTestDB(t)
	seedScopeResolverFixtures(t, db, time.Now().UTC())
	resolver := supportscopes.NewScopeResolver(
		repo.NewUserRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)

	_, err := resolver.Resolve(context.Background(), "multi-role-user", "seller")
	if err == nil || err.Error() != "ROLE_NOT_AVAILABLE" {
		t.Fatalf("expected ROLE_NOT_AVAILABLE, got %v", err)
	}
}

func openScopeResolverTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqliteinfra.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqliteinfra.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func seedScopeResolverFixtures(t *testing.T, db *gorm.DB, now time.Time) {
	t.Helper()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed fixture: %v", err)
		}
	}
	companyParent := (*string)(nil)
	regionParent := "org_company"
	storeAParent := "org_region"
	storeBParent := "org_region"
	mustCreate(&entities.OrgNode{ID: "org_company", ParentID: companyParent, Kind: "company", Code: "company", Name: "Company", Path: "/company", Depth: 0, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_region", ParentID: &regionParent, Kind: "region", Code: "region", Name: "Region", Path: "/company/region", Depth: 1, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_a", ParentID: &storeAParent, Kind: "store", Code: "store-a", Name: "Store A", Path: "/company/region/store-a", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_b", ParentID: &storeBParent, Kind: "store", Code: "store-b", Name: "Store B", Path: "/company/region/store-b", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_a", Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_b", Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.User{ID: "multi-role-user", Status: "active", Email: "multi-role@example.com", Nickname: "Multi Role", Role: "store_manager", CreatedAt: now})
	mustCreate(&entities.UserStoreMembership{ID: "link-manager-a", UserID: "multi-role-user", OrgNodeID: "org_store_a", Role: "store_manager", CreatedAt: now})
	mustCreate(&entities.UserStoreMembership{ID: "link-buyer-b", UserID: "multi-role-user", OrgNodeID: "org_store_b", Role: "buyer", CreatedAt: now})
}

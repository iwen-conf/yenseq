package bootstrap

import (
	"testing"

	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"golang.org/x/crypto/bcrypt"
)

func TestSeedSupplyChainDataUsesRepositoryBundle(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:bootstrap-seed?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	seedRepos := SupplyChainSeedRepos{
		WorkflowDefs:    repo.NewWorkflowDefinitionRepository(db),
		Warehouses:      repo.NewWarehouseRepository(db),
		Products:        repo.NewProductRepository(db),
		OrgNodes:        repo.NewOrgNodeRepository(db),
		Stores:          repo.NewStoreRepository(db),
		Users:           repo.NewUserRepository(db),
		UserMemberships: repo.NewUserStoreMembershipRepository(db),
	}
	if err := SeedSupplyChainData(t.Context(), seedRepos); err != nil {
		t.Fatalf("seed supply chain data: %v", err)
	}
	if err := SeedSupplyChainData(t.Context(), seedRepos); err != nil {
		t.Fatalf("seed supply chain data second run: %v", err)
	}

	if got, err := seedRepos.WorkflowDefs.GetActiveByCode(t.Context(), "order_request"); err != nil || got == nil {
		t.Fatalf("expected order_request workflow, got=%+v err=%v", got, err)
	}
	if got, err := seedRepos.Warehouses.GetByName(t.Context(), "总部中仓"); err != nil || got == nil {
		t.Fatalf("expected seeded warehouse, got=%+v err=%v", got, err)
	}
	if got, err := seedRepos.Products.GetByID(t.Context(), "prod_supply_cola"); err != nil || got == nil {
		t.Fatalf("expected seeded product, got=%+v err=%v", got, err)
	}
	if got, err := seedRepos.OrgNodes.GetByID(t.Context(), "org_store_a"); err != nil || got == nil {
		t.Fatalf("expected seeded org node, got=%+v err=%v", got, err)
	}
	if got, err := seedRepos.Stores.GetByID(t.Context(), "store_a"); err != nil || got == nil {
		t.Fatalf("expected seeded store, got=%+v err=%v", got, err)
	}
	if got, err := seedRepos.Users.GetByID(t.Context(), "owner_a"); err != nil || got == nil {
		t.Fatalf("expected seeded user, got=%+v err=%v", got, err)
	} else if err := bcrypt.CompareHashAndPassword([]byte(got.PasswordHash), []byte("password123")); err != nil {
		t.Fatalf("expected seeded owner password to match password123: %v", err)
	}
	memberships, err := seedRepos.UserMemberships.ListByUserID(t.Context(), "store_manager_a")
	if err != nil {
		t.Fatalf("list memberships: %v", err)
	}
	if !hasMembership(memberships, "org_store_a", "store_manager") ||
		!hasMembership(memberships, "org_store_b", "store_manager") {
		t.Fatalf("expected store manager memberships, got %+v", memberships)
	}
}

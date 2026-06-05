package wire

import (
	"context"
	"fmt"

	"cloudpsi-backend/internal/bootstrap"
)

func seedRuntimeData(ctx context.Context, deps applicationDeps, repos repositorySet) error {
	if err := deps.seedSupplyChain(ctx, supplyChainSeedRepos(repos)); err != nil {
		return fmt.Errorf("seed supply chain data failed: %w", err)
	}
	return nil
}

func supplyChainSeedRepos(repos repositorySet) bootstrap.SupplyChainSeedRepos {
	return bootstrap.SupplyChainSeedRepos{
		WorkflowDefs:    repos.workflowDefs,
		Warehouses:      repos.warehouses,
		Products:        repos.products,
		OrgNodes:        repos.orgNodes,
		Stores:          repos.stores,
		Users:           repos.users,
		UserMemberships: repos.userMemberships,
	}
}

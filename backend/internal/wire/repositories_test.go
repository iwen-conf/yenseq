package wire

import (
	"testing"

	pgrepo "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
)

func TestNewRepositorySetUsesSQLiteWhenPostgresPoolMissing(t *testing.T) {
	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})

	assertRepositorySetPopulated(t, newRepositorySet(db, nil))
	assertRepositorySetPopulated(t, newSQLiteRepositorySet(db))
}

func TestNewPostgresRepositorySetUsesPostgresAssetAndWorkflowRepositories(t *testing.T) {
	repos := newPostgresRepositorySet(nil)

	if _, ok := repos.assetCategories.(*pgrepo.AssetCategoryRepository); !ok {
		t.Fatalf("expected postgres asset category repository, got %T", repos.assetCategories)
	}
	if _, ok := repos.assets.(*pgrepo.AssetRepository); !ok {
		t.Fatalf("expected postgres asset repository, got %T", repos.assets)
	}
	if _, ok := repos.assetEvents.(*pgrepo.AssetEventRepository); !ok {
		t.Fatalf("expected postgres asset event repository, got %T", repos.assetEvents)
	}
	if _, ok := repos.assetClaims.(*pgrepo.AssetClaimRepository); !ok {
		t.Fatalf("expected postgres asset claim repository, got %T", repos.assetClaims)
	}
	if _, ok := repos.assetRepairs.(*pgrepo.AssetRepairRepository); !ok {
		t.Fatalf("expected postgres asset repair repository, got %T", repos.assetRepairs)
	}
	if _, ok := repos.assetScraps.(*pgrepo.AssetScrapRepository); !ok {
		t.Fatalf("expected postgres asset scrap repository, got %T", repos.assetScraps)
	}
	if _, ok := repos.workflowDefs.(*pgrepo.WorkflowDefinitionRepository); !ok {
		t.Fatalf("expected postgres workflow definition repository, got %T", repos.workflowDefs)
	}
	if _, ok := repos.workflowInsts.(*pgrepo.WorkflowInstanceRepository); !ok {
		t.Fatalf("expected postgres workflow instance repository, got %T", repos.workflowInsts)
	}
	if _, ok := repos.workflowTasks.(*pgrepo.WorkflowTaskRepository); !ok {
		t.Fatalf("expected postgres workflow task repository, got %T", repos.workflowTasks)
	}
}

func assertRepositorySetPopulated(t *testing.T, repos repositorySet) {
	t.Helper()

	if repos.querier == nil ||
		repos.txManager == nil ||
		repos.users == nil ||
		repos.orgNodes == nil ||
		repos.stores == nil ||
		repos.userMemberships == nil ||
		repos.warehouses == nil ||
		repos.productCategories == nil ||
		repos.products == nil ||
		repos.suppliers == nil ||
		repos.customers == nil ||
		repos.assetCategories == nil ||
		repos.assets == nil ||
		repos.assetEvents == nil ||
		repos.assetClaims == nil ||
		repos.assetRepairs == nil ||
		repos.assetScraps == nil ||
		repos.purchaseInbounds == nil ||
		repos.purchaseReturns == nil ||
		repos.salesOutbounds == nil ||
		repos.salesReturns == nil ||
		repos.stockMovements == nil ||
		repos.stockCounts == nil ||
		repos.stockAdjusts == nil ||
		repos.orderRequests == nil ||
		repos.storeTransfers == nil ||
		repos.stockDamages == nil ||
		repos.adHocPurchases == nil ||
		repos.shipments == nil ||
		repos.freightRecords == nil ||
		repos.notificationState == nil ||
		repos.settlements == nil ||
		repos.workflowDefs == nil ||
		repos.workflowInsts == nil ||
		repos.workflowTasks == nil {
		t.Fatalf("expected repository set to be fully populated: %#v", repos)
	}
}

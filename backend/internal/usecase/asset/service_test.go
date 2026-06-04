package asset

import (
	"context"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	"cloudpsi-backend/internal/usecase/workflow"
)

func newServiceWithWorkflow(t *testing.T) (*Service, context.Context) {
	t.Helper()
	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)

	now := time.Now().UTC()
	category := &entities.AssetCategory{
		ID:        "asset_cat_it",
		Code:      "IT",
		Name:      "IT",
		Path:      "/IT",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.Create(category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}

	for _, def := range []entities.WorkflowDefinition{
		{
			ID:        "wf_asset_claim",
			Code:      "asset_claim",
			Version:   1,
			Name:      "asset claim",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_claim",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
					{"id": "admin_review", "name": "管理员审", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
				},
			},
		},
		{
			ID:        "wf_asset_repair",
			Code:      "asset_repair",
			Version:   1,
			Name:      "asset repair",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_repair",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "routes": []map[string]any{{"when": "context.estimated_cost_cents > 100000", "to": "admin_review"}, {"when": "default", "to": "__end__"}}},
					{"id": "admin_review", "name": "管理员审", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
				},
			},
		},
		{
			ID:        "wf_asset_scrap",
			Code:      "asset_scrap",
			Version:   1,
			Name:      "asset scrap",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_scrap",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
					{"id": "admin_review", "name": "管理员审", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "owner_approve"},
					{"id": "owner_approve", "name": "老板审", "assignee": map[string]any{"type": "role_based", "role": "owner", "scope": "global"}, "next": "__end__"},
				},
			},
		},
	} {
		item := def
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("seed workflow def %s: %v", def.Code, err)
		}
	}

	if err := db.Create(&entities.User{ID: "admin", Status: "active", Email: "admin@test.local", Nickname: "admin", Role: "admin", CreatedAt: now}).Error; err != nil {
		t.Fatalf("seed admin user: %v", err)
	}
	if err := db.Create(&entities.UserStoreMembership{ID: "usm_admin_company", UserID: "admin", OrgNodeID: supplychaintest.OrgCompanyID, Role: "admin", CreatedAt: now}).Error; err != nil {
		t.Fatalf("seed admin membership: %v", err)
	}

	engine := workflow.NewService(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	svc := NewService(
		db,
		repo.NewAssetCategoryRepository(db),
		repo.NewAssetRepository(db),
		repo.NewAssetEventRepository(db),
		repo.NewAssetClaimRepository(db),
		repo.NewAssetRepairRepository(db),
		repo.NewAssetScrapRepository(db),
		repo.NewStoreRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewUserRepository(db),
		repo.NewSupplierRepository(db),
	).(*Service)
	svc.WithWorkflowEngine(engine)
	if wf, ok := engine.(*workflow.Service); ok {
		wf.WithCallbacks(
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				return svc.HandleWorkflowApproved(ctx, inst.BizType, inst.BizID, actorID)
			},
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				return svc.HandleWorkflowRejected(ctx, inst.BizType, inst.BizID, actorID)
			},
		)
	}
	return svc, context.Background()
}

func TestAssetClaimWorkflowApprovalAssignsHolderAndEvent(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	clerkActor := &authdomain.ActorScope{UserID: "clerk_a", BaseRole: "store_clerk", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "LAPTOP-001",
		Name:       "Laptop",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	claim, err := svc.CreateClaim(ctx, clerkActor, ClaimParams{
		AssetID:     asset.ID,
		RequesterID: clerkActor.UserID,
		Purpose:     "daily work",
	})
	if err != nil {
		t.Fatalf("create claim: %v", err)
	}
	tasks, err := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, supplychaintest.UserManagerA)
	if err != nil || len(tasks) == 0 {
		t.Fatalf("manager tasks err=%v len=%d", err, len(tasks))
	}
	if err := svc.workflow.Act(ctx, tasks[0].ID, supplychaintest.UserManagerA, "approve", "ok"); err != nil {
		t.Fatalf("manager approve: %v", err)
	}
	adminTasks, err := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, "admin")
	if err != nil || len(adminTasks) == 0 {
		t.Fatalf("admin tasks err=%v len=%d", err, len(adminTasks))
	}
	if err := svc.workflow.Act(ctx, adminTasks[0].ID, "admin", "approve", "ok"); err != nil {
		t.Fatalf("admin approve: %v", err)
	}
	got, err := svc.GetAsset(ctx, managerActor, asset.ID)
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if got == nil || got.Asset.Asset.Status != assetStatusAssigned || got.Asset.Asset.HolderUserID == nil || *got.Asset.Asset.HolderUserID != clerkActor.UserID {
		t.Fatalf("unexpected assigned asset: %+v", got)
	}
	if len(got.Events) != 1 || got.Events[0].EventType != "assigned" || got.Events[0].BizRefID != claim.ID {
		t.Fatalf("unexpected events: %+v", got.Events)
	}
}

func TestAssetPhotoAndEvidenceAttachmentsPersist(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	photoA := "/api/v1/settlements/attachments/voucher-asset-a.jpg?name=asset-a.jpg"
	photoB := "/api/v1/settlements/attachments/voucher-asset-b.jpg?name=asset-b.jpg"
	claimEvidence := "/api/v1/settlements/attachments/voucher-claim.pdf?name=claim.pdf"
	repairEvidence := "/api/v1/settlements/attachments/voucher-repair.pdf?name=repair.pdf"
	scrapEvidence := "/api/v1/settlements/attachments/voucher-scrap.pdf?name=scrap.pdf"

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:             "ATTACH-001",
		Name:             "Attached Asset",
		CategoryID:       "asset_cat_it",
		StoreID:          supplychaintest.StoreAID,
		PhotoAttachments: []string{" " + photoA + " ", photoA},
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	if len(asset.PhotoAttachments) != 1 || asset.PhotoAttachments[0] != photoA {
		t.Fatalf("unexpected created photo attachments: %+v", asset.PhotoAttachments)
	}
	updated, err := svc.UpdateAsset(ctx, adminActor, asset.ID, AssetUpdateParams{
		Name:             "Attached Asset Updated",
		PhotoAttachments: []string{photoB},
	})
	if err != nil {
		t.Fatalf("update asset: %v", err)
	}
	if len(updated.PhotoAttachments) != 1 || updated.PhotoAttachments[0] != photoB {
		t.Fatalf("unexpected updated photo attachments: %+v", updated.PhotoAttachments)
	}
	claim, err := svc.CreateClaim(ctx, managerActor, ClaimParams{
		AssetID:             asset.ID,
		RequesterID:         supplychaintest.UserManagerA,
		Purpose:             "daily work",
		EvidenceAttachments: []string{" " + claimEvidence + " ", claimEvidence},
	})
	if err != nil {
		t.Fatalf("create claim: %v", err)
	}
	if len(claim.EvidenceAttachments) != 1 || claim.EvidenceAttachments[0] != claimEvidence {
		t.Fatalf("unexpected claim evidence: %+v", claim.EvidenceAttachments)
	}
	repair, err := svc.CreateRepair(ctx, managerActor, RepairParams{
		AssetID:             asset.ID,
		RequesterID:         supplychaintest.UserManagerA,
		Problem:             "screen cracked",
		EvidenceAttachments: []string{" " + repairEvidence + " ", repairEvidence},
	})
	if err != nil {
		t.Fatalf("create repair: %v", err)
	}
	if len(repair.EvidenceAttachments) != 1 || repair.EvidenceAttachments[0] != repairEvidence {
		t.Fatalf("unexpected repair evidence: %+v", repair.EvidenceAttachments)
	}
	scrap, err := svc.CreateScrap(ctx, managerActor, ScrapParams{
		AssetID:             asset.ID,
		RequesterID:         supplychaintest.UserManagerA,
		Reason:              "obsolete",
		EvidenceAttachments: []string{" " + scrapEvidence + " ", scrapEvidence},
	})
	if err != nil {
		t.Fatalf("create scrap: %v", err)
	}
	if len(scrap.EvidenceAttachments) != 1 || scrap.EvidenceAttachments[0] != scrapEvidence {
		t.Fatalf("unexpected scrap evidence: %+v", scrap.EvidenceAttachments)
	}
}

func TestAssetRepairEscalatesAndCompleteRestoresPriorStatus(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "PRINTER-001",
		Name:       "Printer",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	repair, err := svc.CreateRepair(ctx, managerActor, RepairParams{
		AssetID:            asset.ID,
		RequesterID:        supplychaintest.UserManagerA,
		Problem:            "broken",
		EstimatedCostCents: 200000,
	})
	if err != nil {
		t.Fatalf("create repair: %v", err)
	}
	tasks, err := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, supplychaintest.UserManagerA)
	if err != nil || len(tasks) == 0 {
		t.Fatalf("manager tasks err=%v len=%d", err, len(tasks))
	}
	if err := svc.workflow.Act(ctx, tasks[0].ID, supplychaintest.UserManagerA, "approve", "ok"); err != nil {
		t.Fatalf("manager approve: %v", err)
	}
	adminTasks, err := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, "admin")
	if err != nil || len(adminTasks) == 0 {
		t.Fatalf("admin tasks err=%v len=%d", err, len(adminTasks))
	}
	if err := svc.workflow.Act(ctx, adminTasks[0].ID, "admin", "approve", "ok"); err != nil {
		t.Fatalf("admin approve: %v", err)
	}
	gotRepair, err := svc.GetRepair(ctx, managerActor, repair.ID)
	if err != nil {
		t.Fatalf("get repair: %v", err)
	}
	if gotRepair == nil || gotRepair.Status != repairStatusApproved || gotRepair.PriorAssetStatus != assetStatusInStock {
		t.Fatalf("unexpected repair after approve: %+v", gotRepair)
	}
	completed, err := svc.CompleteRepair(ctx, managerActor, repair.ID, supplychaintest.UserManagerA, 123456)
	if err != nil {
		t.Fatalf("complete repair: %v", err)
	}
	if completed.Status != repairStatusCompleted {
		t.Fatalf("unexpected completed repair: %+v", completed)
	}
	gotAsset, err := svc.GetAsset(ctx, managerActor, asset.ID)
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if gotAsset == nil || gotAsset.Asset.Asset.Status != assetStatusInStock {
		t.Fatalf("unexpected asset after repair complete: %+v", gotAsset)
	}
}

func TestAssetRepairCompleteRestoresAssignedHolder(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	clerkActor := &authdomain.ActorScope{UserID: "clerk_a", BaseRole: "store_clerk", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "PHONE-001",
		Name:       "Phone",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	claim, err := svc.CreateClaim(ctx, clerkActor, ClaimParams{
		AssetID:     asset.ID,
		RequesterID: clerkActor.UserID,
		Purpose:     "field work",
	})
	if err != nil {
		t.Fatalf("create claim: %v", err)
	}
	managerTasks, _ := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, supplychaintest.UserManagerA)
	if err := svc.workflow.Act(ctx, managerTasks[0].ID, supplychaintest.UserManagerA, "approve", "ok"); err != nil {
		t.Fatalf("manager approve: %v", err)
	}
	adminTasks, _ := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, "admin")
	if err := svc.workflow.Act(ctx, adminTasks[0].ID, "admin", "approve", "ok"); err != nil {
		t.Fatalf("admin approve claim: %v", err)
	}

	repair, err := svc.CreateRepair(ctx, clerkActor, RepairParams{
		AssetID:            asset.ID,
		RequesterID:        clerkActor.UserID,
		Problem:            "screen cracked",
		EstimatedCostCents: 200001,
	})
	if err != nil {
		t.Fatalf("create repair: %v", err)
	}
	managerTasks, _ = repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, supplychaintest.UserManagerA)
	if err := svc.workflow.Act(ctx, managerTasks[0].ID, supplychaintest.UserManagerA, "approve", "ok"); err != nil {
		t.Fatalf("manager approve repair: %v", err)
	}
	adminTasks, _ = repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, "admin")
	if err := svc.workflow.Act(ctx, adminTasks[0].ID, "admin", "approve", "ok"); err != nil {
		t.Fatalf("admin approve repair: %v", err)
	}
	if _, err := svc.CompleteRepair(ctx, clerkActor, repair.ID, clerkActor.UserID, 1000); err != nil {
		t.Fatalf("complete repair: %v", err)
	}
	gotAsset, err := svc.GetAsset(ctx, managerActor, asset.ID)
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if gotAsset == nil || gotAsset.Asset.Asset.Status != assetStatusAssigned {
		t.Fatalf("expected assigned asset after repair complete, got %+v", gotAsset)
	}
	if gotAsset.Asset.Asset.HolderUserID == nil || *gotAsset.Asset.Asset.HolderUserID != claim.RequesterID {
		t.Fatalf("expected holder to be restored, got %+v", gotAsset.Asset.Asset.HolderUserID)
	}
}

func TestAssetScrapRetiresAssetAndBlocksLaterClaim(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerActor := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	ownerActorID := supplychaintest.UserOwnerID

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "TABLET-001",
		Name:       "Tablet",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	scrap, err := svc.CreateScrap(ctx, managerActor, ScrapParams{
		AssetID:            asset.ID,
		RequesterID:        supplychaintest.UserManagerA,
		Reason:             "obsolete",
		ResidualValueCents: 100,
	})
	if err != nil {
		t.Fatalf("create scrap: %v", err)
	}
	managerTasks, _ := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, supplychaintest.UserManagerA)
	if err := svc.workflow.Act(ctx, managerTasks[0].ID, supplychaintest.UserManagerA, "approve", "ok"); err != nil {
		t.Fatalf("manager approve: %v", err)
	}
	adminTasks, _ := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, "admin")
	if err := svc.workflow.Act(ctx, adminTasks[0].ID, "admin", "approve", "ok"); err != nil {
		t.Fatalf("admin approve: %v", err)
	}
	ownerTasks, _ := repo.NewWorkflowTaskRepository(svc.db).ListPendingByCandidate(ctx, ownerActorID)
	if len(ownerTasks) == 0 {
		t.Fatalf("expected owner approval task")
	}
	if err := svc.workflow.Act(ctx, ownerTasks[0].ID, ownerActorID, "approve", "ok"); err != nil {
		t.Fatalf("owner approve: %v", err)
	}
	gotAsset, err := svc.GetAsset(ctx, managerActor, asset.ID)
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	if gotAsset == nil || gotAsset.Asset.Asset.Status != assetStatusRetired {
		t.Fatalf("unexpected retired asset: %+v", gotAsset)
	}
	_, err = svc.CreateClaim(ctx, &authdomain.ActorScope{UserID: "clerk_b", BaseRole: "store_clerk", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}, ClaimParams{
		AssetID:     asset.ID,
		RequesterID: "clerk_b",
		Purpose:     "try again",
	})
	if err == nil || !strings.Contains(err.Error(), "asset_retired") {
		t.Fatalf("expected asset_retired, got %v", err)
	}
	_ = scrap
}

func TestAssetScopeIsolation(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerA := &authdomain.ActorScope{UserID: supplychaintest.UserManagerA, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreAID}}
	managerB := &authdomain.ActorScope{UserID: supplychaintest.UserManagerB, BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{supplychaintest.StoreBID}}

	_, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "STOREA-001",
		Name:       "Store A Asset",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	items, err := svc.ListAssets(ctx, managerB, "", 100)
	if err != nil {
		t.Fatalf("list assets: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("manager B should not see store A assets: %+v", items)
	}
	itemsA, err := svc.ListAssets(ctx, managerA, "", 100)
	if err != nil {
		t.Fatalf("list assets A: %v", err)
	}
	if len(itemsA) != 1 {
		t.Fatalf("manager A should see one asset, got %+v", itemsA)
	}
}

func TestUpdateAssetRespectsReadScopeOnWritePath(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}
	managerB := &authdomain.ActorScope{
		UserID:     supplychaintest.UserManagerB,
		BaseRole:   "supply_chain_lead",
		Mode:       authdomain.ScopeModeOrg,
		StoreIDs:   []string{supplychaintest.StoreBID},
		OrgNodeIDs: []string{supplychaintest.OrgStoreBID},
	}

	asset, err := svc.CreateAsset(ctx, adminActor, AssetParams{
		Code:       "WRITE-SCOPE-001",
		Name:       "Scoped Asset",
		CategoryID: "asset_cat_it",
		StoreID:    supplychaintest.StoreAID,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	updated, err := svc.UpdateAsset(ctx, managerB, asset.ID, AssetUpdateParams{Name: "Hijacked"})
	if err == nil || !strings.Contains(err.Error(), "NOT_FOUND") {
		t.Fatalf("expected scoped update to fail with NOT_FOUND, got asset=%+v err=%v", updated, err)
	}
}

func TestAssetCategoryReparentRewritesSubtree(t *testing.T) {
	svc, ctx := newServiceWithWorkflow(t)
	adminActor := &authdomain.ActorScope{UserID: "admin", BaseRole: "admin", Mode: authdomain.ScopeModeGlobal}

	parentA, err := svc.CreateCategory(ctx, adminActor, CategoryParams{Code: "OPS", Name: "Ops"})
	if err != nil {
		t.Fatalf("create parent A: %v", err)
	}
	child, err := svc.CreateCategory(ctx, adminActor, CategoryParams{ParentID: parentA.ID, Code: "PHONE", Name: "Phone"})
	if err != nil {
		t.Fatalf("create child: %v", err)
	}
	grandchild, err := svc.CreateCategory(ctx, adminActor, CategoryParams{ParentID: child.ID, Code: "CASE", Name: "Case"})
	if err != nil {
		t.Fatalf("create grandchild: %v", err)
	}
	parentB, err := svc.CreateCategory(ctx, adminActor, CategoryParams{Code: "HQ", Name: "HQ"})
	if err != nil {
		t.Fatalf("create parent B: %v", err)
	}
	if _, err := svc.ReparentCategory(ctx, adminActor, child.ID, parentB.ID); err != nil {
		t.Fatalf("reparent child: %v", err)
	}

	repo := repo.NewAssetCategoryRepository(svc.db)
	gotChild, err := repo.GetByID(ctx, child.ID)
	if err != nil {
		t.Fatalf("reload child: %v", err)
	}
	gotGrandchild, err := repo.GetByID(ctx, grandchild.ID)
	if err != nil {
		t.Fatalf("reload grandchild: %v", err)
	}
	if gotChild == nil || gotChild.Path != "/HQ/PHONE" || gotChild.Depth != 1 {
		t.Fatalf("unexpected child after reparent: %+v", gotChild)
	}
	if gotGrandchild == nil || gotGrandchild.Path != "/HQ/PHONE/CASE" || gotGrandchild.Depth != 2 {
		t.Fatalf("unexpected grandchild after reparent: %+v", gotGrandchild)
	}
}

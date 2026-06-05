package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestUserRepositoryCreateAndLookup(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	repo := NewUserRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	subject := "oidc-subject-" + uuid.NewString()
	user := &entities.User{
		ID:           uuid.NewString(),
		Status:       "active",
		Email:        "repo-user@example.com",
		Nickname:     "repo-user",
		Role:         "owner",
		AuthProvider: "oidc",
		OIDCSubject:  &subject,
		PasswordHash: "hash",
		CreatedAt:    now,
	}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	gotByEmail, err := repo.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if gotByEmail == nil || gotByEmail.ID != user.ID || gotByEmail.Nickname != "repo-user" {
		t.Fatalf("unexpected get by email result: %+v", gotByEmail)
	}

	gotBySubject, err := repo.GetByOIDCSubject(ctx, subject)
	if err != nil {
		t.Fatalf("get by oidc subject: %v", err)
	}
	if gotBySubject == nil || gotBySubject.ID != user.ID {
		t.Fatalf("unexpected get by subject result: %+v", gotBySubject)
	}

	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
}

func TestProductRepositoryAssignsSKUFromCategorySequence(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	categoryRepo := NewProductCategoryRepository(pool)
	productRepo := NewProductRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	rootID := uuid.NewString()
	leafID := uuid.NewString()
	root := &entities.ProductCategory{
		ID:           rootID,
		Code:         "BEV",
		Name:         "Beverages",
		Path:         "/bev",
		Depth:        0,
		CodingPrefix: "BEV",
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := categoryRepo.Create(ctx, root); err != nil {
		t.Fatalf("create root category: %v", err)
	}

	leaf := &entities.ProductCategory{
		ID:           leafID,
		ParentID:     &rootID,
		Code:         "COLA",
		Name:         "Cola",
		Path:         "/bev/cola",
		Depth:        1,
		CodingPrefix: "COLA",
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := categoryRepo.Create(ctx, leaf); err != nil {
		t.Fatalf("create leaf category: %v", err)
	}

	peek, err := categoryRepo.PeekNextSKU(ctx, leafID)
	if err != nil {
		t.Fatalf("peek next sku: %v", err)
	}
	if peek != "BEV-COLA-0001" {
		t.Fatalf("expected peek sku BEV-COLA-0001, got %q", peek)
	}

	product := &entities.Product{
		ID:                        uuid.NewString(),
		Status:                    "active",
		Name:                      "Sparkling Cola",
		CategoryID:                &leafID,
		CategoryName:              leaf.Name,
		DefaultPurchasePriceCents: 320,
		DefaultSalePriceCents:     580,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}
	if err := productRepo.Create(ctx, product); err != nil {
		t.Fatalf("create product: %v", err)
	}
	if product.SKUCode != "BEV-COLA-0001" {
		t.Fatalf("expected assigned sku BEV-COLA-0001, got %q", product.SKUCode)
	}

	stored, err := productRepo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("get product: %v", err)
	}
	if stored == nil || stored.SKUCode != "BEV-COLA-0001" {
		t.Fatalf("unexpected stored product: %+v", stored)
	}

	updatedLeaf, err := categoryRepo.GetByID(ctx, leafID)
	if err != nil {
		t.Fatalf("reload category: %v", err)
	}
	if updatedLeaf == nil || updatedLeaf.SKUSequence != 1 {
		t.Fatalf("expected sku sequence 1, got %+v", updatedLeaf)
	}
}

func TestAssetRepositoriesRoundTripWithScopedReads(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	seed := seedRepositoryAssetScope(t, ctx, pool, now)

	categoryRepo := NewAssetCategoryRepository(pool)
	assetRepo := NewAssetRepository(pool)
	eventRepo := NewAssetEventRepository(pool)
	claimRepo := NewAssetClaimRepository(pool)
	repairRepo := NewAssetRepairRepository(pool)
	scrapRepo := NewAssetScrapRepository(pool)

	category := &entities.AssetCategory{
		ID:        uuid.NewString(),
		Code:      "equipment-" + uuid.NewString(),
		Name:      "Equipment",
		Path:      "/equipment",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := categoryRepo.Create(ctx, category); err != nil {
		t.Fatalf("create asset category: %v", err)
	}

	asset := &entities.Asset{
		ID:                uuid.NewString(),
		Code:              "asset-" + uuid.NewString(),
		Name:              "Inspection Laptop",
		CategoryID:        category.ID,
		OrgNodeID:         seed.orgNodeAID,
		StoreID:           &seed.storeAID,
		HolderUserID:      &seed.userID,
		Status:            "in_stock",
		PurchaseCostCents: 129900,
		SpecJSON:          entities.JSONValue{"brand": "Lenovo"},
		Remark:            "postgres asset repository test",
		PhotoAttachments:  entities.StringList{"asset-photo.png"},
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := assetRepo.Create(ctx, asset); err != nil {
		t.Fatalf("create asset: %v", err)
	}

	actorStoreA := &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{seed.storeAID}}
	actorStoreB := &authdomain.ActorScope{Mode: authdomain.ScopeModeOrg, StoreIDs: []string{seed.storeBID}}
	gotAsset, err := assetRepo.GetByID(ctx, actorStoreA, asset.ID)
	if err != nil {
		t.Fatalf("get scoped asset: %v", err)
	}
	if gotAsset == nil || gotAsset.ID != asset.ID || gotAsset.SpecJSON["brand"] != "Lenovo" || !containsString(gotAsset.PhotoAttachments, "asset-photo.png") {
		t.Fatalf("unexpected asset round trip: %+v", gotAsset)
	}
	blockedAsset, err := assetRepo.GetByID(ctx, actorStoreB, asset.ID)
	if err != nil {
		t.Fatalf("get blocked scoped asset: %v", err)
	}
	if blockedAsset != nil {
		t.Fatalf("expected scoped asset to be hidden from store B, got %+v", blockedAsset)
	}

	count, err := categoryRepo.CountActiveAssetRefs(ctx, category.ID)
	if err != nil {
		t.Fatalf("count active asset refs: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one active asset ref, got %d", count)
	}

	fromStatus := "idle"
	event := &entities.AssetEvent{
		ID:          uuid.NewString(),
		AssetID:     asset.ID,
		EventType:   "assigned",
		FromStatus:  &fromStatus,
		ToStatus:    "assigned",
		ActorUserID: seed.userID,
		BizRefType:  "AssetClaim",
		BizRefID:    "manual",
		PayloadJSON: entities.JSONValue{"source": "integration"},
		OccurredAt:  now,
	}
	if err := eventRepo.Create(ctx, event); err != nil {
		t.Fatalf("create asset event: %v", err)
	}
	events, err := eventRepo.ListByAssetID(ctx, actorStoreA, asset.ID)
	if err != nil {
		t.Fatalf("list asset events: %v", err)
	}
	if len(events) != 1 || events[0].PayloadJSON["source"] != "integration" {
		t.Fatalf("unexpected asset events: %+v", events)
	}

	returnDate := now.AddDate(0, 0, 7)
	claim := &entities.AssetClaim{
		ID:                  uuid.NewString(),
		No:                  "claim-" + uuid.NewString(),
		AssetID:             asset.ID,
		RequesterID:         seed.userID,
		OrgNodeID:           seed.orgNodeAID,
		ExpectedReturnDate:  &returnDate,
		Purpose:             "field inspection",
		EvidenceAttachments: entities.StringList{"claim-evidence.pdf"},
		Status:              "pending",
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := claimRepo.Create(ctx, claim); err != nil {
		t.Fatalf("create asset claim: %v", err)
	}
	gotClaim, err := claimRepo.GetByID(ctx, actorStoreA, claim.ID)
	if err != nil {
		t.Fatalf("get asset claim: %v", err)
	}
	if gotClaim == nil || !containsString(gotClaim.EvidenceAttachments, "claim-evidence.pdf") {
		t.Fatalf("unexpected asset claim: %+v", gotClaim)
	}

	repair := &entities.AssetRepair{
		ID:                  uuid.NewString(),
		No:                  "repair-" + uuid.NewString(),
		AssetID:             asset.ID,
		RequesterID:         seed.userID,
		OrgNodeID:           seed.orgNodeAID,
		Problem:             "screen flicker",
		Vendor:              "Repair Co",
		EstimatedCostCents:  5000,
		EvidenceAttachments: entities.StringList{"repair-evidence.pdf"},
		Status:              "draft",
		PriorAssetStatus:    asset.Status,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := repairRepo.Create(ctx, repair); err != nil {
		t.Fatalf("create asset repair: %v", err)
	}
	repairs, err := repairRepo.List(ctx, actorStoreA, "draft", 10)
	if err != nil {
		t.Fatalf("list asset repairs: %v", err)
	}
	if len(repairs) != 1 || repairs[0].ID != repair.ID || !containsString(repairs[0].EvidenceAttachments, "repair-evidence.pdf") {
		t.Fatalf("unexpected asset repairs: %+v", repairs)
	}

	scrap := &entities.AssetScrap{
		ID:                  uuid.NewString(),
		No:                  "scrap-" + uuid.NewString(),
		AssetID:             asset.ID,
		RequesterID:         seed.userID,
		OrgNodeID:           seed.orgNodeAID,
		Reason:              "obsolete",
		ResidualValueCents:  1200,
		EvidenceAttachments: entities.StringList{"scrap-evidence.pdf"},
		Status:              "draft",
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := scrapRepo.Create(ctx, scrap); err != nil {
		t.Fatalf("create asset scrap: %v", err)
	}
	gotScrap, err := scrapRepo.GetByID(ctx, actorStoreA, scrap.ID)
	if err != nil {
		t.Fatalf("get asset scrap: %v", err)
	}
	if gotScrap == nil || !containsString(gotScrap.EvidenceAttachments, "scrap-evidence.pdf") {
		t.Fatalf("unexpected asset scrap: %+v", gotScrap)
	}
}

func TestWorkflowRepositoriesRoundTrip(t *testing.T) {
	pool, cleanup := openRepositoryTestDB(t)
	t.Cleanup(cleanup)

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	seed := seedRepositoryAssetScope(t, ctx, pool, now)

	defRepo := NewWorkflowDefinitionRepository(pool)
	instRepo := NewWorkflowInstanceRepository(pool)
	taskRepo := NewWorkflowTaskRepository(pool)

	inactiveDef := &entities.WorkflowDefinition{
		ID:        uuid.NewString(),
		Code:      "asset_claim",
		Version:   1,
		Name:      "Asset Claim v1",
		BodyJSON:  entities.JSONValue{"version": 1},
		Status:    "inactive",
		CreatedAt: now,
	}
	activeDef := &entities.WorkflowDefinition{
		ID:        uuid.NewString(),
		Code:      "asset_claim",
		Version:   2,
		Name:      "Asset Claim v2",
		BodyJSON:  entities.JSONValue{"version": 2},
		Status:    "active",
		CreatedAt: now,
	}
	if err := defRepo.Create(ctx, inactiveDef); err != nil {
		t.Fatalf("create inactive workflow definition: %v", err)
	}
	if err := defRepo.Create(ctx, activeDef); err != nil {
		t.Fatalf("create active workflow definition: %v", err)
	}
	gotDef, err := defRepo.GetActiveByCode(ctx, "asset_claim")
	if err != nil {
		t.Fatalf("get active definition: %v", err)
	}
	if gotDef == nil || gotDef.ID != activeDef.ID || gotDef.BodyJSON["version"].(float64) != 2 {
		t.Fatalf("unexpected active workflow definition: %+v", gotDef)
	}

	inst := &entities.WorkflowInstance{
		ID:                 uuid.NewString(),
		DefinitionID:       activeDef.ID,
		DefinitionCode:     activeDef.Code,
		DefinitionVersion:  activeDef.Version,
		DefinitionSnapshot: activeDef.BodyJSON,
		BizType:            "asset_claim",
		BizID:              "claim-" + uuid.NewString(),
		BizOrgNodeID:       seed.orgNodeAID,
		CurrentNode:        "store_manager_review",
		Status:             "running",
		ContextJSON:        entities.JSONValue{"amount_cents": 5000},
		StartedBy:          seed.userID,
		StartedAt:          now,
	}
	if err := instRepo.Create(ctx, inst); err != nil {
		t.Fatalf("create workflow instance: %v", err)
	}
	gotInst, err := instRepo.GetByBiz(ctx, inst.BizType, inst.BizID)
	if err != nil {
		t.Fatalf("get workflow instance by biz: %v", err)
	}
	if gotInst == nil || gotInst.ID != inst.ID || gotInst.ContextJSON["amount_cents"].(float64) != 5000 {
		t.Fatalf("unexpected workflow instance: %+v", gotInst)
	}

	otherUserID := seed.otherUserID
	tasks := []entities.WorkflowTask{
		{
			ID:              uuid.NewString(),
			InstanceID:      inst.ID,
			Node:            "store_manager_review",
			AssigneeType:    "user_direct",
			AssigneeRef:     seed.userID,
			CandidateUserID: &seed.userID,
			Status:          "pending",
			CreatedAt:       now,
		},
		{
			ID:              uuid.NewString(),
			InstanceID:      inst.ID,
			Node:            "store_manager_review",
			AssigneeType:    "user_direct",
			AssigneeRef:     otherUserID,
			CandidateUserID: &otherUserID,
			Status:          "pending",
			CreatedAt:       now.Add(time.Second),
		},
	}
	if err := taskRepo.CreateBatch(ctx, tasks); err != nil {
		t.Fatalf("create workflow tasks: %v", err)
	}
	pending, err := taskRepo.ListPendingByCandidate(ctx, seed.userID)
	if err != nil {
		t.Fatalf("list pending workflow tasks: %v", err)
	}
	if len(pending) != 1 || pending[0].ID != tasks[0].ID {
		t.Fatalf("unexpected pending tasks: %+v", pending)
	}

	if err := taskRepo.UpdateStatusesByNode(ctx, inst.ID, "store_manager_review", "pending", "skipped", tasks[0].ID); err != nil {
		t.Fatalf("skip sibling workflow tasks: %v", err)
	}
	actedAt := now.Add(2 * time.Second)
	tasks[0].Status = "approved"
	tasks[0].Action = "approve"
	tasks[0].Comment = "ok"
	tasks[0].ActedBy = seed.userID
	tasks[0].ActedAt = &actedAt
	if err := taskRepo.Update(ctx, &tasks[0]); err != nil {
		t.Fatalf("update workflow task: %v", err)
	}
	allTasks, err := taskRepo.ListByInstance(ctx, inst.ID)
	if err != nil {
		t.Fatalf("list workflow tasks by instance: %v", err)
	}
	if len(allTasks) != 2 || allTasks[0].Status != "approved" || allTasks[1].Status != "skipped" {
		t.Fatalf("unexpected workflow task statuses: %+v", allTasks)
	}
}

type repositoryAssetScopeSeed struct {
	userID      string
	otherUserID string
	orgNodeAID  string
	orgNodeBID  string
	storeAID    string
	storeBID    string
}

func seedRepositoryAssetScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) repositoryAssetScopeSeed {
	t.Helper()

	userRepo := NewUserRepository(pool)
	warehouseRepo := NewWarehouseRepository(pool)
	orgRepo := NewOrgNodeRepository(pool)
	storeRepo := NewStoreRepository(pool)

	userID := uuid.NewString()
	userSubject := "repo-user-" + uuid.NewString()
	if err := userRepo.Create(ctx, &entities.User{
		ID:           userID,
		Status:       "active",
		Email:        "repo-user-" + uuid.NewString() + "@example.com",
		Nickname:     "repo-user",
		Role:         "store_manager",
		AuthProvider: "oidc",
		OIDCSubject:  &userSubject,
		PasswordHash: "hash",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	otherUserID := uuid.NewString()
	otherSubject := "repo-other-user-" + uuid.NewString()
	if err := userRepo.Create(ctx, &entities.User{
		ID:           otherUserID,
		Status:       "active",
		Email:        "repo-other-user-" + uuid.NewString() + "@example.com",
		Nickname:     "repo-other-user",
		Role:         "store_manager",
		AuthProvider: "oidc",
		OIDCSubject:  &otherSubject,
		PasswordHash: "hash",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("seed other user: %v", err)
	}

	warehouseID := uuid.NewString()
	if err := warehouseRepo.Create(ctx, &entities.Warehouse{
		ID:        warehouseID,
		Status:    "active",
		Name:      "repo-warehouse-" + uuid.NewString(),
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seed warehouse: %v", err)
	}

	orgNodeAID := uuid.NewString()
	if err := orgRepo.Create(ctx, &entities.OrgNode{
		ID:        orgNodeAID,
		Kind:      "store",
		Code:      "repo-store-a-" + uuid.NewString(),
		Name:      "Repo Store A",
		Path:      "/repo-store-a",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seed org node A: %v", err)
	}

	orgNodeBID := uuid.NewString()
	if err := orgRepo.Create(ctx, &entities.OrgNode{
		ID:        orgNodeBID,
		Kind:      "store",
		Code:      "repo-store-b-" + uuid.NewString(),
		Name:      "Repo Store B",
		Path:      "/repo-store-b",
		Depth:     0,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seed org node B: %v", err)
	}

	storeAID := uuid.NewString()
	if err := storeRepo.Create(ctx, &entities.Store{
		ID:          storeAID,
		OrgNodeID:   orgNodeAID,
		WarehouseID: warehouseID,
		Contact:     "Store A",
		Address:     "A",
		Timezone:    "Asia/Shanghai",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("seed store A: %v", err)
	}

	storeBID := uuid.NewString()
	if err := storeRepo.Create(ctx, &entities.Store{
		ID:          storeBID,
		OrgNodeID:   orgNodeBID,
		WarehouseID: warehouseID,
		Contact:     "Store B",
		Address:     "B",
		Timezone:    "Asia/Shanghai",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatalf("seed store B: %v", err)
	}

	return repositoryAssetScopeSeed{
		userID:      userID,
		otherUserID: otherUserID,
		orgNodeAID:  orgNodeAID,
		orgNodeBID:  orgNodeBID,
		storeAID:    storeAID,
		storeBID:    storeBID,
	}
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func openRepositoryTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()

	dsn := repositoryTestDBDSN(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	schema := "cloudpsi_repo_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	if _, err := conn.Exec(ctx, fmt.Sprintf("CREATE SCHEMA %s", schema)); err != nil {
		_ = conn.Close(ctx)
		t.Fatalf("create schema: %v", err)
	}
	_ = conn.Close(ctx)

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = make(map[string]string)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	migrationsDir := findRepositoryMigrationsDir(t)
	if err := postgres.ApplyMigrations(ctx, pool, migrationsDir, postgres.MigrationUp); err != nil {
		pool.Close()
		t.Fatalf("apply migrations: %v", err)
	}

	cleanup := func() {
		pool.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			_, _ = conn.Exec(ctx, fmt.Sprintf("DROP SCHEMA %s CASCADE", schema))
			_ = conn.Close(ctx)
		}
	}
	return pool, cleanup
}

func repositoryTestDBDSN(t *testing.T) string {
	t.Helper()

	if dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN")); dsn != "" {
		return dsn
	}

	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	portStr := strings.TrimSpace(os.Getenv("DB_PORT"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))

	if host == "" || user == "" || name == "" {
		t.Skip("skip db integration test: set POSTGRES_DSN or DB_HOST/DB_USER/DB_NAME")
		return ""
	}
	if portStr == "" {
		portStr = "5432"
	}
	if _, err := strconv.Atoi(portStr); err != nil {
		t.Skip("skip db integration test: invalid DB_PORT")
		return ""
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, portStr, user, password, name)
}

func findRepositoryMigrationsDir(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	for {
		candidate := filepath.Join(dir, "internal", "infrastructure", "gateways", "persistence", "postgres", "migrations", "up")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return filepath.Join(dir, "internal", "infrastructure", "gateways", "persistence", "postgres", "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("failed to find migrations dir from %s", dir)
		}
		dir = parent
	}
}

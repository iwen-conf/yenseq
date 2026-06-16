// Package supplychaintest provides shared test fixtures for the supply-chain
// extension usecases (orderrequest / storetransfer / stockdamage).
//
// It mirrors the workflow service_test fixture: an in-memory SQLite database
// is created via the production schema initializer, then seeded with a small
// organization tree (company -> region -> store A / store B), users with
// `UserStoreMembership` rows, two products, and minimal active workflow
// definitions for the three supply-chain workflows used by the tests.
package supplychaintest

import (
	"fmt"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqliteinfra "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IDs exposed for tests to reference seeded fixtures without re-declaring them.
const (
	OrgCompanyID = "org_company"
	OrgRegionID  = "org_region"
	OrgStoreAID  = "org_store_a"
	OrgStoreBID  = "org_store_b"

	StoreAID = "store_a"
	StoreBID = "store_b"

	WarehouseAID = "wh_a"
	WarehouseBID = "wh_b"

	UserOwnerID    = "owner"
	UserManagerA   = "manager_a"
	UserManagerB   = "manager_b"
	UserProduct    = "product"
	UserOperations = "operations"
	UserSupply     = "supply"

	ProductAlphaID = "prod_alpha"
	ProductBetaID  = "prod_beta"
)

// OpenDB opens an isolated in-memory SQLite database and runs the production
// schema migration. The name argument is included in the connection DSN so
// parallel tests don't share state.
func OpenDB(t *testing.T, name string) *gorm.DB {
	// 1. 调用“t.Helper”获取或更新“supplychaintest.OpenDB”的业务数据
	t.Helper()
	// 2. 调用“fmt.Sprintf”获取或更新“supplychaintest.OpenDB”的业务数据
	dsn := fmt.Sprintf("file:%s_%s?mode=memory&cache=shared", name, uuid.NewString())
	// 3. 调用“sqliteinfra.OpenDB”获取或更新“supplychaintest.OpenDB”的业务数据
	db, err := sqliteinfra.OpenDB(dsn)
	// 4. 调用“t.Fatalf”校验“supplychaintest.OpenDB”的业务前置条件或分支条件
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// 5. 调用“sqliteinfra.InitSchema”校验“supplychaintest.OpenDB”的业务前置条件或分支条件
	if err := sqliteinfra.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	// 6. 返回“supplychaintest.OpenDB”的业务处理结果
	return db
}

// Seed loads the canonical org tree, users, memberships, products and the
// workflow definitions required by the supply-chain usecase tests.
func Seed(t *testing.T, db *gorm.DB) {
	// 1. 调用“t.Helper”获取或更新“supplychaintest.Seed”的业务数据
	t.Helper()
	// 2. 调用“UTC”获取或更新“supplychaintest.Seed”的业务数据
	now := time.Now().UTC()
	// 3. 调用“t.Helper”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed create: %v", err)
		}
	}

	// 4. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.OrgNode{ID: OrgCompanyID, Kind: "company", Code: "company", Name: "Company", Path: "/company", Depth: 0, Status: "active", CreatedAt: now, UpdatedAt: now})
	// 5. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.OrgNode{ID: OrgRegionID, ParentID: stringPtr(OrgCompanyID), Kind: "region", Code: "region", Name: "Region", Path: "/company/region", Depth: 1, Status: "active", CreatedAt: now, UpdatedAt: now})
	// 6. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.OrgNode{ID: OrgStoreAID, ParentID: stringPtr(OrgRegionID), Kind: "store", Code: "store-a", Name: "Store A", Path: "/company/region/store-a", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	// 7. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.OrgNode{ID: OrgStoreBID, ParentID: stringPtr(OrgRegionID), Kind: "store", Code: "store-b", Name: "Store B", Path: "/company/region/store-b", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})

	// 8. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.Store{ID: StoreAID, OrgNodeID: OrgStoreAID, WarehouseID: WarehouseAID, Status: "active", Timezone: "Asia/Shanghai", CreatedAt: now, UpdatedAt: now})
	// 9. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.Store{ID: StoreBID, OrgNodeID: OrgStoreBID, WarehouseID: WarehouseBID, Status: "active", Timezone: "Asia/Shanghai", CreatedAt: now, UpdatedAt: now})

	// 10. 调用“mustCreate”遍历并处理“supplychaintest.Seed”的业务数据
	for _, user := range []entities.User{
		{ID: UserOwnerID, Status: "active", Email: "owner@test.local", Nickname: "owner", Role: "owner", CreatedAt: now},
		{ID: UserManagerA, Status: "active", Email: "manager_a@test.local", Nickname: "manager_a", Role: "store_manager", CreatedAt: now},
		{ID: UserManagerB, Status: "active", Email: "manager_b@test.local", Nickname: "manager_b", Role: "store_manager", CreatedAt: now},
		{ID: UserProduct, Status: "active", Email: "product@test.local", Nickname: "product", Role: "product_lead", CreatedAt: now},
		{ID: UserOperations, Status: "active", Email: "operations@test.local", Nickname: "operations", Role: "operations_lead", CreatedAt: now},
		{ID: UserSupply, Status: "active", Email: "supply@test.local", Nickname: "supply", Role: "supply_chain_lead", CreatedAt: now},
	} {
		item := user
		mustCreate(&item)
	}

	// 11. 调用“uuid.NewString”遍历并处理“supplychaintest.Seed”的业务数据
	for _, link := range []entities.UserStoreMembership{
		{ID: uuid.NewString(), UserID: UserManagerA, OrgNodeID: OrgStoreAID, Role: "store_manager", CreatedAt: now},
		{ID: uuid.NewString(), UserID: UserManagerB, OrgNodeID: OrgStoreBID, Role: "store_manager", CreatedAt: now},
		{ID: uuid.NewString(), UserID: UserOwnerID, OrgNodeID: OrgCompanyID, Role: "owner", CreatedAt: now},
		{ID: uuid.NewString(), UserID: UserProduct, OrgNodeID: OrgCompanyID, Role: "product_lead", CreatedAt: now},
		{ID: uuid.NewString(), UserID: UserOperations, OrgNodeID: OrgCompanyID, Role: "operations_lead", CreatedAt: now},
		{ID: uuid.NewString(), UserID: UserSupply, OrgNodeID: OrgCompanyID, Role: "supply_chain_lead", CreatedAt: now},
	} {
		item := link
		mustCreate(&item)
	}

	// 12. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.Product{ID: ProductAlphaID, Status: "active", Name: "Alpha", SKUCode: "SKU-ALPHA", UnitName: "ea", DefaultPurchasePriceCents: 1000, DefaultSalePriceCents: 1500, CreatedAt: now, UpdatedAt: now})
	// 13. 调用“mustCreate”获取或更新“supplychaintest.Seed”的业务数据
	mustCreate(&entities.Product{ID: ProductBetaID, Status: "active", Name: "Beta", SKUCode: "SKU-BETA", Barcode: "BAR-BETA", UnitName: "ea", DefaultPurchasePriceCents: 2000, DefaultSalePriceCents: 3000, CreatedAt: now, UpdatedAt: now})

	// 14. 调用“minimalSingleStepDefinition”遍历并处理“supplychaintest.Seed”的业务数据
	for _, def := range []entities.WorkflowDefinition{
		{ID: "wf_order_request", Code: "order_request", Version: 1, Name: "Order Request", Status: "active", CreatedAt: now, BodyJSON: minimalSingleStepDefinition("order_request_review", "店长审批", "store_manager", "same_store")},
		{ID: "wf_store_transfer", Code: "store_transfer", Version: 1, Name: "Store Transfer", Status: "active", CreatedAt: now, BodyJSON: minimalSingleStepDefinition("store_transfer_review", "店长审批调拨", "store_manager", "same_store")},
		{ID: "wf_stock_damage", Code: "stock_damage", Version: 1, Name: "Stock Damage", Status: "active", CreatedAt: now, BodyJSON: minimalSingleStepDefinition("stock_damage_review", "店长审批报损", "store_manager", "same_store")},
		{ID: "wf_ad_hoc_purchase", Code: "ad_hoc_purchase", Version: 1, Name: "Ad Hoc Purchase", Status: "active", CreatedAt: now, BodyJSON: minimalSingleStepDefinition("ad_hoc_purchase_review", "店长审批临采", "store_manager", "same_store")},
	} {
		item := def
		mustCreate(&item)
	}
}

// minimalSingleStepDefinition returns a tiny workflow definition with a single
// store_manager review node that exits on approve. The tests don't exercise
// the engine's branching here; they care that Start succeeds and that the
// callbacks fire when approve / reject is invoked.
func minimalSingleStepDefinition(nodeID, name, role, scope string) entities.JSONValue {
	// 1. 返回“supplychaintest.minimalSingleStepDefinition”的业务处理结果
	return entities.JSONValue{
		"code":       "supply_chain_test",
		"version":    1,
		"start_node": nodeID,
		"nodes": []map[string]any{
			{
				"id":       nodeID,
				"name":     name,
				"assignee": map[string]any{"type": "role_based", "role": role, "scope": scope},
				"next":     "__end__",
			},
		},
	}
}

func stringPtr(value string) *string {
	// 1. 返回“supplychaintest.stringPtr”的业务处理结果
	return &value
}

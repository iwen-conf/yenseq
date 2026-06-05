package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func BackfillLegacyProductCategories(ctx context.Context, q repositories.Querier) error {
	if q == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	rows, err := q.Query(ctx, `
		SELECT DISTINCT category_name
		FROM products
		WHERE category_name IS NOT NULL AND trim(category_name) <> ''
	`)
	if err != nil {
		return err
	}
	if rows == nil {
		return nil
	}
	defer rows.Close()

	categoryNames := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		name = strings.TrimSpace(name)
		if name != "" {
			categoryNames = append(categoryNames, name)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, name := range categoryNames {
		category, err := ensureLegacyRootProductCategory(ctx, q, name)
		if err != nil {
			return err
		}
		if err := q.Exec(ctx, `
			UPDATE products
			SET category_id = $1
			WHERE (category_id IS NULL OR trim(category_id) = '')
			  AND category_name = $2
		`, category.ID, name); err != nil {
			return err
		}
	}
	return nil
}

func ensureLegacyRootProductCategory(ctx context.Context, q repositories.Querier, name string) (*entities.ProductCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("empty category name")
	}

	var item entities.ProductCategory
	err := scanProductCategory(q.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE parent_id IS NULL AND name = $1
	`, name), &item)
	if err == nil {
		return &item, nil
	}
	if !isNoRows(err) {
		return nil, err
	}

	now := time.Now().UTC()
	code := slugifyCategoryCode(name)
	item = entities.ProductCategory{
		ID:           uuid.NewString(),
		Code:         code,
		Name:         name,
		Path:         "/" + code,
		Depth:        0,
		CodingPrefix: code,
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	var existed entities.ProductCategory
	if err := scanProductCategory(q.QueryRow(ctx, `
		SELECT id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		FROM product_categories
		WHERE parent_id IS NULL AND code = $1
	`, item.Code), &existed); err == nil {
		if existed.Name == "" {
			existed.Name = name
			existed.UpdatedAt = now
			if saveErr := q.Exec(ctx, `
				UPDATE product_categories
				SET name = $2,
				    updated_at = $3
				WHERE id = $1
			`, existed.ID, existed.Name, existed.UpdatedAt); saveErr != nil {
				return nil, saveErr
			}
		}
		return &existed, nil
	} else if !isNoRows(err) {
		return nil, err
	}

	if err := q.Exec(ctx, `
		INSERT INTO product_categories (
			id, parent_id, code, name, path, depth, coding_prefix, sku_sequence, sku_padding, sku_separator, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, item.ID, item.ParentID, item.Code, item.Name, item.Path, item.Depth, item.CodingPrefix, item.SKUSequence, item.SKUPadding, item.SKUSeparator, item.Status, item.CreatedAt, item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func scanProductCategory(row repositories.Row, item *entities.ProductCategory) error {
	if row == nil {
		return sql.ErrNoRows
	}
	return row.Scan(
		&item.ID,
		&item.ParentID,
		&item.Code,
		&item.Name,
		&item.Path,
		&item.Depth,
		&item.CodingPrefix,
		&item.SKUSequence,
		&item.SKUPadding,
		&item.SKUSeparator,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows)
}

func slugifyCategoryCode(name string) string {
	name = strings.TrimSpace(strings.ToUpper(name))
	if name == "" {
		return "CATEGORY"
	}
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	code := strings.Trim(b.String(), "-")
	if code == "" {
		return "CATEGORY"
	}
	return code
}

type SupplyChainSeedRepos struct {
	WorkflowDefs    repositories.WorkflowDefinition
	Warehouses      repositories.Warehouse
	Products        repositories.Product
	OrgNodes        repositories.OrgNode
	Stores          repositories.Store
	Users           repositories.User
	UserMemberships repositories.UserStoreMembership
}

func (r SupplyChainSeedRepos) empty() bool {
	return r.WorkflowDefs == nil &&
		r.Warehouses == nil &&
		r.Products == nil &&
		r.OrgNodes == nil &&
		r.Stores == nil &&
		r.Users == nil &&
		r.UserMemberships == nil
}

func (r SupplyChainSeedRepos) validate() error {
	switch {
	case r.WorkflowDefs == nil:
		return errors.New("missing workflow definition repository")
	case r.Warehouses == nil:
		return errors.New("missing warehouse repository")
	case r.Products == nil:
		return errors.New("missing product repository")
	case r.OrgNodes == nil:
		return errors.New("missing org node repository")
	case r.Stores == nil:
		return errors.New("missing store repository")
	case r.Users == nil:
		return errors.New("missing user repository")
	case r.UserMemberships == nil:
		return errors.New("missing user membership repository")
	default:
		return nil
	}
}

func SeedSupplyChainData(ctx context.Context, seedRepos SupplyChainSeedRepos) error {
	if seedRepos.empty() {
		return nil
	}
	if err := seedRepos.validate(); err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := seedWorkflowDefinitions(ctx, seedRepos.WorkflowDefs); err != nil {
		return err
	}
	if err := seedWarehouses(ctx, seedRepos.Warehouses); err != nil {
		return err
	}
	if err := seedProducts(ctx, seedRepos.Products); err != nil {
		return err
	}
	if err := seedOrgNodes(ctx, seedRepos.OrgNodes); err != nil {
		return err
	}
	if err := seedStores(ctx, seedRepos.Stores); err != nil {
		return err
	}
	if err := seedUsers(ctx, seedRepos.Users); err != nil {
		return err
	}
	return seedUserMemberships(ctx, seedRepos.UserMemberships)
}

func seedWorkflowDefinitions(ctx context.Context, repo repositories.WorkflowDefinition) error {
	for _, def := range supplyChainWorkflowDefinitions(time.Now().UTC()) {
		existing, err := repo.GetActiveByCode(ctx, def.Code)
		if err != nil {
			return err
		}
		if existing != nil {
			continue
		}
		item := def
		if err := repo.Create(ctx, &item); err != nil {
			return err
		}
	}
	return nil
}

func supplyChainWorkflowDefinitions(now time.Time) []entities.WorkflowDefinition {
	return []entities.WorkflowDefinition{
		{
			ID:        uuid.NewString(),
			Code:      "order_request",
			Version:   1,
			Name:      "订货需求审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "order_request",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长初审", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "biz_review"},
					{
						"id":   "biz_review",
						"name": "产品或运营业务审",
						"assignee": map[string]any{
							"type":      "role_based",
							"roles":     []string{"product_lead", "operations_lead"},
							"scope":     "global",
							"join_mode": "or",
						},
						"routes": []map[string]any{
							{"when": "context.total_amount_cents > 1000000", "to": "owner_approve"},
							{"when": "default", "to": "supply_chain_execute"},
						},
					},
					{"id": "owner_approve", "name": "金额超阈值升级老板审", "assignee": map[string]any{"type": "role_based", "role": "owner", "scope": "global"}, "next": "supply_chain_execute"},
					{"id": "supply_chain_execute", "name": "供应链执行", "assignee": map[string]any{"type": "role_based", "role": "supply_chain_lead", "scope": "global"}, "next": "__end__"},
				},
			},
		},
		{
			ID:        uuid.NewString(),
			Code:      "store_transfer",
			Version:   1,
			Name:      "store_transfer 审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON:  simpleSupplyChainWorkflowBody("store_transfer"),
		},
		{
			ID:        uuid.NewString(),
			Code:      "stock_damage",
			Version:   1,
			Name:      "stock_damage 审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON:  simpleSupplyChainWorkflowBody("stock_damage"),
		},
		{
			ID:        uuid.NewString(),
			Code:      "ad_hoc_purchase",
			Version:   1,
			Name:      "ad_hoc_purchase 审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON:  simpleSupplyChainWorkflowBody("ad_hoc_purchase"),
		},
		{
			ID:        uuid.NewString(),
			Code:      "asset_claim",
			Version:   1,
			Name:      "固定资产领用审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_claim",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
					{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
				},
			},
		},
		{
			ID:        uuid.NewString(),
			Code:      "asset_repair",
			Version:   1,
			Name:      "固定资产维修审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_repair",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "routes": []map[string]any{{"when": "context.estimated_cost_cents > 100000", "to": "admin_review"}, {"when": "default", "to": "__end__"}}},
					{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "__end__"},
				},
			},
		},
		{
			ID:        uuid.NewString(),
			Code:      "asset_scrap",
			Version:   1,
			Name:      "固定资产报废审批 v1",
			Status:    "active",
			CreatedAt: now,
			BodyJSON: entities.JSONValue{
				"code":       "asset_scrap",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{"id": "store_manager_review", "name": "店长审批", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "admin_review"},
					{"id": "admin_review", "name": "管理员审批", "assignee": map[string]any{"type": "role_based", "role": "admin", "scope": "global"}, "next": "owner_approve"},
					{"id": "owner_approve", "name": "老板审批", "assignee": map[string]any{"type": "role_based", "role": "owner", "scope": "global"}, "next": "__end__"},
				},
			},
		},
	}
}

func simpleSupplyChainWorkflowBody(code string) entities.JSONValue {
	return entities.JSONValue{
		"code":       code,
		"version":    1,
		"start_node": "store_manager_review",
		"nodes": []map[string]any{
			{"id": "store_manager_review", "name": "店长初审", "assignee": map[string]any{"type": "role_based", "role": "store_manager", "scope": "same_store"}, "next": "supply_chain_execute"},
			{"id": "supply_chain_execute", "name": "供应链执行", "assignee": map[string]any{"type": "role_based", "role": "supply_chain_lead", "scope": "global"}, "next": "__end__"},
		},
	}
}

func seedWarehouses(ctx context.Context, repo repositories.Warehouse) error {
	now := time.Now().UTC()
	for _, item := range []entities.Warehouse{
		{ID: "wh_hq", Status: "active", Name: "总部中仓", CreatedAt: now, UpdatedAt: now},
		{ID: "wh_store_a", Status: "active", Name: "门店A仓", CreatedAt: now, UpdatedAt: now},
		{ID: "wh_store_b", Status: "active", Name: "门店B仓", CreatedAt: now, UpdatedAt: now},
	} {
		got, err := repo.GetByName(ctx, item.Name)
		if err != nil {
			return err
		}
		if got != nil {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func seedProducts(ctx context.Context, repo repositories.Product) error {
	now := time.Now().UTC()
	for _, item := range []entities.Product{
		{ID: "prod_supply_cola", Status: "active", Name: "供应链可乐", SKUCode: "SC-COLA", DefaultPurchasePriceCents: 320, DefaultSalePriceCents: 450, TaxMode: "EXCLUSIVE", CreatedAt: now, UpdatedAt: now},
		{ID: "prod_supply_water", Status: "active", Name: "供应链矿泉水", SKUCode: "SC-WATER", DefaultPurchasePriceCents: 180, DefaultSalePriceCents: 300, TaxMode: "EXCLUSIVE", CreatedAt: now, UpdatedAt: now},
	} {
		got, err := repo.GetByID(ctx, item.ID)
		if err != nil {
			return err
		}
		if got != nil {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func seedOrgNodes(ctx context.Context, repo repositories.OrgNode) error {
	now := time.Now().UTC()
	for _, item := range []entities.OrgNode{
		{ID: "org_company", Kind: "company", Code: "company", Name: "CloudPSI 公司", Path: "/company", Depth: 0, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "org_region_east", ParentID: stringPtr("org_company"), Kind: "region", Code: "region-east", Name: "华东大区", Path: "/company/region-east", Depth: 1, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "org_store_a", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-a", Name: "门店A", Path: "/company/region-east/store-a", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "org_store_b", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-b", Name: "门店B", Path: "/company/region-east/store-b", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now},
	} {
		got, err := repo.GetByID(ctx, item.ID)
		if err != nil {
			return err
		}
		if got != nil {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func seedStores(ctx context.Context, repo repositories.Store) error {
	now := time.Now().UTC()
	for _, item := range []entities.Store{
		{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_store_a", Contact: "店A", Address: "Shanghai", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_store_b", Contact: "店B", Address: "Hangzhou", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: now, UpdatedAt: now},
	} {
		got, err := repo.GetByID(ctx, item.ID)
		if err != nil {
			return err
		}
		if got != nil {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func seedUsers(ctx context.Context, repo repositories.User) error {
	now := time.Now().UTC()
	for _, item := range []entities.User{
		{ID: "owner_a", Status: "active", Email: "owner_a@cloudpsi.local", Nickname: "Owner A", Role: "owner", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
		{ID: "store_manager_a", Status: "active", Email: "store_manager_a@cloudpsi.local", Nickname: "Store Manager A", Role: "store_manager", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
		{ID: "store_clerk_a", Status: "active", Email: "store_clerk_a@cloudpsi.local", Nickname: "Store Clerk A", Role: "store_clerk", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
		{ID: "product_lead_a", Status: "active", Email: "product_lead_a@cloudpsi.local", Nickname: "Product Lead A", Role: "product_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
		{ID: "operations_lead_a", Status: "active", Email: "operations_lead_a@cloudpsi.local", Nickname: "Operations Lead A", Role: "operations_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
		{ID: "supply_chain_lead_a", Status: "active", Email: "supply_chain_lead_a@cloudpsi.local", Nickname: "Supply Chain Lead A", Role: "supply_chain_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: now},
	} {
		got, err := repo.GetByID(ctx, item.ID)
		if err != nil {
			return err
		}
		if got != nil {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func seedUserMemberships(ctx context.Context, repo repositories.UserStoreMembership) error {
	now := time.Now().UTC()
	for _, item := range []entities.UserStoreMembership{
		{ID: "usm_manager_store_a", UserID: "store_manager_a", OrgNodeID: "org_store_a", Role: "store_manager", IsPrimary: true, CreatedAt: now},
		{ID: "usm_clerk_store_a", UserID: "store_clerk_a", OrgNodeID: "org_store_a", Role: "store_clerk", IsPrimary: true, CreatedAt: now},
		{ID: "usm_manager_store_b", UserID: "store_manager_a", OrgNodeID: "org_store_b", Role: "store_manager", IsPrimary: false, CreatedAt: now},
		{ID: "usm_owner_company", UserID: "owner_a", OrgNodeID: "org_company", Role: "owner", IsPrimary: true, CreatedAt: now},
		{ID: "usm_product_company", UserID: "product_lead_a", OrgNodeID: "org_company", Role: "product_lead", IsPrimary: true, CreatedAt: now},
		{ID: "usm_operations_company", UserID: "operations_lead_a", OrgNodeID: "org_company", Role: "operations_lead", IsPrimary: true, CreatedAt: now},
		{ID: "usm_supply_company", UserID: "supply_chain_lead_a", OrgNodeID: "org_company", Role: "supply_chain_lead", IsPrimary: true, CreatedAt: now},
	} {
		list, err := repo.ListByUserID(ctx, item.UserID)
		if err != nil {
			return err
		}
		if hasMembership(list, item.OrgNodeID, item.Role) {
			continue
		}
		created := item
		if err := repo.Create(ctx, &created); err != nil {
			return err
		}
	}
	return nil
}

func hasMembership(items []entities.UserStoreMembership, orgNodeID string, role string) bool {
	for _, item := range items {
		if item.OrgNodeID == orgNodeID && item.Role == role {
			return true
		}
	}
	return false
}

func stringPtr(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

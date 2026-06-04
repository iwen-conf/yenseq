package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func BackfillLegacyProductCategories(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	type legacyRow struct {
		CategoryName string
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var rows []legacyRow
		if err := tx.Model(&entities.Product{}).
			Select("DISTINCT category_name").
			Where("category_name IS NOT NULL AND trim(category_name) <> ''").
			Scan(&rows).Error; err != nil {
			return err
		}

		for _, row := range rows {
			name := strings.TrimSpace(row.CategoryName)
			if name == "" {
				continue
			}
			category, err := ensureLegacyRootProductCategory(tx, name)
			if err != nil {
				return err
			}
			if err := tx.Model(&entities.Product{}).
				Where("(category_id IS NULL OR trim(category_id) = '') AND category_name = ?", name).
				Update("category_id", category.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ensureLegacyRootProductCategory(tx *gorm.DB, name string) (*entities.ProductCategory, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("empty category name")
	}

	var item entities.ProductCategory
	err := tx.Where("parent_id IS NULL AND name = ?", name).
		First(&item).Error
	if err == nil {
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	item = entities.ProductCategory{
		ID:           uuid.NewString(),
		Code:         slugifyCategoryCode(name),
		Name:         name,
		Path:         "/" + slugifyCategoryCode(name),
		Depth:        0,
		CodingPrefix: slugifyCategoryCode(name),
		SKUPadding:   4,
		SKUSeparator: "-",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	var existed entities.ProductCategory
	if err := tx.Where("parent_id IS NULL AND code = ?", item.Code).First(&existed).Error; err == nil {
		if existed.Name == "" {
			existed.Name = name
			existed.UpdatedAt = now
			if saveErr := tx.Save(&existed).Error; saveErr != nil {
				return nil, saveErr
			}
		}
		return &existed, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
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

func SeedSupplyChainData(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		workflowDefs := repo.NewWorkflowDefinitionRepository(tx)
		if existing, err := workflowDefs.GetActiveByCode(context.Background(), "order_request"); err != nil {
			return err
		} else if existing == nil {
			body := entities.JSONValue{
				"code":       "order_request",
				"version":    1,
				"start_node": "store_manager_review",
				"nodes": []map[string]any{
					{
						"id":   "store_manager_review",
						"name": "店长初审",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "store_manager",
							"scope": "same_store",
						},
						"next": "biz_review",
					},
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
					{
						"id":   "owner_approve",
						"name": "金额超阈值升级老板审",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "owner",
							"scope": "global",
						},
						"next": "supply_chain_execute",
					},
					{
						"id":   "supply_chain_execute",
						"name": "供应链执行",
						"assignee": map[string]any{
							"type":  "role_based",
							"role":  "supply_chain_lead",
							"scope": "global",
						},
						"next": "__end__",
					},
				},
			}
			if err := workflowDefs.Create(context.Background(), &entities.WorkflowDefinition{
				ID:        uuid.NewString(),
				Code:      "order_request",
				Version:   1,
				Name:      "订货需求审批 v1",
				BodyJSON:  body,
				Status:    "active",
				CreatedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		for _, code := range []string{"store_transfer", "stock_damage", "ad_hoc_purchase"} {
			if existing, err := workflowDefs.GetActiveByCode(context.Background(), code); err != nil {
				return err
			} else if existing == nil {
				if err := workflowDefs.Create(context.Background(), &entities.WorkflowDefinition{
					ID:      uuid.NewString(),
					Code:    code,
					Version: 1,
					Name:    fmt.Sprintf("%s 审批 v1", code),
					BodyJSON: entities.JSONValue{
						"code":       code,
						"version":    1,
						"start_node": "store_manager_review",
						"nodes": []map[string]any{
							{
								"id":   "store_manager_review",
								"name": "店长初审",
								"assignee": map[string]any{
									"type":  "role_based",
									"role":  "store_manager",
									"scope": "same_store",
								},
								"next": "supply_chain_execute",
							},
							{
								"id":   "supply_chain_execute",
								"name": "供应链执行",
								"assignee": map[string]any{
									"type":  "role_based",
									"role":  "supply_chain_lead",
									"scope": "global",
								},
								"next": "__end__",
							},
						},
					},
					Status:    "active",
					CreatedAt: time.Now().UTC(),
				}); err != nil {
					return err
				}
			}
		}
		assetDefs := []entities.WorkflowDefinition{
			{
				ID:        uuid.NewString(),
				Code:      "asset_claim",
				Version:   1,
				Name:      "固定资产领用审批 v1",
				Status:    "active",
				CreatedAt: time.Now().UTC(),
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
				CreatedAt: time.Now().UTC(),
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
				CreatedAt: time.Now().UTC(),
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
		for _, def := range assetDefs {
			if existing, err := workflowDefs.GetActiveByCode(context.Background(), def.Code); err != nil {
				return err
			} else if existing == nil {
				item := def
				if err := workflowDefs.Create(context.Background(), &item); err != nil {
					return err
				}
			}
		}

		warehouseRepo := repo.NewWarehouseRepository(tx)
		productRepo := repo.NewProductRepository(tx)
		orgRepo := repo.NewOrgNodeRepository(tx)
		storeRepo := repo.NewStoreRepository(tx)
		userRepo := repo.NewUserRepository(tx)
		membershipRepo := repo.NewUserStoreMembershipRepository(tx)

		warehouses := []entities.Warehouse{
			{ID: "wh_hq", Status: "active", Name: "总部中仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "wh_store_a", Status: "active", Name: "门店A仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "wh_store_b", Status: "active", Name: "门店B仓", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, wh := range warehouses {
			if got, err := warehouseRepo.GetByName(context.Background(), wh.Name); err != nil {
				return err
			} else if got == nil {
				item := wh
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		products := []entities.Product{
			{ID: "prod_supply_cola", Status: "active", Name: "供应链可乐", SKUCode: "SC-COLA", DefaultPurchasePriceCents: 320, DefaultSalePriceCents: 450, TaxMode: "EXCLUSIVE", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "prod_supply_water", Status: "active", Name: "供应链矿泉水", SKUCode: "SC-WATER", DefaultPurchasePriceCents: 180, DefaultSalePriceCents: 300, TaxMode: "EXCLUSIVE", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, product := range products {
			if got, err := productRepo.GetByID(context.Background(), product.ID); err != nil {
				return err
			} else if got == nil {
				item := product
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		orgNodes := []entities.OrgNode{
			{ID: "org_company", Kind: "company", Code: "company", Name: "CloudPSI 公司", Path: "/company", Depth: 0, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_region_east", ParentID: stringPtr("org_company"), Kind: "region", Code: "region-east", Name: "华东大区", Path: "/company/region-east", Depth: 1, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_store_a", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-a", Name: "门店A", Path: "/company/region-east/store-a", Depth: 2, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "org_store_b", ParentID: stringPtr("org_region_east"), Kind: "store", Code: "store-b", Name: "门店B", Path: "/company/region-east/store-b", Depth: 2, Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, node := range orgNodes {
			if got, err := orgRepo.GetByID(context.Background(), node.ID); err != nil {
				return err
			} else if got == nil {
				item := node
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		stores := []entities.Store{
			{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_store_a", Contact: "店A", Address: "Shanghai", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_store_b", Contact: "店B", Address: "Hangzhou", Timezone: "Asia/Shanghai", Status: "active", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
		for _, store := range stores {
			if got, err := storeRepo.GetByID(context.Background(), store.ID); err != nil {
				return err
			} else if got == nil {
				item := store
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		users := []entities.User{
			{ID: "owner_a", Status: "active", Email: "owner_a@cloudpsi.local", Nickname: "Owner A", Role: "owner", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "store_manager_a", Status: "active", Email: "store_manager_a@cloudpsi.local", Nickname: "Store Manager A", Role: "store_manager", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "store_clerk_a", Status: "active", Email: "store_clerk_a@cloudpsi.local", Nickname: "Store Clerk A", Role: "store_clerk", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "product_lead_a", Status: "active", Email: "product_lead_a@cloudpsi.local", Nickname: "Product Lead A", Role: "product_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "operations_lead_a", Status: "active", Email: "operations_lead_a@cloudpsi.local", Nickname: "Operations Lead A", Role: "operations_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
			{ID: "supply_chain_lead_a", Status: "active", Email: "supply_chain_lead_a@cloudpsi.local", Nickname: "Supply Chain Lead A", Role: "supply_chain_lead", AuthProvider: "local", PasswordHash: "$2b$12$YlFiP4k37zVQltvo/f7eWeEr0gBD3qlpBEs.DdBbdnBGTA5qZCRxu", CreatedAt: time.Now().UTC()},
		}
		for _, user := range users {
			if got, err := userRepo.GetByID(context.Background(), user.ID); err != nil {
				return err
			} else if got == nil {
				item := user
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		memberships := []entities.UserStoreMembership{
			{ID: "usm_manager_store_a", UserID: "store_manager_a", OrgNodeID: "org_store_a", Role: "store_manager", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_clerk_store_a", UserID: "store_clerk_a", OrgNodeID: "org_store_a", Role: "store_clerk", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_manager_store_b", UserID: "store_manager_a", OrgNodeID: "org_store_b", Role: "store_manager", IsPrimary: false, CreatedAt: time.Now().UTC()},
			{ID: "usm_owner_company", UserID: "owner_a", OrgNodeID: "org_company", Role: "owner", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_product_company", UserID: "product_lead_a", OrgNodeID: "org_company", Role: "product_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_operations_company", UserID: "operations_lead_a", OrgNodeID: "org_company", Role: "operations_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
			{ID: "usm_supply_company", UserID: "supply_chain_lead_a", OrgNodeID: "org_company", Role: "supply_chain_lead", IsPrimary: true, CreatedAt: time.Now().UTC()},
		}
		for _, membership := range memberships {
			if list, err := membershipRepo.ListByUserID(context.Background(), membership.UserID); err != nil {
				return err
			} else {
				found := false
				for _, item := range list {
					if item.OrgNodeID == membership.OrgNodeID && item.Role == membership.Role {
						found = true
						break
					}
				}
				if !found {
					item := membership
					if err := tx.Create(&item).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func stringPtr(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

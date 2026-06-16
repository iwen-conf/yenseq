package asset

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const (
	assetStatusInStock     = "in_stock"
	assetStatusAssigned    = "assigned"
	assetStatusUnderRepair = "under_repair"
	assetStatusRetired     = "retired"

	claimStatusDraft     = "draft"
	claimStatusSubmitted = "submitted"
	claimStatusApproved  = "approved"
	claimStatusReturned  = "returned"

	repairStatusDraft     = "draft"
	repairStatusSubmitted = "submitted"
	repairStatusApproved  = "approved"
	repairStatusCompleted = "completed"

	scrapStatusDraft     = "draft"
	scrapStatusSubmitted = "submitted"
	scrapStatusApproved  = "approved"

	assetDocType = "Asset"
)

type Service struct {
	q          repositories.Querier
	txManager  repositories.TxManager
	categories repositories.AssetCategory
	assets     repositories.Asset
	events     repositories.AssetEvent
	claims     repositories.AssetClaim
	repairs    repositories.AssetRepair
	scraps     repositories.AssetScrap
	stores     repositories.Store
	orgs       repositories.OrgNode
	users      repositories.User
	suppliers  repositories.Supplier
	workflow   workflowdomain.Engine
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	categories repositories.AssetCategory,
	assets repositories.Asset,
	events repositories.AssetEvent,
	claims repositories.AssetClaim,
	repairs repositories.AssetRepair,
	scraps repositories.AssetScrap,
	stores repositories.Store,
	orgs repositories.OrgNode,
	users repositories.User,
	suppliers repositories.Supplier,
) Contract {
	// 1. 返回“asset.New”的业务处理结果
	return &Service{
		q:          q,
		txManager:  txManager,
		categories: categories,
		assets:     assets,
		events:     events,
		claims:     claims,
		repairs:    repairs,
		scraps:     scraps,
		stores:     stores,
		orgs:       orgs,
		users:      users,
		suppliers:  suppliers,
	}
}

func (s *Service) WithWorkflowEngine(engine workflowdomain.Engine) *Service {
	// 1. 在“asset.WithWorkflowEngine”中计算并保存业务中间结果
	s.workflow = engine
	// 2. 返回“asset.WithWorkflowEngine”的业务处理结果
	return s
}

func (s *Service) ListCategories(ctx context.Context) ([]entities.AssetCategory, error) {
	// 1. 调用“s.categories.List”生成并返回“asset.ListCategories”的业务处理结果
	return s.categories.List(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, actor *authdomain.ActorScope, p CategoryParams) (*entities.AssetCategory, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.CreateCategory”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.resolveCategoryPlacement”获取或更新“asset.CreateCategory”的业务数据
	parent, path, depth, err := s.resolveCategoryPlacement(ctx, p.ParentID, p.Code)
	// 3. 在“asset.CreateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“s.categories.GetByParentAndCode”校验“asset.CreateCategory”的业务前置条件或分支条件
	if existing, err := s.categories.GetByParentAndCode(ctx, parent, normalizeAssetCode(p.Code)); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, errors.New("ASSET_CATEGORY_CODE_EXISTS")
	}
	// 5. 调用“UTC”获取或更新“asset.CreateCategory”的业务数据
	now := time.Now().UTC()
	// 6. 调用“uuid.NewString”获取或更新“asset.CreateCategory”的业务数据
	item := &entities.AssetCategory{
		ID:        uuid.NewString(),
		ParentID:  parent,
		Code:      normalizeAssetCode(p.Code),
		Name:      strings.TrimSpace(p.Name),
		Path:      path,
		Depth:     depth,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 7. 调用“errors.New”校验“asset.CreateCategory”的业务前置条件或分支条件
	if item.Code == "" || item.Name == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	// 8. 调用“s.categories.Create”校验“asset.CreateCategory”的业务前置条件或分支条件
	if err := s.categories.Create(ctx, item); err != nil {
		return nil, err
	}
	// 9. 返回“asset.CreateCategory”的业务处理结果
	return item, nil
}

func (s *Service) UpdateCategory(ctx context.Context, actor *authdomain.ActorScope, id string, p CategoryParams) (*entities.AssetCategory, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.UpdateCategory”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.categories.GetByID”获取或更新“asset.UpdateCategory”的业务数据
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	// 3. 在“asset.UpdateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.UpdateCategory”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 在“asset.UpdateCategory”中计算并保存业务中间结果
	oldPath := item.Path
	// 6. 在“asset.UpdateCategory”中计算并保存业务中间结果
	oldDepth := item.Depth
	// 7. 调用“normalizeAssetCode”校验“asset.UpdateCategory”的业务前置条件或分支条件
	if code := normalizeAssetCode(p.Code); code != "" && code != item.Code {
		if existing, err := s.categories.GetByParentAndCode(ctx, item.ParentID, code); err != nil {
			return nil, err
		} else if existing != nil && existing.ID != item.ID {
			return nil, errors.New("ASSET_CATEGORY_CODE_EXISTS")
		}
		item.Code = code
	}
	// 8. 调用“strings.TrimSpace”校验“asset.UpdateCategory”的业务前置条件或分支条件
	if name := strings.TrimSpace(p.Name); name != "" {
		item.Name = name
	}
	// 9. 调用“s.resolveCategoryPlacement”获取或更新“asset.UpdateCategory”的业务数据
	parentRef, path, depth, err := s.resolveCategoryPlacement(ctx, stringValue(item.ParentID), item.Code)
	// 10. 在“asset.UpdateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 在“asset.UpdateCategory”中计算并保存业务中间结果
	item.ParentID = parentRef
	// 12. 在“asset.UpdateCategory”中计算并保存业务中间结果
	item.Path = path
	// 13. 在“asset.UpdateCategory”中计算并保存业务中间结果
	item.Depth = depth
	// 14. 调用“UTC”获取或更新“asset.UpdateCategory”的业务数据
	now := time.Now().UTC()
	// 15. 调用“s.categories.Update”校验“asset.UpdateCategory”的业务前置条件或分支条件
	if oldPath == item.Path {
		item.UpdatedAt = now
		if err := s.categories.Update(ctx, item); err != nil {
			return nil, err
		}
		return item, nil
	}
	// 16. 调用“s.rewriteCategorySubtree”生成并返回“asset.UpdateCategory”的业务处理结果
	return s.rewriteCategorySubtree(ctx, item, oldPath, oldDepth, now)
}

func (s *Service) ReparentCategory(ctx context.Context, actor *authdomain.ActorScope, id, parentID string) (*entities.AssetCategory, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.ReparentCategory”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.categories.GetByID”获取或更新“asset.ReparentCategory”的业务数据
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	// 3. 在“asset.ReparentCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.ReparentCategory”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 在“asset.ReparentCategory”中声明业务处理所需数据
	var nextParent *entities.AssetCategory
	// 6. 调用“strings.TrimSpace”校验“asset.ReparentCategory”的业务前置条件或分支条件
	if parentID = strings.TrimSpace(parentID); parentID != "" {
		nextParent, err = s.categories.GetByID(ctx, parentID)
		if err != nil {
			return nil, err
		}
		if nextParent == nil {
			return nil, errors.New("PARENT_CATEGORY_NOT_FOUND")
		}
		if nextParent.ID == item.ID || strings.HasPrefix(nextParent.Path+"/", item.Path+"/") {
			return nil, errors.New("ASSET_CATEGORY_CYCLE")
		}
	}
	// 7. 调用“s.resolveCategoryPlacement”获取或更新“asset.ReparentCategory”的业务数据
	parentRef, path, depth, err := s.resolveCategoryPlacement(ctx, parentID, item.Code)
	// 8. 在“asset.ReparentCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 调用“UTC”获取或更新“asset.ReparentCategory”的业务数据
	now := time.Now().UTC()
	// 10. 在“asset.ReparentCategory”中计算并保存业务中间结果
	oldPath := item.Path
	// 11. 在“asset.ReparentCategory”中计算并保存业务中间结果
	oldDepth := item.Depth
	// 12. 在“asset.ReparentCategory”中计算并保存业务中间结果
	item.ParentID = parentRef
	// 13. 在“asset.ReparentCategory”中计算并保存业务中间结果
	item.Path = path
	// 14. 在“asset.ReparentCategory”中计算并保存业务中间结果
	item.Depth = depth
	// 15. 调用“s.rewriteCategorySubtree”生成并返回“asset.ReparentCategory”的业务处理结果
	return s.rewriteCategorySubtree(ctx, item, oldPath, oldDepth, now)
}

func (s *Service) InactivateCategory(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetCategory, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.InactivateCategory”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.categories.GetByID”获取或更新“asset.InactivateCategory”的业务数据
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	// 3. 在“asset.InactivateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.InactivateCategory”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“s.categories.ListSubtree”获取或更新“asset.InactivateCategory”的业务数据
	subtree, err := s.categories.ListSubtree(ctx, item.Path)
	// 6. 在“asset.InactivateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”遍历并处理“asset.InactivateCategory”的业务数据
	for _, child := range subtree {
		if child.ID == item.ID {
			continue
		}
		if child.Status == "active" {
			return nil, errors.New("asset_category_in_use")
		}
	}
	// 8. 调用“s.categories.CountActiveAssetRefs”获取或更新“asset.InactivateCategory”的业务数据
	count, err := s.categories.CountActiveAssetRefs(ctx, item.ID)
	// 9. 在“asset.InactivateCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“errors.New”校验“asset.InactivateCategory”的业务前置条件或分支条件
	if count > 0 {
		return nil, errors.New("asset_category_in_use")
	}
	// 11. 在“asset.InactivateCategory”中计算并保存业务中间结果
	item.Status = "inactive"
	// 12. 调用“UTC”获取或更新“asset.InactivateCategory”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 13. 调用“s.categories.Update”校验“asset.InactivateCategory”的业务前置条件或分支条件
	if err := s.categories.Update(ctx, item); err != nil {
		return nil, err
	}
	// 14. 返回“asset.InactivateCategory”的业务处理结果
	return item, nil
}

func (s *Service) CreateAsset(ctx context.Context, actor *authdomain.ActorScope, p AssetParams) (*entities.Asset, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.CreateAsset”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“strings.TrimSpace”校验“asset.CreateAsset”的业务前置条件或分支条件
	if strings.TrimSpace(p.Code) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.CategoryID) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	// 3. 调用“s.categories.GetByID”获取或更新“asset.CreateAsset”的业务数据
	category, err := s.categories.GetByID(ctx, p.CategoryID)
	// 4. 在“asset.CreateAsset”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“asset.CreateAsset”的业务前置条件或分支条件
	if category == nil || category.Status != "active" {
		return nil, errors.New("CATEGORY_NOT_FOUND")
	}
	// 6. 调用“s.resolveAssetScope”获取或更新“asset.CreateAsset”的业务数据
	storeID, orgNodeID, err := s.resolveAssetScope(ctx, actor, p.StoreID, p.OrgNodeID)
	// 7. 在“asset.CreateAsset”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 8. 调用“strings.TrimSpace”校验“asset.CreateAsset”的业务前置条件或分支条件
	if supplierID := strings.TrimSpace(p.SupplierID); supplierID != "" && s.suppliers != nil {
		item, err := s.suppliers.GetByID(ctx, supplierID)
		if err != nil {
			return nil, err
		}
		if item == nil {
			return nil, errors.New("SUPPLIER_NOT_FOUND")
		}
	}
	// 9. 调用“UTC”获取或更新“asset.CreateAsset”的业务数据
	now := time.Now().UTC()
	// 10. 在“asset.CreateAsset”中声明业务处理所需数据
	var storeRef *string
	// 11. 在“asset.CreateAsset”中校验业务分支条件
	if storeID != "" {
		storeRef = &storeID
	}
	// 12. 在“asset.CreateAsset”中声明业务处理所需数据
	var supplierRef *string
	// 13. 调用“strings.TrimSpace”校验“asset.CreateAsset”的业务前置条件或分支条件
	if supplierID := strings.TrimSpace(p.SupplierID); supplierID != "" {
		supplierRef = &supplierID
	}
	// 14. 调用“uuid.NewString”获取或更新“asset.CreateAsset”的业务数据
	item := &entities.Asset{
		ID:                uuid.NewString(),
		Code:              strings.TrimSpace(p.Code),
		Name:              strings.TrimSpace(p.Name),
		CategoryID:        category.ID,
		OrgNodeID:         orgNodeID,
		StoreID:           storeRef,
		Status:            assetStatusInStock,
		PurchaseDate:      normalizeDatePtr(p.PurchaseDate),
		PurchaseCostCents: p.PurchaseCostCents,
		SupplierID:        supplierRef,
		WarrantyUntil:     normalizeDatePtr(p.WarrantyUntil),
		SpecJSON:          entities.JSONValue(p.SpecJSON),
		Remark:            strings.TrimSpace(p.Remark),
		PhotoAttachments:  shared.NormalizeAttachmentRefs(p.PhotoAttachments),
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	// 15. 调用“s.assets.Create”校验“asset.CreateAsset”的业务前置条件或分支条件
	if err := s.assets.Create(ctx, item); err != nil {
		return nil, err
	}
	// 16. 调用“s.writeAudit”获取或更新“asset.CreateAsset”的业务数据
	s.writeAudit(ctx, "asset.registered", item.ID, item.Code, actor.UserID, map[string]any{"status": item.Status})
	// 17. 返回“asset.CreateAsset”的业务处理结果
	return item, nil
}

func (s *Service) UpdateAsset(ctx context.Context, actor *authdomain.ActorScope, id string, p AssetUpdateParams) (*entities.Asset, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.assets.GetByID”获取或更新“asset.UpdateAsset”的业务数据
	item, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(id))
	// 3. 在“asset.UpdateAsset”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“strings.TrimSpace”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if name := strings.TrimSpace(p.Name); name != "" {
		item.Name = name
	}
	// 6. 调用“strings.TrimSpace”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if categoryID := strings.TrimSpace(p.CategoryID); categoryID != "" {
		category, err := s.categories.GetByID(ctx, categoryID)
		if err != nil {
			return nil, err
		}
		if category == nil || category.Status != "active" {
			return nil, errors.New("CATEGORY_NOT_FOUND")
		}
		item.CategoryID = categoryID
	}
	// 7. 调用“s.resolveAssetScope”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if p.StoreID != "" {
		storeID, orgNodeID, err := s.resolveAssetScope(ctx, actor, p.StoreID, "")
		if err != nil {
			return nil, err
		}
		item.StoreID = &storeID
		item.OrgNodeID = orgNodeID
	}
	// 8. 调用“normalizeDatePtr”获取或更新“asset.UpdateAsset”的业务数据
	item.PurchaseDate = normalizeDatePtr(p.PurchaseDate)
	// 9. 在“asset.UpdateAsset”中计算并保存业务中间结果
	item.PurchaseCostCents = p.PurchaseCostCents
	// 10. 调用“normalizeDatePtr”获取或更新“asset.UpdateAsset”的业务数据
	item.WarrantyUntil = normalizeDatePtr(p.WarrantyUntil)
	// 11. 调用“entities.JSONValue”获取或更新“asset.UpdateAsset”的业务数据
	item.SpecJSON = entities.JSONValue(p.SpecJSON)
	// 12. 调用“strings.TrimSpace”获取或更新“asset.UpdateAsset”的业务数据
	item.Remark = strings.TrimSpace(p.Remark)
	// 13. 调用“shared.NormalizeAttachmentRefs”获取或更新“asset.UpdateAsset”的业务数据
	item.PhotoAttachments = shared.NormalizeAttachmentRefs(p.PhotoAttachments)
	// 14. 调用“UTC”获取或更新“asset.UpdateAsset”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 15. 调用“s.assets.Update”校验“asset.UpdateAsset”的业务前置条件或分支条件
	if err := s.assets.Update(ctx, item); err != nil {
		return nil, err
	}
	// 16. 返回“asset.UpdateAsset”的业务处理结果
	return item, nil
}

func (s *Service) GetAsset(ctx context.Context, actor *authdomain.ActorScope, id string) (*AssetDetail, error) {
	// 1. 调用“s.assets.GetByID”获取或更新“asset.GetAsset”的业务数据
	item, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.GetAsset”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“asset.GetAsset”中校验业务分支条件
	if item == nil {
		return nil, nil
	}
	// 4. 调用“s.buildAssetDetail”生成并返回“asset.GetAsset”的业务处理结果
	return s.buildAssetDetail(ctx, actor, item)
}

func (s *Service) GetAssetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*AssetDetail, error) {
	// 1. 调用“s.assets.GetByCode”获取或更新“asset.GetAssetByCode”的业务数据
	item, err := s.assets.GetByCode(ctx, actor, strings.TrimSpace(code))
	// 2. 在“asset.GetAssetByCode”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“asset.GetAssetByCode”中校验业务分支条件
	if item == nil {
		return nil, nil
	}
	// 4. 调用“s.buildAssetDetail”生成并返回“asset.GetAssetByCode”的业务处理结果
	return s.buildAssetDetail(ctx, actor, item)
}

func (s *Service) ListAssets(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]AssetListItem, error) {
	// 1. 调用“s.assets.List”获取或更新“asset.ListAssets”的业务数据
	items, err := s.assets.List(ctx, actor, status, limit)
	// 2. 在“asset.ListAssets”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“make”获取或更新“asset.ListAssets”的业务数据
	result := make([]AssetListItem, 0, len(items))
	// 4. 调用“s.buildAssetListItem”遍历并处理“asset.ListAssets”的业务数据
	for idx := range items {
		listItem, err := s.buildAssetListItem(ctx, &items[idx])
		if err != nil {
			return nil, err
		}
		result = append(result, listItem)
	}
	// 5. 返回“asset.ListAssets”的业务处理结果
	return result, nil
}

func (s *Service) CreateClaim(ctx context.Context, actor *authdomain.ActorScope, p ClaimParams) (*entities.AssetClaim, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.CreateClaim”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "store_clerk", "store_manager", "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.assets.GetByID”获取或更新“asset.CreateClaim”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	// 3. 在“asset.CreateClaim”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.CreateClaim”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“asset.CreateClaim”的业务前置条件或分支条件
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	// 6. 调用“UTC”获取或更新“asset.CreateClaim”的业务数据
	now := time.Now().UTC()
	// 7. 调用“uuid.NewString”获取或更新“asset.CreateClaim”的业务数据
	item := &entities.AssetClaim{
		ID:                  uuid.NewString(),
		No:                  shared.GenerateDocNo("AC", now),
		AssetID:             asset.ID,
		RequesterID:         fallbackRequester(p.RequesterID, actor),
		OrgNodeID:           asset.OrgNodeID,
		ExpectedReturnDate:  normalizeDatePtr(p.ExpectedReturnDate),
		Purpose:             strings.TrimSpace(p.Purpose),
		EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
		Status:              claimStatusSubmitted,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	// 8. 调用“s.claims.Create”校验“asset.CreateClaim”的业务前置条件或分支条件
	if err := s.claims.Create(ctx, item); err != nil {
		return nil, err
	}
	// 9. 调用“s.startWorkflow”校验“asset.CreateClaim”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_claim", "asset_claim", item.ID, asset.OrgNodeID, map[string]any{}, item.RequesterID); err != nil {
		return nil, err
	}
	// 10. 调用“s.writeAudit”获取或更新“asset.CreateClaim”的业务数据
	s.writeAudit(ctx, "asset_claim.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	// 11. 返回“asset.CreateClaim”的业务处理结果
	return item, nil
}

func (s *Service) GetClaim(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error) {
	// 1. 调用“s.claims.GetByID”生成并返回“asset.GetClaim”的业务处理结果
	return s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListClaims(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error) {
	// 1. 调用“s.claims.List”生成并返回“asset.ListClaims”的业务处理结果
	return s.claims.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error) {
	// 1. 调用“s.claims.GetByID”获取或更新“asset.ResubmitClaim”的业务数据
	item, err := s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.ResubmitClaim”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“asset.ResubmitClaim”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“asset.ResubmitClaim”的业务前置条件或分支条件
	if item.Status != claimStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“s.assets.GetByID”获取或更新“asset.ResubmitClaim”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	// 6. 在“asset.ResubmitClaim”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“asset.ResubmitClaim”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 8. 在“asset.ResubmitClaim”中计算并保存业务中间结果
	item.Status = claimStatusSubmitted
	// 9. 调用“UTC”获取或更新“asset.ResubmitClaim”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 10. 调用“s.claims.Update”校验“asset.ResubmitClaim”的业务前置条件或分支条件
	if err := s.claims.Update(ctx, item); err != nil {
		return nil, err
	}
	// 11. 调用“s.startWorkflow”校验“asset.ResubmitClaim”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_claim", "asset_claim", item.ID, asset.OrgNodeID, map[string]any{}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 12. 调用“s.writeAudit”获取或更新“asset.ResubmitClaim”的业务数据
	s.writeAudit(ctx, "asset_claim.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 13. 返回“asset.ResubmitClaim”的业务处理结果
	return item, nil
}

func (s *Service) ReturnClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error) {
	// 1. 调用“s.claims.GetByID”获取或更新“asset.ReturnClaim”的业务数据
	item, err := s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.ReturnClaim”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“asset.ReturnClaim”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“asset.ReturnClaim”的业务前置条件或分支条件
	if item.Status != claimStatusApproved {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“s.assets.GetByID”获取或更新“asset.ReturnClaim”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	// 6. 在“asset.ReturnClaim”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“asset.ReturnClaim”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 8. 调用“UTC”获取或更新“asset.ReturnClaim”的业务数据
	now := time.Now().UTC()
	// 9. 在“asset.ReturnClaim”中计算并保存业务中间结果
	item.Status = claimStatusReturned
	// 10. 在“asset.ReturnClaim”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 11. 调用“s.claims.Update”校验“asset.ReturnClaim”的业务前置条件或分支条件
	if err := s.claims.Update(ctx, item); err != nil {
		return nil, err
	}
	// 12. 调用“s.transitionAsset”校验“asset.ReturnClaim”的业务前置条件或分支条件
	if err := s.transitionAsset(ctx, asset, nil, assetStatusInStock, actorID, "returned", "AssetClaim", item.ID, map[string]any{"claim_id": item.ID}); err != nil {
		return nil, err
	}
	// 13. 调用“s.writeAudit”获取或更新“asset.ReturnClaim”的业务数据
	s.writeAudit(ctx, "asset_claim.returned", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 14. 返回“asset.ReturnClaim”的业务处理结果
	return item, nil
}

func (s *Service) CreateRepair(ctx context.Context, actor *authdomain.ActorScope, p RepairParams) (*entities.AssetRepair, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.CreateRepair”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "store_clerk", "store_manager", "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	// 2. 调用“s.assets.GetByID”获取或更新“asset.CreateRepair”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	// 3. 在“asset.CreateRepair”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.CreateRepair”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“asset.CreateRepair”的业务前置条件或分支条件
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	// 6. 调用“strings.TrimSpace”校验“asset.CreateRepair”的业务前置条件或分支条件
	if strings.TrimSpace(p.Problem) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	// 7. 调用“UTC”获取或更新“asset.CreateRepair”的业务数据
	now := time.Now().UTC()
	// 8. 调用“uuid.NewString”获取或更新“asset.CreateRepair”的业务数据
	item := &entities.AssetRepair{
		ID:                  uuid.NewString(),
		No:                  shared.GenerateDocNo("AR", now),
		AssetID:             asset.ID,
		RequesterID:         fallbackRequester(p.RequesterID, actor),
		OrgNodeID:           asset.OrgNodeID,
		Problem:             strings.TrimSpace(p.Problem),
		Vendor:              strings.TrimSpace(p.Vendor),
		EstimatedCostCents:  p.EstimatedCostCents,
		EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
		Status:              repairStatusSubmitted,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	// 9. 调用“s.repairs.Create”校验“asset.CreateRepair”的业务前置条件或分支条件
	if err := s.repairs.Create(ctx, item); err != nil {
		return nil, err
	}
	// 10. 调用“s.startWorkflow”校验“asset.CreateRepair”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_repair", "asset_repair", item.ID, asset.OrgNodeID, map[string]any{"estimated_cost_cents": item.EstimatedCostCents}, item.RequesterID); err != nil {
		return nil, err
	}
	// 11. 调用“s.writeAudit”获取或更新“asset.CreateRepair”的业务数据
	s.writeAudit(ctx, "asset_repair.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	// 12. 返回“asset.CreateRepair”的业务处理结果
	return item, nil
}

func (s *Service) GetRepair(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error) {
	// 1. 调用“s.repairs.GetByID”生成并返回“asset.GetRepair”的业务处理结果
	return s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListRepairs(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error) {
	// 1. 调用“s.repairs.List”生成并返回“asset.ListRepairs”的业务处理结果
	return s.repairs.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetRepair, error) {
	// 1. 调用“s.repairs.GetByID”获取或更新“asset.ResubmitRepair”的业务数据
	item, err := s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.ResubmitRepair”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“asset.ResubmitRepair”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“asset.ResubmitRepair”的业务前置条件或分支条件
	if item.Status != repairStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“s.assets.GetByID”获取或更新“asset.ResubmitRepair”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	// 6. 在“asset.ResubmitRepair”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“asset.ResubmitRepair”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 8. 在“asset.ResubmitRepair”中计算并保存业务中间结果
	item.Status = repairStatusSubmitted
	// 9. 调用“UTC”获取或更新“asset.ResubmitRepair”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 10. 调用“s.repairs.Update”校验“asset.ResubmitRepair”的业务前置条件或分支条件
	if err := s.repairs.Update(ctx, item); err != nil {
		return nil, err
	}
	// 11. 调用“s.startWorkflow”校验“asset.ResubmitRepair”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_repair", "asset_repair", item.ID, asset.OrgNodeID, map[string]any{"estimated_cost_cents": item.EstimatedCostCents}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 12. 调用“s.writeAudit”获取或更新“asset.ResubmitRepair”的业务数据
	s.writeAudit(ctx, "asset_repair.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 13. 返回“asset.ResubmitRepair”的业务处理结果
	return item, nil
}

func (s *Service) CompleteRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string, actualCostCents int64) (*entities.AssetRepair, error) {
	// 1. 调用“s.repairs.GetByID”获取或更新“asset.CompleteRepair”的业务数据
	item, err := s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.CompleteRepair”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if item.Status != repairStatusApproved {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“s.assets.GetByID”获取或更新“asset.CompleteRepair”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	// 6. 在“asset.CompleteRepair”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 8. 调用“errors.New”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if item.PriorAssetStatus == "" {
		return nil, errors.New("INVALID_STATUS")
	}
	// 9. 在“asset.CompleteRepair”中计算并保存业务中间结果
	holder := asset.HolderUserID
	// 10. 在“asset.CompleteRepair”中校验业务分支条件
	if item.PriorAssetStatus != assetStatusAssigned {
		holder = nil
	}
	// 11. 调用“UTC”获取或更新“asset.CompleteRepair”的业务数据
	now := time.Now().UTC()
	// 12. 在“asset.CompleteRepair”中计算并保存业务中间结果
	item.ActualCostCents = actualCostCents
	// 13. 在“asset.CompleteRepair”中计算并保存业务中间结果
	item.Status = repairStatusCompleted
	// 14. 在“asset.CompleteRepair”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 15. 调用“s.repairs.Update”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if err := s.repairs.Update(ctx, item); err != nil {
		return nil, err
	}
	// 16. 调用“s.transitionAsset”校验“asset.CompleteRepair”的业务前置条件或分支条件
	if err := s.transitionAsset(ctx, asset, holder, item.PriorAssetStatus, actorID, "repair_completed", "AssetRepair", item.ID, map[string]any{"repair_id": item.ID, "actual_cost_cents": item.ActualCostCents}); err != nil {
		return nil, err
	}
	// 17. 调用“s.writeAudit”获取或更新“asset.CompleteRepair”的业务数据
	s.writeAudit(ctx, "asset_repair.completed", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 18. 返回“asset.CompleteRepair”的业务处理结果
	return item, nil
}

func (s *Service) CreateScrap(ctx context.Context, actor *authdomain.ActorScope, p ScrapParams) (*entities.AssetScrap, error) {
	// 1. 调用“s.ensureAssetWriteRole”校验“asset.CreateScrap”的业务前置条件或分支条件
	if err := s.ensureAssetWriteRole(actor, "admin", "owner", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	// 2. 调用“s.assets.GetByID”获取或更新“asset.CreateScrap”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	// 3. 在“asset.CreateScrap”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“asset.CreateScrap”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 5. 调用“errors.New”校验“asset.CreateScrap”的业务前置条件或分支条件
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	// 6. 调用“strings.TrimSpace”校验“asset.CreateScrap”的业务前置条件或分支条件
	if strings.TrimSpace(p.Reason) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	// 7. 调用“UTC”获取或更新“asset.CreateScrap”的业务数据
	now := time.Now().UTC()
	// 8. 调用“uuid.NewString”获取或更新“asset.CreateScrap”的业务数据
	item := &entities.AssetScrap{
		ID:                  uuid.NewString(),
		No:                  shared.GenerateDocNo("AS", now),
		AssetID:             asset.ID,
		RequesterID:         fallbackRequester(p.RequesterID, actor),
		OrgNodeID:           asset.OrgNodeID,
		Reason:              strings.TrimSpace(p.Reason),
		ResidualValueCents:  p.ResidualValueCents,
		EvidenceAttachments: shared.NormalizeAttachmentRefs(p.EvidenceAttachments),
		Status:              scrapStatusSubmitted,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	// 9. 调用“s.scraps.Create”校验“asset.CreateScrap”的业务前置条件或分支条件
	if err := s.scraps.Create(ctx, item); err != nil {
		return nil, err
	}
	// 10. 调用“s.startWorkflow”校验“asset.CreateScrap”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_scrap", "asset_scrap", item.ID, asset.OrgNodeID, map[string]any{}, item.RequesterID); err != nil {
		return nil, err
	}
	// 11. 调用“s.writeAudit”获取或更新“asset.CreateScrap”的业务数据
	s.writeAudit(ctx, "asset_scrap.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	// 12. 返回“asset.CreateScrap”的业务处理结果
	return item, nil
}

func (s *Service) GetScrap(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error) {
	// 1. 调用“s.scraps.GetByID”生成并返回“asset.GetScrap”的业务处理结果
	return s.scraps.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListScraps(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error) {
	// 1. 调用“s.scraps.List”生成并返回“asset.ListScraps”的业务处理结果
	return s.scraps.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitScrap(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetScrap, error) {
	// 1. 调用“s.scraps.GetByID”获取或更新“asset.ResubmitScrap”的业务数据
	item, err := s.scraps.GetByID(ctx, actor, strings.TrimSpace(id))
	// 2. 在“asset.ResubmitScrap”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“errors.New”校验“asset.ResubmitScrap”的业务前置条件或分支条件
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 调用“errors.New”校验“asset.ResubmitScrap”的业务前置条件或分支条件
	if item.Status != scrapStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	// 5. 调用“s.assets.GetByID”获取或更新“asset.ResubmitScrap”的业务数据
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	// 6. 在“asset.ResubmitScrap”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“errors.New”校验“asset.ResubmitScrap”的业务前置条件或分支条件
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 8. 在“asset.ResubmitScrap”中计算并保存业务中间结果
	item.Status = scrapStatusSubmitted
	// 9. 调用“UTC”获取或更新“asset.ResubmitScrap”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 10. 调用“s.scraps.Update”校验“asset.ResubmitScrap”的业务前置条件或分支条件
	if err := s.scraps.Update(ctx, item); err != nil {
		return nil, err
	}
	// 11. 调用“s.startWorkflow”校验“asset.ResubmitScrap”的业务前置条件或分支条件
	if err := s.startWorkflow(ctx, "asset_scrap", "asset_scrap", item.ID, asset.OrgNodeID, map[string]any{}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	// 12. 调用“s.writeAudit”获取或更新“asset.ResubmitScrap”的业务数据
	s.writeAudit(ctx, "asset_scrap.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 13. 返回“asset.ResubmitScrap”的业务处理结果
	return item, nil
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, bizType, documentID, actorID string) error {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.HandleWorkflowApproved”的业务数据
	switch strings.TrimSpace(bizType) {
	case "asset_claim":
		return s.handleClaimApproved(ctx, documentID, actorID)
	case "asset_repair":
		return s.handleRepairApproved(ctx, documentID, actorID)
	case "asset_scrap":
		return s.handleScrapApproved(ctx, documentID, actorID)
	default:
		return nil
	}
}

func (s *Service) HandleWorkflowRejected(ctx context.Context, bizType, documentID, actorID string) error {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.HandleWorkflowRejected”的业务数据
	switch strings.TrimSpace(bizType) {
	case "asset_claim":
		return s.rollbackClaim(ctx, documentID, actorID)
	case "asset_repair":
		return s.rollbackRepair(ctx, documentID, actorID)
	case "asset_scrap":
		return s.rollbackScrap(ctx, documentID, actorID)
	default:
		return nil
	}
}

func (s *Service) handleClaimApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.claims.GetByID”获取或更新“asset.handleClaimApproved”的业务数据
	item, err := s.claims.GetByID(ctx, nil, documentID)
	// 2. 在“asset.handleClaimApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 在“asset.handleClaimApproved”中校验业务分支条件
	if item == nil || item.Status != claimStatusSubmitted {
		return nil
	}
	// 4. 调用“s.assets.GetByID”获取或更新“asset.handleClaimApproved”的业务数据
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	// 5. 在“asset.handleClaimApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“errors.New”校验“asset.handleClaimApproved”的业务前置条件或分支条件
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	// 7. 调用“s.transitionAsset”校验“asset.handleClaimApproved”的业务前置条件或分支条件
	if err := s.transitionAsset(ctx, asset, &item.RequesterID, assetStatusAssigned, actorID, "assigned", "AssetClaim", item.ID, map[string]any{"claim_id": item.ID}); err != nil {
		return err
	}
	// 8. 在“asset.handleClaimApproved”中计算并保存业务中间结果
	item.Status = claimStatusApproved
	// 9. 调用“UTC”获取或更新“asset.handleClaimApproved”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 10. 调用“s.claims.Update”校验“asset.handleClaimApproved”的业务前置条件或分支条件
	if err := s.claims.Update(ctx, item); err != nil {
		return err
	}
	// 11. 调用“s.writeAudit”获取或更新“asset.handleClaimApproved”的业务数据
	s.writeAudit(ctx, "asset_claim.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 12. 返回“asset.handleClaimApproved”的业务处理结果
	return nil
}

func (s *Service) handleRepairApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.repairs.GetByID”获取或更新“asset.handleRepairApproved”的业务数据
	item, err := s.repairs.GetByID(ctx, nil, documentID)
	// 2. 在“asset.handleRepairApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 在“asset.handleRepairApproved”中校验业务分支条件
	if item == nil || item.Status != repairStatusSubmitted {
		return nil
	}
	// 4. 调用“s.assets.GetByID”获取或更新“asset.handleRepairApproved”的业务数据
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	// 5. 在“asset.handleRepairApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“errors.New”校验“asset.handleRepairApproved”的业务前置条件或分支条件
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	// 7. 在“asset.handleRepairApproved”中计算并保存业务中间结果
	item.PriorAssetStatus = asset.Status
	// 8. 调用“s.transitionAsset”校验“asset.handleRepairApproved”的业务前置条件或分支条件
	if err := s.transitionAsset(ctx, asset, asset.HolderUserID, assetStatusUnderRepair, actorID, "repair_started", "AssetRepair", item.ID, map[string]any{"repair_id": item.ID, "prior_status": item.PriorAssetStatus}); err != nil {
		return err
	}
	// 9. 在“asset.handleRepairApproved”中计算并保存业务中间结果
	item.Status = repairStatusApproved
	// 10. 调用“UTC”获取或更新“asset.handleRepairApproved”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 11. 调用“s.repairs.Update”校验“asset.handleRepairApproved”的业务前置条件或分支条件
	if err := s.repairs.Update(ctx, item); err != nil {
		return err
	}
	// 12. 调用“s.writeAudit”获取或更新“asset.handleRepairApproved”的业务数据
	s.writeAudit(ctx, "asset_repair.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 13. 返回“asset.handleRepairApproved”的业务处理结果
	return nil
}

func (s *Service) handleScrapApproved(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.scraps.GetByID”获取或更新“asset.handleScrapApproved”的业务数据
	item, err := s.scraps.GetByID(ctx, nil, documentID)
	// 2. 在“asset.handleScrapApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 在“asset.handleScrapApproved”中校验业务分支条件
	if item == nil || item.Status != scrapStatusSubmitted {
		return nil
	}
	// 4. 调用“s.assets.GetByID”获取或更新“asset.handleScrapApproved”的业务数据
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	// 5. 在“asset.handleScrapApproved”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“errors.New”校验“asset.handleScrapApproved”的业务前置条件或分支条件
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	// 7. 调用“s.transitionAsset”校验“asset.handleScrapApproved”的业务前置条件或分支条件
	if err := s.transitionAsset(ctx, asset, nil, assetStatusRetired, actorID, "scrapped", "AssetScrap", item.ID, map[string]any{"scrap_id": item.ID}); err != nil {
		return err
	}
	// 8. 在“asset.handleScrapApproved”中计算并保存业务中间结果
	item.Status = scrapStatusApproved
	// 9. 调用“UTC”获取或更新“asset.handleScrapApproved”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 10. 调用“s.scraps.Update”校验“asset.handleScrapApproved”的业务前置条件或分支条件
	if err := s.scraps.Update(ctx, item); err != nil {
		return err
	}
	// 11. 调用“s.writeAudit”获取或更新“asset.handleScrapApproved”的业务数据
	s.writeAudit(ctx, "asset_scrap.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 12. 返回“asset.handleScrapApproved”的业务处理结果
	return nil
}

func (s *Service) rollbackClaim(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.claims.GetByID”获取或更新“asset.rollbackClaim”的业务数据
	item, err := s.claims.GetByID(ctx, nil, documentID)
	// 2. 在“asset.rollbackClaim”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“asset.rollbackClaim”的业务前置条件或分支条件
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“asset.rollbackClaim”中计算并保存业务中间结果
	item.Status = claimStatusDraft
	// 5. 调用“UTC”获取或更新“asset.rollbackClaim”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.claims.Update”校验“asset.rollbackClaim”的业务前置条件或分支条件
	if err := s.claims.Update(ctx, item); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“asset.rollbackClaim”的业务数据
	s.writeAudit(ctx, "asset_claim.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 8. 返回“asset.rollbackClaim”的业务处理结果
	return nil
}

func (s *Service) rollbackRepair(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.repairs.GetByID”获取或更新“asset.rollbackRepair”的业务数据
	item, err := s.repairs.GetByID(ctx, nil, documentID)
	// 2. 在“asset.rollbackRepair”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“asset.rollbackRepair”的业务前置条件或分支条件
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“asset.rollbackRepair”中计算并保存业务中间结果
	item.Status = repairStatusDraft
	// 5. 调用“UTC”获取或更新“asset.rollbackRepair”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.repairs.Update”校验“asset.rollbackRepair”的业务前置条件或分支条件
	if err := s.repairs.Update(ctx, item); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“asset.rollbackRepair”的业务数据
	s.writeAudit(ctx, "asset_repair.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 8. 返回“asset.rollbackRepair”的业务处理结果
	return nil
}

func (s *Service) rollbackScrap(ctx context.Context, documentID, actorID string) error {
	// 1. 调用“s.scraps.GetByID”获取或更新“asset.rollbackScrap”的业务数据
	item, err := s.scraps.GetByID(ctx, nil, documentID)
	// 2. 在“asset.rollbackScrap”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“errors.New”校验“asset.rollbackScrap”的业务前置条件或分支条件
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	// 4. 在“asset.rollbackScrap”中计算并保存业务中间结果
	item.Status = scrapStatusDraft
	// 5. 调用“UTC”获取或更新“asset.rollbackScrap”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 6. 调用“s.scraps.Update”校验“asset.rollbackScrap”的业务前置条件或分支条件
	if err := s.scraps.Update(ctx, item); err != nil {
		return err
	}
	// 7. 调用“s.writeAudit”获取或更新“asset.rollbackScrap”的业务数据
	s.writeAudit(ctx, "asset_scrap.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	// 8. 返回“asset.rollbackScrap”的业务处理结果
	return nil
}

func (s *Service) transitionAsset(ctx context.Context, asset *entities.Asset, holder *string, nextStatus, actorID, eventType, bizType, bizID string, payload map[string]any) error {
	// 1. 调用“errors.New”校验“asset.transitionAsset”的业务前置条件或分支条件
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	// 2. 调用“errors.New”校验“asset.transitionAsset”的业务前置条件或分支条件
	if s.txManager == nil {
		return errors.New("tx manager unavailable")
	}
	// 3. 在“asset.transitionAsset”中计算并保存业务中间结果
	fromStatus := asset.Status
	// 4. 调用“UTC”获取或更新“asset.transitionAsset”的业务数据
	now := time.Now().UTC()
	// 5. 在“asset.transitionAsset”中计算并保存业务中间结果
	nextAsset := *asset
	// 6. 在“asset.transitionAsset”中计算并保存业务中间结果
	nextAsset.Status = nextStatus
	// 7. 在“asset.transitionAsset”中计算并保存业务中间结果
	nextAsset.HolderUserID = holder
	// 8. 在“asset.transitionAsset”中计算并保存业务中间结果
	nextAsset.UpdatedAt = now
	// 9. 调用“uuid.NewString”获取或更新“asset.transitionAsset”的业务数据
	event := entities.AssetEvent{
		ID:          uuid.NewString(),
		AssetID:     asset.ID,
		EventType:   eventType,
		FromStatus:  stringPtr(fromStatus),
		ToStatus:    nextStatus,
		ActorUserID: strings.TrimSpace(actorID),
		BizRefType:  bizType,
		BizRefID:    bizID,
		PayloadJSON: entities.JSONValue(payload),
		OccurredAt:  now,
	}
	// 10. 调用“event.PayloadJSON.Value”获取或更新“asset.transitionAsset”的业务数据
	payloadJSON, err := event.PayloadJSON.Value()
	// 11. 在“asset.transitionAsset”中校验业务分支条件
	if err != nil {
		return err
	}
	// 12. 调用“s.txManager.Exec”校验“asset.transitionAsset”的业务前置条件或分支条件
	if err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		tag, err := tx.Exec(txCtx, `
			UPDATE assets
			SET status = $2,
			    holder_user_id = $3,
			    updated_at = $4
			WHERE id = $1
		`, nextAsset.ID, nextAsset.Status, nextAsset.HolderUserID, nextAsset.UpdatedAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errors.New("NOT_FOUND")
		}
		_, err = tx.Exec(txCtx, `
			INSERT INTO asset_events (
				id, asset_id, event_type, from_status, to_status, actor_user_id, biz_ref_type, biz_ref_id, payload_json, occurred_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, event.ID, event.AssetID, event.EventType, event.FromStatus, event.ToStatus, event.ActorUserID, event.BizRefType, event.BizRefID, payloadJSON, event.OccurredAt)
		return err
	}); err != nil {
		return err
	}
	// 13. 在“asset.transitionAsset”中计算并保存业务中间结果
	*asset = nextAsset
	// 14. 返回“asset.transitionAsset”的业务处理结果
	return nil
}

func (s *Service) buildAssetDetail(ctx context.Context, actor *authdomain.ActorScope, item *entities.Asset) (*AssetDetail, error) {
	// 1. 调用“s.buildAssetListItem”获取或更新“asset.buildAssetDetail”的业务数据
	listItem, err := s.buildAssetListItem(ctx, item)
	// 2. 在“asset.buildAssetDetail”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“s.events.ListByAssetID”获取或更新“asset.buildAssetDetail”的业务数据
	events, err := s.events.ListByAssetID(ctx, actor, item.ID)
	// 4. 在“asset.buildAssetDetail”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“make”获取或更新“asset.buildAssetDetail”的业务数据
	timeline := make([]AssetEventTimeline, 0, len(events))
	// 6. 调用“strings.TrimSpace”遍历并处理“asset.buildAssetDetail”的业务数据
	for _, event := range events {
		actorView := AssetHolderView{UserID: event.ActorUserID}
		if s.users != nil && strings.TrimSpace(event.ActorUserID) != "" {
			if user, err := s.users.GetByID(ctx, event.ActorUserID); err == nil && user != nil {
				actorView.Name = user.Nickname
			}
		}
		timeline = append(timeline, AssetEventTimeline{
			ID:         event.ID,
			EventType:  event.EventType,
			FromStatus: stringValue(event.FromStatus),
			ToStatus:   event.ToStatus,
			Actor:      actorView,
			BizRefType: event.BizRefType,
			BizRefID:   event.BizRefID,
			OccurredAt: event.OccurredAt,
		})
	}
	// 7. 返回“asset.buildAssetDetail”的业务处理结果
	return &AssetDetail{Asset: listItem, Events: timeline}, nil
}

func (s *Service) buildAssetListItem(ctx context.Context, item *entities.Asset) (AssetListItem, error) {
	// 1. 在“asset.buildAssetListItem”中计算并保存业务中间结果
	out := AssetListItem{Asset: *item}
	// 2. 调用“s.categories.GetByID”校验“asset.buildAssetListItem”的业务前置条件或分支条件
	if s.categories != nil {
		category, err := s.categories.GetByID(ctx, item.CategoryID)
		if err != nil {
			return out, err
		}
		if category != nil {
			out.Category = AssetCategoryView{ID: category.ID, Path: category.Path, Name: category.Name}
		}
	}
	// 3. 调用“s.users.GetByID”校验“asset.buildAssetListItem”的业务前置条件或分支条件
	if item.HolderUserID != nil && s.users != nil {
		user, err := s.users.GetByID(ctx, strings.TrimSpace(*item.HolderUserID))
		if err != nil {
			return out, err
		}
		if user != nil {
			out.Holder = AssetHolderView{UserID: user.ID, Name: user.Nickname}
		}
	}
	// 4. 调用“s.stores.GetByID”校验“asset.buildAssetListItem”的业务前置条件或分支条件
	if item.StoreID != nil && s.stores != nil {
		store, err := s.stores.GetByID(ctx, strings.TrimSpace(*item.StoreID))
		if err != nil {
			return out, err
		}
		if store != nil {
			out.Store = AssetStoreView{ID: store.ID, Name: firstNonEmpty(store.Contact, store.ID)}
		}
	}
	// 5. 返回“asset.buildAssetListItem”的业务处理结果
	return out, nil
}

func (s *Service) resolveCategoryPlacement(ctx context.Context, parentID, code string) (*string, string, int, error) {
	// 1. 调用“normalizeAssetCode”获取或更新“asset.resolveCategoryPlacement”的业务数据
	code = normalizeAssetCode(code)
	// 2. 调用“errors.New”校验“asset.resolveCategoryPlacement”的业务前置条件或分支条件
	if code == "" {
		return nil, "", 0, errors.New("INVALID_REQUEST")
	}
	// 3. 调用“strings.TrimSpace”校验“asset.resolveCategoryPlacement”的业务前置条件或分支条件
	if parentID = strings.TrimSpace(parentID); parentID == "" {
		return nil, "/" + code, 0, nil
	}
	// 4. 调用“s.categories.GetByID”获取或更新“asset.resolveCategoryPlacement”的业务数据
	parent, err := s.categories.GetByID(ctx, parentID)
	// 5. 在“asset.resolveCategoryPlacement”中校验业务分支条件
	if err != nil {
		return nil, "", 0, err
	}
	// 6. 调用“errors.New”校验“asset.resolveCategoryPlacement”的业务前置条件或分支条件
	if parent == nil {
		return nil, "", 0, errors.New("PARENT_CATEGORY_NOT_FOUND")
	}
	// 7. 调用“errors.New”校验“asset.resolveCategoryPlacement”的业务前置条件或分支条件
	if parent.Depth >= 5 {
		return nil, "", 0, errors.New("ASSET_CATEGORY_DEPTH_EXCEEDED")
	}
	// 8. 返回“asset.resolveCategoryPlacement”的业务处理结果
	return &parent.ID, parent.Path + "/" + code, parent.Depth + 1, nil
}

func (s *Service) resolveAssetScope(ctx context.Context, actor *authdomain.ActorScope, storeID, orgNodeID string) (string, string, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.resolveAssetScope”的业务数据
	storeID = strings.TrimSpace(storeID)
	// 2. 调用“strings.TrimSpace”获取或更新“asset.resolveAssetScope”的业务数据
	orgNodeID = strings.TrimSpace(orgNodeID)
	// 3. 调用“len”校验“asset.resolveAssetScope”的业务前置条件或分支条件
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		if storeID == "" {
			if len(actor.StoreIDs) == 1 {
				storeID = actor.StoreIDs[0]
			} else {
				return "", "", errors.New("STORE_REQUIRED")
			}
		}
		allowed := false
		for _, id := range actor.StoreIDs {
			if id == storeID {
				allowed = true
				break
			}
		}
		if !allowed {
			return "", "", errors.New("FORBIDDEN")
		}
	}
	// 4. 调用“s.stores.GetByID”校验“asset.resolveAssetScope”的业务前置条件或分支条件
	if storeID != "" {
		store, err := s.stores.GetByID(ctx, storeID)
		if err != nil {
			return "", "", err
		}
		if store == nil {
			return "", "", errors.New("STORE_NOT_FOUND")
		}
		return store.ID, store.OrgNodeID, nil
	}
	// 5. 调用“errors.New”校验“asset.resolveAssetScope”的业务前置条件或分支条件
	if orgNodeID == "" {
		return "", "", errors.New("ORG_NODE_REQUIRED")
	}
	// 6. 调用“s.orgs.GetByID”校验“asset.resolveAssetScope”的业务前置条件或分支条件
	if s.orgs != nil {
		node, err := s.orgs.GetByID(ctx, orgNodeID)
		if err != nil {
			return "", "", err
		}
		if node == nil {
			return "", "", errors.New("ORG_NODE_NOT_FOUND")
		}
	}
	// 7. 返回“asset.resolveAssetScope”的业务处理结果
	return "", orgNodeID, nil
}

func (s *Service) ensureAssetWriteRole(actor *authdomain.ActorScope, allowed ...string) error {
	// 1. 调用“errors.New”校验“asset.ensureAssetWriteRole”的业务前置条件或分支条件
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“asset.ensureAssetWriteRole”的业务数据
	role := strings.TrimSpace(actor.BaseRole)
	// 3. 调用“errors.New”校验“asset.ensureAssetWriteRole”的业务前置条件或分支条件
	if role == "" {
		return errors.New("ROLE_REQUIRED")
	}
	// 4. 在“asset.ensureAssetWriteRole”中遍历业务数据并逐项处理
	for _, item := range allowed {
		if role == item {
			return nil
		}
	}
	// 5. 调用“errors.New”生成并返回“asset.ensureAssetWriteRole”的业务处理结果
	return errors.New("FORBIDDEN")
}

func (s *Service) startWorkflow(ctx context.Context, code, bizType, bizID, orgNodeID string, vars map[string]any, actorID string) error {
	// 1. 调用“errors.New”校验“asset.startWorkflow”的业务前置条件或分支条件
	if s.workflow == nil {
		return errors.New("service unavailable")
	}
	// 2. 调用“s.workflow.Start”获取或更新“asset.startWorkflow”的业务数据
	_, err := s.workflow.Start(ctx, code, workflowdomain.BizRef{
		Type:      bizType,
		ID:        bizID,
		OrgNodeID: orgNodeID,
	}, vars, strings.TrimSpace(actorID))
	// 3. 返回“asset.startWorkflow”的业务处理结果
	return err
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	// 1. 在“asset.writeAudit”中校验业务分支条件
	if s.q == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“asset.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.q, action, assetDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func normalizeAssetCode(code string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.normalizeAssetCode”的业务数据
	code = strings.TrimSpace(strings.ToUpper(code))
	// 2. 在“asset.normalizeAssetCode”中校验业务分支条件
	if code == "" {
		return ""
	}
	// 3. 在“asset.normalizeAssetCode”中声明业务处理所需数据
	var b strings.Builder
	// 4. 调用“b.WriteRune”遍历并处理“asset.normalizeAssetCode”的业务数据
	for _, ch := range code {
		switch {
		case ch >= 'A' && ch <= 'Z':
			b.WriteRune(ch)
		case ch >= '0' && ch <= '9':
			b.WriteRune(ch)
		case ch == '-' || ch == '_':
			b.WriteRune(ch)
		}
	}
	// 5. 调用“strings.Trim”生成并返回“asset.normalizeAssetCode”的业务处理结果
	return strings.Trim(b.String(), "-_")
}

func normalizeDatePtr(v *time.Time) *time.Time {
	// 1. 调用“v.IsZero”校验“asset.normalizeDatePtr”的业务前置条件或分支条件
	if v == nil || v.IsZero() {
		return nil
	}
	// 2. 调用“Truncate”获取或更新“asset.normalizeDatePtr”的业务数据
	ts := v.UTC().Truncate(24 * time.Hour)
	// 3. 返回“asset.normalizeDatePtr”的业务处理结果
	return &ts
}

func fallbackRequester(requesterID string, actor *authdomain.ActorScope) string {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.fallbackRequester”的业务数据
	requesterID = strings.TrimSpace(requesterID)
	// 2. 在“asset.fallbackRequester”中校验业务分支条件
	if requesterID != "" {
		return requesterID
	}
	// 3. 在“asset.fallbackRequester”中校验业务分支条件
	if actor == nil {
		return ""
	}
	// 4. 调用“strings.TrimSpace”生成并返回“asset.fallbackRequester”的业务处理结果
	return strings.TrimSpace(actor.UserID)
}

func stringPtr(v string) *string {
	// 1. 调用“strings.TrimSpace”获取或更新“asset.stringPtr”的业务数据
	value := strings.TrimSpace(v)
	// 2. 在“asset.stringPtr”中校验业务分支条件
	if value == "" {
		return nil
	}
	// 3. 返回“asset.stringPtr”的业务处理结果
	return &value
}

func stringValue(v *string) string {
	// 1. 在“asset.stringValue”中校验业务分支条件
	if v == nil {
		return ""
	}
	// 2. 调用“strings.TrimSpace”生成并返回“asset.stringValue”的业务处理结果
	return strings.TrimSpace(*v)
}

func firstNonEmpty(values ...string) string {
	// 1. 调用“strings.TrimSpace”遍历并处理“asset.firstNonEmpty”的业务数据
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	// 2. 返回“asset.firstNonEmpty”的业务处理结果
	return ""
}

func (s *Service) rewriteCategorySubtree(ctx context.Context, item *entities.AssetCategory, oldPath string, oldDepth int, now time.Time) (*entities.AssetCategory, error) {
	// 1. 调用“errors.New”校验“asset.rewriteCategorySubtree”的业务前置条件或分支条件
	if s.txManager == nil {
		return nil, errors.New("tx manager unavailable")
	}
	// 2. 调用“s.categories.ListSubtree”获取或更新“asset.rewriteCategorySubtree”的业务数据
	subtree, err := s.categories.ListSubtree(ctx, oldPath)
	// 3. 在“asset.rewriteCategorySubtree”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“s.txManager.Exec”校验“asset.rewriteCategorySubtree”的业务前置条件或分支条件
	if err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		item.UpdatedAt = now
		tag, err := tx.Exec(txCtx, `
			UPDATE asset_categories
			SET parent_id = $2,
			    code = $3,
			    name = $4,
			    path = $5,
			    depth = $6,
			    status = $7,
			    updated_at = $8
			WHERE id = $1
		`, item.ID, item.ParentID, item.Code, item.Name, item.Path, item.Depth, item.Status, item.UpdatedAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errors.New("NOT_FOUND")
		}
		for _, child := range subtree {
			if child.ID == item.ID {
				continue
			}
			child.Path = strings.Replace(child.Path, oldPath, item.Path, 1)
			child.Depth = item.Depth + (child.Depth - oldDepth)
			child.UpdatedAt = now
			if _, err := tx.Exec(txCtx, `
				UPDATE asset_categories
				SET path = $2,
				    depth = $3,
				    updated_at = $4
				WHERE id = $1
			`, child.ID, child.Path, child.Depth, child.UpdatedAt); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	// 5. 返回“asset.rewriteCategorySubtree”的业务处理结果
	return item, nil
}

var _ Contract = (*Service)(nil)

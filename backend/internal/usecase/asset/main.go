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
	s.workflow = engine
	return s
}

func (s *Service) ListCategories(ctx context.Context) ([]entities.AssetCategory, error) {
	return s.categories.List(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, actor *authdomain.ActorScope, p CategoryParams) (*entities.AssetCategory, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	parent, path, depth, err := s.resolveCategoryPlacement(ctx, p.ParentID, p.Code)
	if err != nil {
		return nil, err
	}
	if existing, err := s.categories.GetByParentAndCode(ctx, parent, normalizeAssetCode(p.Code)); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, errors.New("ASSET_CATEGORY_CODE_EXISTS")
	}
	now := time.Now().UTC()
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
	if item.Code == "" || item.Name == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	if err := s.categories.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateCategory(ctx context.Context, actor *authdomain.ActorScope, id string, p CategoryParams) (*entities.AssetCategory, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	oldPath := item.Path
	oldDepth := item.Depth
	if code := normalizeAssetCode(p.Code); code != "" && code != item.Code {
		if existing, err := s.categories.GetByParentAndCode(ctx, item.ParentID, code); err != nil {
			return nil, err
		} else if existing != nil && existing.ID != item.ID {
			return nil, errors.New("ASSET_CATEGORY_CODE_EXISTS")
		}
		item.Code = code
	}
	if name := strings.TrimSpace(p.Name); name != "" {
		item.Name = name
	}
	parentRef, path, depth, err := s.resolveCategoryPlacement(ctx, stringValue(item.ParentID), item.Code)
	if err != nil {
		return nil, err
	}
	item.ParentID = parentRef
	item.Path = path
	item.Depth = depth
	now := time.Now().UTC()
	if oldPath == item.Path {
		item.UpdatedAt = now
		if err := s.categories.Update(ctx, item); err != nil {
			return nil, err
		}
		return item, nil
	}
	return s.rewriteCategorySubtree(ctx, item, oldPath, oldDepth, now)
}

func (s *Service) ReparentCategory(ctx context.Context, actor *authdomain.ActorScope, id, parentID string) (*entities.AssetCategory, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	var nextParent *entities.AssetCategory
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
	parentRef, path, depth, err := s.resolveCategoryPlacement(ctx, parentID, item.Code)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	oldPath := item.Path
	oldDepth := item.Depth
	item.ParentID = parentRef
	item.Path = path
	item.Depth = depth
	return s.rewriteCategorySubtree(ctx, item, oldPath, oldDepth, now)
}

func (s *Service) InactivateCategory(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetCategory, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	item, err := s.categories.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	subtree, err := s.categories.ListSubtree(ctx, item.Path)
	if err != nil {
		return nil, err
	}
	for _, child := range subtree {
		if child.ID == item.ID {
			continue
		}
		if child.Status == "active" {
			return nil, errors.New("asset_category_in_use")
		}
	}
	count, err := s.categories.CountActiveAssetRefs(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("asset_category_in_use")
	}
	item.Status = "inactive"
	item.UpdatedAt = time.Now().UTC()
	if err := s.categories.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) CreateAsset(ctx context.Context, actor *authdomain.ActorScope, p AssetParams) (*entities.Asset, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Code) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.CategoryID) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	category, err := s.categories.GetByID(ctx, p.CategoryID)
	if err != nil {
		return nil, err
	}
	if category == nil || category.Status != "active" {
		return nil, errors.New("CATEGORY_NOT_FOUND")
	}
	storeID, orgNodeID, err := s.resolveAssetScope(ctx, actor, p.StoreID, p.OrgNodeID)
	if err != nil {
		return nil, err
	}
	if supplierID := strings.TrimSpace(p.SupplierID); supplierID != "" && s.suppliers != nil {
		item, err := s.suppliers.GetByID(ctx, supplierID)
		if err != nil {
			return nil, err
		}
		if item == nil {
			return nil, errors.New("SUPPLIER_NOT_FOUND")
		}
	}
	now := time.Now().UTC()
	var storeRef *string
	if storeID != "" {
		storeRef = &storeID
	}
	var supplierRef *string
	if supplierID := strings.TrimSpace(p.SupplierID); supplierID != "" {
		supplierRef = &supplierID
	}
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
	if err := s.assets.Create(ctx, item); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset.registered", item.ID, item.Code, actor.UserID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) UpdateAsset(ctx context.Context, actor *authdomain.ActorScope, id string, p AssetUpdateParams) (*entities.Asset, error) {
	if err := s.ensureAssetWriteRole(actor, "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	item, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if name := strings.TrimSpace(p.Name); name != "" {
		item.Name = name
	}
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
	if p.StoreID != "" {
		storeID, orgNodeID, err := s.resolveAssetScope(ctx, actor, p.StoreID, "")
		if err != nil {
			return nil, err
		}
		item.StoreID = &storeID
		item.OrgNodeID = orgNodeID
	}
	item.PurchaseDate = normalizeDatePtr(p.PurchaseDate)
	item.PurchaseCostCents = p.PurchaseCostCents
	item.WarrantyUntil = normalizeDatePtr(p.WarrantyUntil)
	item.SpecJSON = entities.JSONValue(p.SpecJSON)
	item.Remark = strings.TrimSpace(p.Remark)
	item.PhotoAttachments = shared.NormalizeAttachmentRefs(p.PhotoAttachments)
	item.UpdatedAt = time.Now().UTC()
	if err := s.assets.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) GetAsset(ctx context.Context, actor *authdomain.ActorScope, id string) (*AssetDetail, error) {
	item, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}
	return s.buildAssetDetail(ctx, actor, item)
}

func (s *Service) GetAssetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*AssetDetail, error) {
	item, err := s.assets.GetByCode(ctx, actor, strings.TrimSpace(code))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}
	return s.buildAssetDetail(ctx, actor, item)
}

func (s *Service) ListAssets(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]AssetListItem, error) {
	items, err := s.assets.List(ctx, actor, status, limit)
	if err != nil {
		return nil, err
	}
	result := make([]AssetListItem, 0, len(items))
	for idx := range items {
		listItem, err := s.buildAssetListItem(ctx, &items[idx])
		if err != nil {
			return nil, err
		}
		result = append(result, listItem)
	}
	return result, nil
}

func (s *Service) CreateClaim(ctx context.Context, actor *authdomain.ActorScope, p ClaimParams) (*entities.AssetClaim, error) {
	if err := s.ensureAssetWriteRole(actor, "store_clerk", "store_manager", "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	now := time.Now().UTC()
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
	if err := s.claims.Create(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_claim", "asset_claim", item.ID, asset.OrgNodeID, map[string]any{}, item.RequesterID); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_claim.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	return item, nil
}

func (s *Service) GetClaim(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error) {
	return s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListClaims(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error) {
	return s.claims.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error) {
	item, err := s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != claimStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	item.Status = claimStatusSubmitted
	item.UpdatedAt = time.Now().UTC()
	if err := s.claims.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_claim", "asset_claim", item.ID, asset.OrgNodeID, map[string]any{}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_claim.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) ReturnClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error) {
	item, err := s.claims.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != claimStatusApproved {
		return nil, errors.New("INVALID_STATUS")
	}
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	now := time.Now().UTC()
	item.Status = claimStatusReturned
	item.UpdatedAt = now
	if err := s.claims.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.transitionAsset(ctx, asset, nil, assetStatusInStock, actorID, "returned", "AssetClaim", item.ID, map[string]any{"claim_id": item.ID}); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_claim.returned", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) CreateRepair(ctx context.Context, actor *authdomain.ActorScope, p RepairParams) (*entities.AssetRepair, error) {
	if err := s.ensureAssetWriteRole(actor, "store_clerk", "store_manager", "supply_chain_lead", "admin", "owner"); err != nil {
		return nil, err
	}
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	if strings.TrimSpace(p.Problem) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	now := time.Now().UTC()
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
	if err := s.repairs.Create(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_repair", "asset_repair", item.ID, asset.OrgNodeID, map[string]any{"estimated_cost_cents": item.EstimatedCostCents}, item.RequesterID); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_repair.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	return item, nil
}

func (s *Service) GetRepair(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error) {
	return s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListRepairs(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error) {
	return s.repairs.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetRepair, error) {
	item, err := s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != repairStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	item.Status = repairStatusSubmitted
	item.UpdatedAt = time.Now().UTC()
	if err := s.repairs.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_repair", "asset_repair", item.ID, asset.OrgNodeID, map[string]any{"estimated_cost_cents": item.EstimatedCostCents}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_repair.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) CompleteRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string, actualCostCents int64) (*entities.AssetRepair, error) {
	item, err := s.repairs.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != repairStatusApproved {
		return nil, errors.New("INVALID_STATUS")
	}
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.PriorAssetStatus == "" {
		return nil, errors.New("INVALID_STATUS")
	}
	holder := asset.HolderUserID
	if item.PriorAssetStatus != assetStatusAssigned {
		holder = nil
	}
	now := time.Now().UTC()
	item.ActualCostCents = actualCostCents
	item.Status = repairStatusCompleted
	item.UpdatedAt = now
	if err := s.repairs.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.transitionAsset(ctx, asset, holder, item.PriorAssetStatus, actorID, "repair_completed", "AssetRepair", item.ID, map[string]any{"repair_id": item.ID, "actual_cost_cents": item.ActualCostCents}); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_repair.completed", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) CreateScrap(ctx context.Context, actor *authdomain.ActorScope, p ScrapParams) (*entities.AssetScrap, error) {
	if err := s.ensureAssetWriteRole(actor, "admin", "owner", "store_manager", "supply_chain_lead"); err != nil {
		return nil, err
	}
	asset, err := s.assets.GetByID(ctx, actor, strings.TrimSpace(p.AssetID))
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if asset.Status == assetStatusRetired {
		return nil, errors.New("asset_retired")
	}
	if strings.TrimSpace(p.Reason) == "" {
		return nil, errors.New("INVALID_REQUEST")
	}
	now := time.Now().UTC()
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
	if err := s.scraps.Create(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_scrap", "asset_scrap", item.ID, asset.OrgNodeID, map[string]any{}, item.RequesterID); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_scrap.created", item.ID, item.No, item.RequesterID, map[string]any{"status": item.Status, "asset_id": asset.ID})
	return item, nil
}

func (s *Service) GetScrap(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error) {
	return s.scraps.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) ListScraps(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error) {
	return s.scraps.List(ctx, actor, status, limit)
}

func (s *Service) ResubmitScrap(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetScrap, error) {
	item, err := s.scraps.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if item.Status != scrapStatusDraft {
		return nil, errors.New("INVALID_STATUS")
	}
	asset, err := s.assets.GetByID(ctx, actor, item.AssetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.New("NOT_FOUND")
	}
	item.Status = scrapStatusSubmitted
	item.UpdatedAt = time.Now().UTC()
	if err := s.scraps.Update(ctx, item); err != nil {
		return nil, err
	}
	if err := s.startWorkflow(ctx, "asset_scrap", "asset_scrap", item.ID, asset.OrgNodeID, map[string]any{}, strings.TrimSpace(actorID)); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "asset_scrap.resubmitted", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return item, nil
}

func (s *Service) HandleWorkflowApproved(ctx context.Context, bizType, documentID, actorID string) error {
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
	item, err := s.claims.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil || item.Status != claimStatusSubmitted {
		return nil
	}
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	if err != nil {
		return err
	}
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	if err := s.transitionAsset(ctx, asset, &item.RequesterID, assetStatusAssigned, actorID, "assigned", "AssetClaim", item.ID, map[string]any{"claim_id": item.ID}); err != nil {
		return err
	}
	item.Status = claimStatusApproved
	item.UpdatedAt = time.Now().UTC()
	if err := s.claims.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_claim.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) handleRepairApproved(ctx context.Context, documentID, actorID string) error {
	item, err := s.repairs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil || item.Status != repairStatusSubmitted {
		return nil
	}
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	if err != nil {
		return err
	}
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	item.PriorAssetStatus = asset.Status
	if err := s.transitionAsset(ctx, asset, asset.HolderUserID, assetStatusUnderRepair, actorID, "repair_started", "AssetRepair", item.ID, map[string]any{"repair_id": item.ID, "prior_status": item.PriorAssetStatus}); err != nil {
		return err
	}
	item.Status = repairStatusApproved
	item.UpdatedAt = time.Now().UTC()
	if err := s.repairs.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_repair.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) handleScrapApproved(ctx context.Context, documentID, actorID string) error {
	item, err := s.scraps.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil || item.Status != scrapStatusSubmitted {
		return nil
	}
	asset, err := s.assets.GetByID(ctx, nil, item.AssetID)
	if err != nil {
		return err
	}
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	if err := s.transitionAsset(ctx, asset, nil, assetStatusRetired, actorID, "scrapped", "AssetScrap", item.ID, map[string]any{"scrap_id": item.ID}); err != nil {
		return err
	}
	item.Status = scrapStatusApproved
	item.UpdatedAt = time.Now().UTC()
	if err := s.scraps.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_scrap.approved", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) rollbackClaim(ctx context.Context, documentID, actorID string) error {
	item, err := s.claims.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	item.Status = claimStatusDraft
	item.UpdatedAt = time.Now().UTC()
	if err := s.claims.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_claim.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) rollbackRepair(ctx context.Context, documentID, actorID string) error {
	item, err := s.repairs.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	item.Status = repairStatusDraft
	item.UpdatedAt = time.Now().UTC()
	if err := s.repairs.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_repair.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) rollbackScrap(ctx context.Context, documentID, actorID string) error {
	item, err := s.scraps.GetByID(ctx, nil, documentID)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("NOT_FOUND")
	}
	item.Status = scrapStatusDraft
	item.UpdatedAt = time.Now().UTC()
	if err := s.scraps.Update(ctx, item); err != nil {
		return err
	}
	s.writeAudit(ctx, "asset_scrap.rejected", item.ID, item.No, actorID, map[string]any{"status": item.Status})
	return nil
}

func (s *Service) transitionAsset(ctx context.Context, asset *entities.Asset, holder *string, nextStatus, actorID, eventType, bizType, bizID string, payload map[string]any) error {
	if asset == nil {
		return errors.New("NOT_FOUND")
	}
	if s.txManager == nil {
		return errors.New("tx manager unavailable")
	}
	fromStatus := asset.Status
	now := time.Now().UTC()
	nextAsset := *asset
	nextAsset.Status = nextStatus
	nextAsset.HolderUserID = holder
	nextAsset.UpdatedAt = now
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
	payloadJSON, err := event.PayloadJSON.Value()
	if err != nil {
		return err
	}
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
	*asset = nextAsset
	return nil
}

func (s *Service) buildAssetDetail(ctx context.Context, actor *authdomain.ActorScope, item *entities.Asset) (*AssetDetail, error) {
	listItem, err := s.buildAssetListItem(ctx, item)
	if err != nil {
		return nil, err
	}
	events, err := s.events.ListByAssetID(ctx, actor, item.ID)
	if err != nil {
		return nil, err
	}
	timeline := make([]AssetEventTimeline, 0, len(events))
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
	return &AssetDetail{Asset: listItem, Events: timeline}, nil
}

func (s *Service) buildAssetListItem(ctx context.Context, item *entities.Asset) (AssetListItem, error) {
	out := AssetListItem{Asset: *item}
	if s.categories != nil {
		category, err := s.categories.GetByID(ctx, item.CategoryID)
		if err != nil {
			return out, err
		}
		if category != nil {
			out.Category = AssetCategoryView{ID: category.ID, Path: category.Path, Name: category.Name}
		}
	}
	if item.HolderUserID != nil && s.users != nil {
		user, err := s.users.GetByID(ctx, strings.TrimSpace(*item.HolderUserID))
		if err != nil {
			return out, err
		}
		if user != nil {
			out.Holder = AssetHolderView{UserID: user.ID, Name: user.Nickname}
		}
	}
	if item.StoreID != nil && s.stores != nil {
		store, err := s.stores.GetByID(ctx, strings.TrimSpace(*item.StoreID))
		if err != nil {
			return out, err
		}
		if store != nil {
			out.Store = AssetStoreView{ID: store.ID, Name: firstNonEmpty(store.Contact, store.ID)}
		}
	}
	return out, nil
}

func (s *Service) resolveCategoryPlacement(ctx context.Context, parentID, code string) (*string, string, int, error) {
	code = normalizeAssetCode(code)
	if code == "" {
		return nil, "", 0, errors.New("INVALID_REQUEST")
	}
	if parentID = strings.TrimSpace(parentID); parentID == "" {
		return nil, "/" + code, 0, nil
	}
	parent, err := s.categories.GetByID(ctx, parentID)
	if err != nil {
		return nil, "", 0, err
	}
	if parent == nil {
		return nil, "", 0, errors.New("PARENT_CATEGORY_NOT_FOUND")
	}
	if parent.Depth >= 5 {
		return nil, "", 0, errors.New("ASSET_CATEGORY_DEPTH_EXCEEDED")
	}
	return &parent.ID, parent.Path + "/" + code, parent.Depth + 1, nil
}

func (s *Service) resolveAssetScope(ctx context.Context, actor *authdomain.ActorScope, storeID, orgNodeID string) (string, string, error) {
	storeID = strings.TrimSpace(storeID)
	orgNodeID = strings.TrimSpace(orgNodeID)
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
	if orgNodeID == "" {
		return "", "", errors.New("ORG_NODE_REQUIRED")
	}
	if s.orgs != nil {
		node, err := s.orgs.GetByID(ctx, orgNodeID)
		if err != nil {
			return "", "", err
		}
		if node == nil {
			return "", "", errors.New("ORG_NODE_NOT_FOUND")
		}
	}
	return "", orgNodeID, nil
}

func (s *Service) ensureAssetWriteRole(actor *authdomain.ActorScope, allowed ...string) error {
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	role := strings.TrimSpace(actor.BaseRole)
	if role == "" {
		return errors.New("ROLE_REQUIRED")
	}
	for _, item := range allowed {
		if role == item {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}

func (s *Service) startWorkflow(ctx context.Context, code, bizType, bizID, orgNodeID string, vars map[string]any, actorID string) error {
	if s.workflow == nil {
		return errors.New("service unavailable")
	}
	_, err := s.workflow.Start(ctx, code, workflowdomain.BizRef{
		Type:      bizType,
		ID:        bizID,
		OrgNodeID: orgNodeID,
	}, vars, strings.TrimSpace(actorID))
	return err
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.q == nil {
		return
	}
	_ = shared.WriteAuditLog(ctx, s.q, action, assetDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func normalizeAssetCode(code string) string {
	code = strings.TrimSpace(strings.ToUpper(code))
	if code == "" {
		return ""
	}
	var b strings.Builder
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
	return strings.Trim(b.String(), "-_")
}

func normalizeDatePtr(v *time.Time) *time.Time {
	if v == nil || v.IsZero() {
		return nil
	}
	ts := v.UTC().Truncate(24 * time.Hour)
	return &ts
}

func fallbackRequester(requesterID string, actor *authdomain.ActorScope) string {
	requesterID = strings.TrimSpace(requesterID)
	if requesterID != "" {
		return requesterID
	}
	if actor == nil {
		return ""
	}
	return strings.TrimSpace(actor.UserID)
}

func stringPtr(v string) *string {
	value := strings.TrimSpace(v)
	if value == "" {
		return nil
	}
	return &value
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func (s *Service) rewriteCategorySubtree(ctx context.Context, item *entities.AssetCategory, oldPath string, oldDepth int, now time.Time) (*entities.AssetCategory, error) {
	if s.txManager == nil {
		return nil, errors.New("tx manager unavailable")
	}
	subtree, err := s.categories.ListSubtree(ctx, oldPath)
	if err != nil {
		return nil, err
	}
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
	return item, nil
}

var _ Contract = (*Service)(nil)

package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/support/scopes"
	"gorm.io/gorm"
)

type AssetCategory struct {
	db *gorm.DB
}

func NewAssetCategoryRepository(db *gorm.DB) repositories.AssetCategory {
	return &AssetCategory{db: db}
}

func (r *AssetCategory) List(ctx context.Context) ([]entities.AssetCategory, error) {
	var items []entities.AssetCategory
	if err := r.db.WithContext(ctx).Order("depth asc, path asc, name asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AssetCategory) GetByID(ctx context.Context, id string) (*entities.AssetCategory, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.AssetCategory
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetCategory) GetByParentAndCode(ctx context.Context, parentID *string, code string) (*entities.AssetCategory, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var item entities.AssetCategory
	q := r.db.WithContext(ctx)
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", strings.TrimSpace(*parentID))
	}
	if err := q.First(&item, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetCategory) ListChildren(ctx context.Context, parentID *string) ([]entities.AssetCategory, error) {
	var items []entities.AssetCategory
	q := r.db.WithContext(ctx).Order("name asc")
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", strings.TrimSpace(*parentID))
	}
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AssetCategory) ListSubtree(ctx context.Context, path string) ([]entities.AssetCategory, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("missing path")
	}
	pattern := path
	if !strings.HasSuffix(pattern, "/") {
		pattern += "/"
	}
	pattern += "%"
	var items []entities.AssetCategory
	if err := r.db.WithContext(ctx).
		Where("path = ? OR path LIKE ?", path, pattern).
		Order("depth asc, path asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AssetCategory) CountActiveAssetRefs(ctx context.Context, categoryID string) (int64, error) {
	if strings.TrimSpace(categoryID) == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.Asset{}).
		Where("category_id = ? AND status <> ?", strings.TrimSpace(categoryID), "retired").
		Count(&count).Error
	return count, err
}

func (r *AssetCategory) Create(ctx context.Context, category *entities.AssetCategory) error {
	if category == nil {
		return errors.New("nil asset category")
	}
	return r.db.WithContext(ctx).Create(category).Error
}

func (r *AssetCategory) Update(ctx context.Context, category *entities.AssetCategory) error {
	if category == nil {
		return errors.New("nil asset category")
	}
	return r.db.WithContext(ctx).Save(category).Error
}

type Asset struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) repositories.Asset {
	return &Asset{db: db}
}

func (r *Asset) Create(ctx context.Context, asset *entities.Asset) error {
	if asset == nil {
		return errors.New("nil asset")
	}
	return r.db.WithContext(ctx).Create(asset).Error
}

func (r *Asset) Update(ctx context.Context, asset *entities.Asset) error {
	if asset == nil {
		return errors.New("nil asset")
	}
	return r.db.WithContext(ctx).Save(asset).Error
}

func (r *Asset) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Asset, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.Asset
	if err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyAssetScope(actor, "store_id", "org_node_id")).
		First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Asset) GetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*entities.Asset, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var item entities.Asset
	if err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyAssetScope(actor, "store_id", "org_node_id")).
		First(&item, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Asset) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Asset, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyAssetScope(actor, "store_id", "org_node_id")).
		Order("updated_at desc, created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.Asset
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type AssetEvent struct {
	db *gorm.DB
}

func NewAssetEventRepository(db *gorm.DB) repositories.AssetEvent {
	return &AssetEvent{db: db}
}

func (r *AssetEvent) Create(ctx context.Context, event *entities.AssetEvent) error {
	if event == nil {
		return errors.New("nil asset event")
	}
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *AssetEvent) ListByAssetID(ctx context.Context, actor *authdomain.ActorScope, assetID string) ([]entities.AssetEvent, error) {
	if strings.TrimSpace(assetID) == "" {
		return []entities.AssetEvent{}, nil
	}
	var items []entities.AssetEvent
	q := r.db.WithContext(ctx).
		Model(&entities.AssetEvent{}).
		Joins("JOIN assets ON assets.id = asset_events.asset_id").
		Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id")).
		Where("asset_events.asset_id = ?", assetID).
		Order("asset_events.occurred_at asc")
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type AssetClaim struct {
	db *gorm.DB
}

func NewAssetClaimRepository(db *gorm.DB) repositories.AssetClaim {
	return &AssetClaim{db: db}
}

func (r *AssetClaim) Create(ctx context.Context, claim *entities.AssetClaim) error {
	if claim == nil {
		return errors.New("nil asset claim")
	}
	return r.db.WithContext(ctx).Create(claim).Error
}

func (r *AssetClaim) Update(ctx context.Context, claim *entities.AssetClaim) error {
	if claim == nil {
		return errors.New("nil asset claim")
	}
	return r.db.WithContext(ctx).Save(claim).Error
}

func (r *AssetClaim) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.AssetClaim
	q := r.db.WithContext(ctx).Model(&entities.AssetClaim{}).Joins("JOIN assets ON assets.id = asset_claims.asset_id")
	q = q.Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id"))
	if err := q.First(&item, "asset_claims.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetClaim) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Model(&entities.AssetClaim{}).
		Joins("JOIN assets ON assets.id = asset_claims.asset_id").
		Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id")).
		Order("asset_claims.created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("asset_claims.status = ?", status)
	}
	var items []entities.AssetClaim
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type AssetRepair struct {
	db *gorm.DB
}

func NewAssetRepairRepository(db *gorm.DB) repositories.AssetRepair {
	return &AssetRepair{db: db}
}

func (r *AssetRepair) Create(ctx context.Context, repair *entities.AssetRepair) error {
	if repair == nil {
		return errors.New("nil asset repair")
	}
	return r.db.WithContext(ctx).Create(repair).Error
}

func (r *AssetRepair) Update(ctx context.Context, repair *entities.AssetRepair) error {
	if repair == nil {
		return errors.New("nil asset repair")
	}
	return r.db.WithContext(ctx).Save(repair).Error
}

func (r *AssetRepair) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.AssetRepair
	q := r.db.WithContext(ctx).Model(&entities.AssetRepair{}).Joins("JOIN assets ON assets.id = asset_repairs.asset_id")
	q = q.Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id"))
	if err := q.First(&item, "asset_repairs.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetRepair) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Model(&entities.AssetRepair{}).
		Joins("JOIN assets ON assets.id = asset_repairs.asset_id").
		Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id")).
		Order("asset_repairs.created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("asset_repairs.status = ?", status)
	}
	var items []entities.AssetRepair
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type AssetScrap struct {
	db *gorm.DB
}

func NewAssetScrapRepository(db *gorm.DB) repositories.AssetScrap {
	return &AssetScrap{db: db}
}

func (r *AssetScrap) Create(ctx context.Context, scrap *entities.AssetScrap) error {
	if scrap == nil {
		return errors.New("nil asset scrap")
	}
	return r.db.WithContext(ctx).Create(scrap).Error
}

func (r *AssetScrap) Update(ctx context.Context, scrap *entities.AssetScrap) error {
	if scrap == nil {
		return errors.New("nil asset scrap")
	}
	return r.db.WithContext(ctx).Save(scrap).Error
}

func (r *AssetScrap) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.AssetScrap
	q := r.db.WithContext(ctx).Model(&entities.AssetScrap{}).Joins("JOIN assets ON assets.id = asset_scraps.asset_id")
	q = q.Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id"))
	if err := q.First(&item, "asset_scraps.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetScrap) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Model(&entities.AssetScrap{}).
		Joins("JOIN assets ON assets.id = asset_scraps.asset_id").
		Scopes(scopes.ApplyAssetScope(actor, "assets.store_id", "assets.org_node_id")).
		Order("asset_scraps.created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("asset_scraps.status = ?", status)
	}
	var items []entities.AssetScrap
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

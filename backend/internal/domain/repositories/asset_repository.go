package repositories

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type AssetCategoryRepository interface {
	List(ctx context.Context) ([]entities.AssetCategory, error)
	GetByID(ctx context.Context, id string) (*entities.AssetCategory, error)
	GetByParentAndCode(ctx context.Context, parentID *string, code string) (*entities.AssetCategory, error)
	ListChildren(ctx context.Context, parentID *string) ([]entities.AssetCategory, error)
	ListSubtree(ctx context.Context, path string) ([]entities.AssetCategory, error)
	CountActiveAssetRefs(ctx context.Context, categoryID string) (int64, error)
	Create(ctx context.Context, category *entities.AssetCategory) error
	Update(ctx context.Context, category *entities.AssetCategory) error
}

type AssetRepository interface {
	Create(ctx context.Context, asset *entities.Asset) error
	Update(ctx context.Context, asset *entities.Asset) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Asset, error)
	GetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*entities.Asset, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Asset, error)
}

type AssetEventRepository interface {
	Create(ctx context.Context, event *entities.AssetEvent) error
	ListByAssetID(ctx context.Context, actor *authdomain.ActorScope, assetID string) ([]entities.AssetEvent, error)
}

type AssetClaimRepository interface {
	Create(ctx context.Context, claim *entities.AssetClaim) error
	Update(ctx context.Context, claim *entities.AssetClaim) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error)
}

type AssetRepairRepository interface {
	Create(ctx context.Context, repair *entities.AssetRepair) error
	Update(ctx context.Context, repair *entities.AssetRepair) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error)
}

type AssetScrapRepository interface {
	Create(ctx context.Context, scrap *entities.AssetScrap) error
	Update(ctx context.Context, scrap *entities.AssetScrap) error
	GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error)
	List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error)
}

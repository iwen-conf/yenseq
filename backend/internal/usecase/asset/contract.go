package asset

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListCategories(ctx context.Context) ([]entities.AssetCategory, error)
	CreateCategory(ctx context.Context, actor *authdomain.ActorScope, p CategoryParams) (*entities.AssetCategory, error)
	UpdateCategory(ctx context.Context, actor *authdomain.ActorScope, id string, p CategoryParams) (*entities.AssetCategory, error)
	ReparentCategory(ctx context.Context, actor *authdomain.ActorScope, id, parentID string) (*entities.AssetCategory, error)
	InactivateCategory(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetCategory, error)

	CreateAsset(ctx context.Context, actor *authdomain.ActorScope, p AssetParams) (*entities.Asset, error)
	UpdateAsset(ctx context.Context, actor *authdomain.ActorScope, id string, p AssetUpdateParams) (*entities.Asset, error)
	GetAsset(ctx context.Context, actor *authdomain.ActorScope, id string) (*AssetDetail, error)
	GetAssetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*AssetDetail, error)
	ListAssets(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]AssetListItem, error)

	CreateClaim(ctx context.Context, actor *authdomain.ActorScope, p ClaimParams) (*entities.AssetClaim, error)
	GetClaim(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error)
	ListClaims(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error)
	ResubmitClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error)
	ReturnClaim(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetClaim, error)

	CreateRepair(ctx context.Context, actor *authdomain.ActorScope, p RepairParams) (*entities.AssetRepair, error)
	GetRepair(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error)
	ListRepairs(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error)
	ResubmitRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetRepair, error)
	CompleteRepair(ctx context.Context, actor *authdomain.ActorScope, id, actorID string, actualCostCents int64) (*entities.AssetRepair, error)

	CreateScrap(ctx context.Context, actor *authdomain.ActorScope, p ScrapParams) (*entities.AssetScrap, error)
	GetScrap(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error)
	ListScraps(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error)
	ResubmitScrap(ctx context.Context, actor *authdomain.ActorScope, id, actorID string) (*entities.AssetScrap, error)

	HandleWorkflowApproved(ctx context.Context, bizType, documentID, actorID string) error
	HandleWorkflowRejected(ctx context.Context, bizType, documentID, actorID string) error
}

type CategoryParams struct {
	ParentID string
	Code     string
	Name     string
}

type AssetParams struct {
	Code              string
	Name              string
	CategoryID        string
	StoreID           string
	OrgNodeID         string
	PurchaseDate      *time.Time
	PurchaseCostCents int64
	SupplierID        string
	WarrantyUntil     *time.Time
	SpecJSON          map[string]any
	Remark            string
}

type AssetUpdateParams struct {
	Name              string
	CategoryID        string
	StoreID           string
	PurchaseDate      *time.Time
	PurchaseCostCents int64
	SupplierID        string
	WarrantyUntil     *time.Time
	SpecJSON          map[string]any
	Remark            string
}

type ClaimParams struct {
	AssetID             string
	RequesterID         string
	ExpectedReturnDate  *time.Time
	Purpose             string
}

type RepairParams struct {
	AssetID            string
	RequesterID        string
	Problem            string
	Vendor             string
	EstimatedCostCents int64
}

type ScrapParams struct {
	AssetID            string
	RequesterID        string
	Reason             string
	ResidualValueCents int64
}

type AssetListItem struct {
	Asset    entities.Asset      `json:"asset"`
	Category AssetCategoryView   `json:"category"`
	Holder   AssetHolderView     `json:"holder"`
	Store    AssetStoreView      `json:"store"`
}

type AssetDetail struct {
	Asset  AssetListItem          `json:"asset"`
	Events []AssetEventTimeline   `json:"events"`
}

type AssetCategoryView struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Name string `json:"name"`
}

type AssetHolderView struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type AssetStoreView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AssetEventTimeline struct {
	ID         string          `json:"id"`
	EventType  string          `json:"event_type"`
	FromStatus string          `json:"from_status,omitempty"`
	ToStatus   string          `json:"to_status"`
	Actor      AssetHolderView `json:"actor"`
	BizRefType string          `json:"biz_ref_type"`
	BizRefID   string          `json:"biz_ref_id"`
	OccurredAt time.Time       `json:"occurred_at"`
}

package orgmanagement

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

type Contract interface {
	ListStores(ctx context.Context, actor *authdomain.ActorScope, limit int, keyword string) ([]StoreView, error)
	GetStore(ctx context.Context, actor *authdomain.ActorScope, id string) (*StoreView, error)
	CreateStore(ctx context.Context, actor *authdomain.ActorScope, p StoreParams) (*StoreView, error)
	UpdateStore(ctx context.Context, actor *authdomain.ActorScope, id string, p StoreParams) (*StoreView, error)
	DeleteStore(ctx context.Context, actor *authdomain.ActorScope, id string) (bool, error)
}

type StoreView struct {
	ID              string    `json:"id"`
	OrgNodeID       string    `json:"org_node_id"`
	ParentOrgNodeID string    `json:"parent_org_node_id,omitempty"`
	WarehouseID     string    `json:"warehouse_id"`
	WarehouseName   string    `json:"warehouse_name"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Contact         string    `json:"contact"`
	Address         string    `json:"address"`
	Timezone        string    `json:"timezone"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type StoreParams struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	ParentOrgNodeID string `json:"parent_org_node_id"`
	WarehouseID     string `json:"warehouse_id"`
	Contact         string `json:"contact"`
	Address         string `json:"address"`
	Timezone        string `json:"timezone"`
	Status          string `json:"status"`
}

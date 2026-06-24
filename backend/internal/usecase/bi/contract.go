package bi

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

const (
	GroupByStore    = "store"
	GroupByRegion   = "region"
	GroupByTime     = "time"
	GroupByProduct  = "product"
	GroupByCategory = "category"
	GroupBySupplier = "supplier"
	GroupByCustomer = "customer"

	BucketDay   = "day"
	BucketWeek  = "week"
	BucketMonth = "month"
)

type Contract interface {
	Sales(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error)
	Purchase(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error)
	Inventory(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error)
}

type QueryParams struct {
	GroupBy string
	Bucket  string
	From    time.Time
	To      time.Time
}

type SeriesPoint struct {
	Key        string     `json:"key"`
	Label      string     `json:"label"`
	Bucket     *time.Time `json:"bucket,omitempty"`
	ValueCents int64      `json:"value_cents,omitempty"`
	Qty        int64      `json:"qty,omitempty"`
	Count      int64      `json:"count,omitempty"`
}

type SeriesResponse struct {
	GroupBy      string        `json:"group_by"`
	Bucket       string        `json:"bucket,omitempty"`
	From         time.Time     `json:"from"`
	To           time.Time     `json:"to"`
	Series       []SeriesPoint `json:"series"`
	ScopeMode    string        `json:"scope_mode"`
	StoreIDs     []string      `json:"store_ids,omitempty"`
	WarehouseIDs []string      `json:"warehouse_ids,omitempty"`
	OrgNodeIDs   []string      `json:"org_node_ids,omitempty"`
}

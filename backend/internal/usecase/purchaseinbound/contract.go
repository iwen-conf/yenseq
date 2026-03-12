package purchaseinbound

import (
	"context"
	"time"
)

type Contract interface {
	CreateCompleted(ctx context.Context, p CreateCompletedParams) (*Result, error)
}

type CreateCompletedParams struct {
	CreatedBy    string
	SupplierName string
	Remark       string
	OccurredAt   *time.Time
	Lines        []LineParam
}

type LineParam struct {
	ProductName    string
	Qty            int64
	UnitPriceCents int64
}

type Result struct {
	PurchaseInboundID string       `json:"purchase_inbound_id"`
	No                string       `json:"no"`
	Status            string       `json:"status"`
	WarehouseID       string       `json:"warehouse_id"`
	SupplierID        string       `json:"supplier_id"`
	OccurredAt        time.Time    `json:"occurred_at"`
	Lines             []ResultLine `json:"lines"`
}

type ResultLine struct {
	ProductID      string `json:"product_id"`
	ProductName    string `json:"product_name"`
	Qty            int64  `json:"qty"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}

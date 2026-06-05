package dashboard

import (
	"context"
	"time"
)

type Contract interface {
	Overview(ctx context.Context) (*Overview, error)
	Metrics(ctx context.Context) (*Metrics, error)
	Trends(ctx context.Context, days int) ([]TrendPoint, error)
	HotProducts(ctx context.Context) ([]HotProduct, error)
	RecentDocuments(ctx context.Context) ([]RecentDocument, error)
	Alerts(ctx context.Context, limit int) ([]Alert, error)
}

type Overview struct {
	Metrics         *Metrics         `json:"metrics"`
	HotProducts     []HotProduct     `json:"hot_products"`
	RecentDocuments []RecentDocument `json:"recent_documents"`
}

type Metrics struct {
	PendingReviewCount         int64 `json:"pending_review_count" gorm:"column:pending_review_count"`
	CompletedDocumentCount     int64 `json:"completed_document_count" gorm:"column:completed_document_count"`
	InventorySKUCount          int64 `json:"inventory_sku_count" gorm:"column:inventory_sku_count"`
	InventoryQtyTotal          int64 `json:"inventory_qty_total" gorm:"column:inventory_qty_total"`
	PurchaseAmount30dCents     int64 `json:"purchase_amount_30d_cents" gorm:"column:purchase_amount_30d_cents"`
	SalesAmount30dCents        int64 `json:"sales_amount_30d_cents" gorm:"column:sales_amount_30d_cents"`
	GrossProfit30dCents        int64 `json:"gross_profit_30d_cents" gorm:"column:gross_profit_30d_cents"`
	ReceivableOutstandingCents int64 `json:"receivable_outstanding_cents" gorm:"column:receivable_outstanding_cents"`
	PayableOutstandingCents    int64 `json:"payable_outstanding_cents" gorm:"column:payable_outstanding_cents"`
	LowStockCount              int64 `json:"low_stock_count" gorm:"column:low_stock_count"`
}

type HotProduct struct {
	ProductID        string `json:"product_id"`
	ProductName      string `json:"product_name"`
	SoldQty          int64  `json:"sold_qty"`
	SalesAmountCents int64  `json:"sales_amount_cents"`
	GrossProfitCents int64  `json:"gross_profit_cents"`
}

type RecentDocument struct {
	DocType          string    `json:"doc_type"`
	DocID            string    `json:"doc_id"`
	DocNo            string    `json:"doc_no"`
	Status           string    `json:"status"`
	CounterpartyName string    `json:"counterparty_name"`
	OccurredAt       time.Time `json:"occurred_at"`
}

type TrendPoint struct {
	Date                string `json:"date"`
	PurchaseAmountCents int64  `json:"purchase_amount_cents"`
	SalesAmountCents    int64  `json:"sales_amount_cents"`
	GrossProfitCents    int64  `json:"gross_profit_cents"`
	PurchaseDocCount    int64  `json:"purchase_doc_count"`
	SalesDocCount       int64  `json:"sales_doc_count"`
}

type Alert struct {
	Type       string    `json:"type"`
	Severity   string    `json:"severity"`
	Title      string    `json:"title"`
	Message    string    `json:"message"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

package inventory

import (
	"context"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

const DefaultWarehouseName = "默认仓库"

type Contract interface {
	Summary(ctx context.Context, actor *authdomain.ActorScope, keyword string) (*Summary, error)
	ListMovements(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]entities.StockMovement, error)
	MovementExportRows(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]MovementRow, error)
	ListWarehouses(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error)
	ResolveWarehouse(ctx context.Context, actor *authdomain.ActorScope) (*entities.Warehouse, error)
	EnsureDefaultWarehouse(ctx context.Context) (*entities.Warehouse, error)
}

type Summary struct {
	WarehouseID   string                       `json:"warehouse_id"`
	WarehouseName string                       `json:"warehouse_name"`
	Items         []repositories.InventoryItem `json:"items"`
}

type MovementRow struct {
	MovementType string
	WarehouseID  string
	ProductID    string
	ProductName  string
	QtyDelta     int64
	DocType      string
	DocNo        string
	OccurredAt   time.Time
	CreatedBy    string
}

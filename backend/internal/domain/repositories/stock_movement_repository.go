package repositories

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type StockMovement interface {
	CreateMany(ctx context.Context, items []entities.StockMovement) error
	CreateManyWithQuerier(ctx context.Context, q Querier, items []entities.StockMovement) error
	ListRecent(ctx context.Context, limit int, productID string) ([]entities.StockMovement, error)
	ListRecentByWarehouses(ctx context.Context, limit int, productID string, warehouseIDs []string) ([]entities.StockMovement, error)
	GetInventory(ctx context.Context, warehouseID string, keyword string) ([]InventoryItem, error)
}

type InventoryItem struct {
	WarehouseID string `json:"warehouse_id"`
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	OnHandQty   int64  `json:"on_hand_qty"`
}

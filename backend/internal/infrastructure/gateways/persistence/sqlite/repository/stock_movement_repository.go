package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type StockMovement struct {
	db *gorm.DB
}

func NewStockMovementRepository(db *gorm.DB) repositories.StockMovement {
	return &StockMovement{db: db}
}

func (r *StockMovement) CreateMany(ctx context.Context, items []entities.StockMovement) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *StockMovement) ListRecent(ctx context.Context, limit int, productID string) ([]entities.StockMovement, error) {
	return r.listRecent(ctx, limit, productID, nil, false)
}

func (r *StockMovement) ListRecentByWarehouses(ctx context.Context, limit int, productID string, warehouseIDs []string) ([]entities.StockMovement, error) {
	return r.listRecent(ctx, limit, productID, warehouseIDs, true)
}

func (r *StockMovement) listRecent(ctx context.Context, limit int, productID string, warehouseIDs []string, scoped bool) ([]entities.StockMovement, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Order("occurred_at desc").Limit(limit)
	if productID = strings.TrimSpace(productID); productID != "" {
		q = q.Where("product_id = ?", productID)
	}
	if scoped {
		ids := make([]string, 0, len(warehouseIDs))
		for _, id := range warehouseIDs {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return []entities.StockMovement{}, nil
		}
		q = q.Where("warehouse_id IN ?", ids)
	}
	var items []entities.StockMovement
	err := q.Find(&items).Error
	return items, err
}

func (r *StockMovement) GetInventory(ctx context.Context, warehouseID string, keyword string) ([]repositories.InventoryItem, error) {
	if warehouseID == "" {
		return nil, errors.New("missing warehouse_id")
	}

	type row struct {
		WarehouseID string
		ProductID   string
		ProductName string
		OnHandQty   int64
	}
	q := r.db.WithContext(ctx).
		Table("stock_movements as sm").
		Select("sm.warehouse_id as warehouse_id, sm.product_id as product_id, p.name as product_name, sum(sm.qty_delta) as on_hand_qty").
		Joins("left join products p on p.id = sm.product_id").
		Where("sm.warehouse_id = ?", warehouseID).
		Group("sm.warehouse_id, sm.product_id, p.name").
		Order("on_hand_qty desc")
	if keyword != "" {
		q = q.Where("p.name like ?", "%"+keyword+"%")
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]repositories.InventoryItem, 0, len(rows))
	for _, r0 := range rows {
		items = append(items, repositories.InventoryItem{
			WarehouseID: r0.WarehouseID,
			ProductID:   r0.ProductID,
			ProductName: r0.ProductName,
			OnHandQty:   r0.OnHandQty,
		})
	}
	return items, nil
}

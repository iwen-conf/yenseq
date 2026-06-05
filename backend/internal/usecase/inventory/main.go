package inventory

import (
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type Service struct {
	db             *gorm.DB
	warehouses     repositories.Warehouse
	stockMovements repositories.StockMovement
}

func NewService(db *gorm.DB, warehouses repositories.Warehouse, stockMovements repositories.StockMovement) Contract {
	return &Service{db: db, warehouses: warehouses, stockMovements: stockMovements}
}

func (s *Service) Summary(ctx context.Context, actor *authdomain.ActorScope, keyword string) (*Summary, error) {
	wh, err := s.ResolveWarehouse(ctx, actor)
	if err != nil {
		return nil, err
	}
	if wh == nil {
		return &Summary{
			WarehouseID:   "",
			WarehouseName: "无可用仓库",
			Items:         []repositories.InventoryItem{},
		}, nil
	}
	items, err := s.stockMovements.GetInventory(ctx, wh.ID, strings.TrimSpace(keyword))
	if err != nil {
		return nil, err
	}
	return &Summary{
		WarehouseID:   wh.ID,
		WarehouseName: wh.Name,
		Items:         items,
	}, nil
}

func (s *Service) ListMovements(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]entities.StockMovement, error) {
	if s == nil || s.stockMovements == nil {
		return nil, errors.New("missing stock movement repository")
	}
	if limit <= 0 {
		limit = 100
	}
	productID = strings.TrimSpace(productID)
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		return s.stockMovements.ListRecentByWarehouses(ctx, limit, productID, actor.WarehouseIDs)
	}
	return s.stockMovements.ListRecent(ctx, limit, productID)
}

func (s *Service) MovementExportRows(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]MovementRow, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("missing inventory database")
	}
	if limit <= 0 {
		limit = 1000
	}
	productID = strings.TrimSpace(productID)

	type row struct {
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

	q := s.db.WithContext(ctx).
		Table("stock_movements as sm").
		Select("sm.movement_type as movement_type, sm.warehouse_id as warehouse_id, sm.product_id as product_id, p.name as product_name, sm.qty_delta as qty_delta, sm.doc_type as doc_type, sm.doc_no as doc_no, sm.occurred_at as occurred_at, sm.created_by as created_by").
		Joins("left join products p on p.id = sm.product_id").
		Order("sm.occurred_at desc").
		Limit(limit)
	if productID != "" {
		q = q.Where("sm.product_id = ?", productID)
	}
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		if len(actor.WarehouseIDs) == 0 {
			q = q.Where("1=0")
		} else {
			q = q.Where("sm.warehouse_id IN ?", actor.WarehouseIDs)
		}
	}

	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]MovementRow, 0, len(rows))
	for _, item := range rows {
		items = append(items, MovementRow{
			MovementType: item.MovementType,
			WarehouseID:  item.WarehouseID,
			ProductID:    item.ProductID,
			ProductName:  item.ProductName,
			QtyDelta:     item.QtyDelta,
			DocType:      item.DocType,
			DocNo:        item.DocNo,
			OccurredAt:   item.OccurredAt,
			CreatedBy:    item.CreatedBy,
		})
	}
	return items, nil
}

func (s *Service) ListWarehouses(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error) {
	if s == nil || s.warehouses == nil {
		return nil, errors.New("warehouses repo disabled")
	}
	items, err := s.warehouses.List(ctx, limit, strings.TrimSpace(keyword))
	if err != nil {
		return nil, err
	}
	if len(items) > 0 {
		return items, nil
	}
	wh, err := s.EnsureDefaultWarehouse(ctx)
	if err != nil {
		return nil, err
	}
	return []entities.Warehouse{*wh}, nil
}

func (s *Service) ResolveWarehouse(ctx context.Context, actor *authdomain.ActorScope) (*entities.Warehouse, error) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return s.EnsureDefaultWarehouse(ctx)
	}
	for _, id := range actor.WarehouseIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if s.warehouses != nil {
			wh, err := s.warehouses.GetByID(ctx, id)
			if err != nil {
				return nil, err
			}
			if wh != nil {
				return wh, nil
			}
		}
		return &entities.Warehouse{ID: id, Name: id}, nil
	}
	return nil, nil
}

func (s *Service) EnsureDefaultWarehouse(ctx context.Context) (*entities.Warehouse, error) {
	if s == nil || s.warehouses == nil {
		return nil, errors.New("warehouses repo disabled")
	}
	wh, err := s.warehouses.GetByName(ctx, DefaultWarehouseName)
	if err != nil {
		return nil, err
	}
	if wh != nil {
		return wh, nil
	}

	now := time.Now().UTC()
	wh = &entities.Warehouse{
		ID:        "wh_default",
		Status:    "active",
		Name:      DefaultWarehouseName,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.warehouses.Create(ctx, wh); err != nil {
		if wh2, err2 := s.warehouses.GetByName(ctx, DefaultWarehouseName); err2 == nil && wh2 != nil {
			return wh2, nil
		}
		return nil, err
	}
	return wh, nil
}

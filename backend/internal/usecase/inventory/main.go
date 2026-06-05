package inventory

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	q              repositories.Querier
	warehouses     repositories.Warehouse
	stockMovements repositories.StockMovement
}

func NewService(q repositories.Querier, warehouses repositories.Warehouse, stockMovements repositories.StockMovement) Contract {
	return &Service{q: q, warehouses: warehouses, stockMovements: stockMovements}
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
	if s == nil || s.q == nil {
		return nil, errors.New("missing inventory database")
	}
	if limit <= 0 {
		limit = 1000
	}
	productID = strings.TrimSpace(productID)
	query := strings.Builder{}
	query.WriteString(`
		SELECT sm.movement_type,
		       sm.warehouse_id,
		       sm.product_id,
		       COALESCE(p.name, '') AS product_name,
		       sm.qty_delta,
		       sm.doc_type,
		       sm.doc_no,
		       sm.occurred_at,
		       sm.created_by
		FROM stock_movements AS sm
		LEFT JOIN products p ON p.id = sm.product_id
		WHERE 1 = 1
	`)
	args := make([]any, 0, 4)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	if productID != "" {
		query.WriteString(" AND sm.product_id = ")
		query.WriteString(addArg(productID))
	}
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		if len(actor.WarehouseIDs) == 0 {
			return []MovementRow{}, nil
		} else {
			query.WriteString(" AND sm.warehouse_id IN (")
			written := 0
			for _, id := range actor.WarehouseIDs {
				id = strings.TrimSpace(id)
				if id == "" {
					continue
				}
				if written > 0 {
					query.WriteString(", ")
				}
				query.WriteString(addArg(id))
				written++
			}
			if written == 0 {
				return []MovementRow{}, nil
			}
			query.WriteString(")")
		}
	}
	query.WriteString(" ORDER BY sm.occurred_at DESC, sm.id DESC LIMIT ")
	query.WriteString(addArg(limit))

	rows, err := s.q.Query(ctx, query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]MovementRow, 0)
	for rows.Next() {
		var item MovementRow
		if err := rows.Scan(&item.MovementType, &item.WarehouseID, &item.ProductID, &item.ProductName, &item.QtyDelta, &item.DocType, &item.DocNo, &item.OccurredAt, &item.CreatedBy); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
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

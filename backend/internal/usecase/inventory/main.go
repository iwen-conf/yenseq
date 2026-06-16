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

func New(q repositories.Querier, warehouses repositories.Warehouse, stockMovements repositories.StockMovement) Contract {
	// 1. 返回“inventory.New”的业务处理结果
	return &Service{q: q, warehouses: warehouses, stockMovements: stockMovements}
}

func (s *Service) Summary(ctx context.Context, actor *authdomain.ActorScope, keyword string) (*Summary, error) {
	// 1. 调用“s.ResolveWarehouse”获取或更新“inventory.Summary”的业务数据
	wh, err := s.ResolveWarehouse(ctx, actor)
	// 2. 在“inventory.Summary”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“inventory.Summary”中校验业务分支条件
	if wh == nil {
		return &Summary{
			WarehouseID:   "",
			WarehouseName: "无可用仓库",
			Items:         []repositories.InventoryItem{},
		}, nil
	}
	// 4. 调用“s.stockMovements.GetInventory”获取或更新“inventory.Summary”的业务数据
	items, err := s.stockMovements.GetInventory(ctx, wh.ID, strings.TrimSpace(keyword))
	// 5. 在“inventory.Summary”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 返回“inventory.Summary”的业务处理结果
	return &Summary{
		WarehouseID:   wh.ID,
		WarehouseName: wh.Name,
		Items:         items,
	}, nil
}

func (s *Service) ListMovements(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]entities.StockMovement, error) {
	// 1. 调用“errors.New”校验“inventory.ListMovements”的业务前置条件或分支条件
	if s == nil || s.stockMovements == nil {
		return nil, errors.New("missing stock movement repository")
	}
	// 2. 在“inventory.ListMovements”中校验业务分支条件
	if limit <= 0 {
		limit = 100
	}
	// 3. 调用“strings.TrimSpace”获取或更新“inventory.ListMovements”的业务数据
	productID = strings.TrimSpace(productID)
	// 4. 调用“s.stockMovements.ListRecentByWarehouses”校验“inventory.ListMovements”的业务前置条件或分支条件
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		return s.stockMovements.ListRecentByWarehouses(ctx, limit, productID, actor.WarehouseIDs)
	}
	// 5. 调用“s.stockMovements.ListRecent”生成并返回“inventory.ListMovements”的业务处理结果
	return s.stockMovements.ListRecent(ctx, limit, productID)
}

func (s *Service) MovementExportRows(ctx context.Context, actor *authdomain.ActorScope, limit int, productID string) ([]MovementRow, error) {
	// 1. 调用“errors.New”校验“inventory.MovementExportRows”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("missing inventory database")
	}
	// 2. 在“inventory.MovementExportRows”中校验业务分支条件
	if limit <= 0 {
		limit = 1000
	}
	// 3. 调用“strings.TrimSpace”获取或更新“inventory.MovementExportRows”的业务数据
	productID = strings.TrimSpace(productID)
	// 4. 在“inventory.MovementExportRows”中计算并保存业务中间结果
	query := strings.Builder{}
	// 5. 调用“query.WriteString”获取或更新“inventory.MovementExportRows”的业务数据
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
	// 6. 调用“make”获取或更新“inventory.MovementExportRows”的业务数据
	args := make([]any, 0, 4)
	// 7. 调用“append”获取或更新“inventory.MovementExportRows”的业务数据
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}
	// 8. 调用“query.WriteString”校验“inventory.MovementExportRows”的业务前置条件或分支条件
	if productID != "" {
		query.WriteString(" AND sm.product_id = ")
		query.WriteString(addArg(productID))
	}
	// 9. 调用“len”校验“inventory.MovementExportRows”的业务前置条件或分支条件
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
	// 10. 调用“query.WriteString”获取或更新“inventory.MovementExportRows”的业务数据
	query.WriteString(" ORDER BY sm.occurred_at DESC, sm.id DESC LIMIT ")
	// 11. 调用“query.WriteString”获取或更新“inventory.MovementExportRows”的业务数据
	query.WriteString(addArg(limit))

	// 12. 调用“s.q.Query”获取或更新“inventory.MovementExportRows”的业务数据
	rows, err := s.q.Query(ctx, query.String(), args...)
	// 13. 在“inventory.MovementExportRows”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 14. 调用“rows.Close”获取或更新“inventory.MovementExportRows”的业务数据
	defer rows.Close()

	// 15. 调用“make”获取或更新“inventory.MovementExportRows”的业务数据
	items := make([]MovementRow, 0)
	// 16. 调用“rows.Next”遍历并处理“inventory.MovementExportRows”的业务数据
	for rows.Next() {
		var item MovementRow
		if err := rows.Scan(&item.MovementType, &item.WarehouseID, &item.ProductID, &item.ProductName, &item.QtyDelta, &item.DocType, &item.DocNo, &item.OccurredAt, &item.CreatedBy); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 17. 调用“rows.Err”校验“inventory.MovementExportRows”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 18. 返回“inventory.MovementExportRows”的业务处理结果
	return items, nil
}

func (s *Service) ListWarehouses(ctx context.Context, limit int, keyword string) ([]entities.Warehouse, error) {
	// 1. 调用“errors.New”校验“inventory.ListWarehouses”的业务前置条件或分支条件
	if s == nil || s.warehouses == nil {
		return nil, errors.New("warehouses repo disabled")
	}
	// 2. 调用“s.warehouses.List”获取或更新“inventory.ListWarehouses”的业务数据
	items, err := s.warehouses.List(ctx, limit, strings.TrimSpace(keyword))
	// 3. 在“inventory.ListWarehouses”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“len”校验“inventory.ListWarehouses”的业务前置条件或分支条件
	if len(items) > 0 {
		return items, nil
	}
	// 5. 调用“s.EnsureDefaultWarehouse”获取或更新“inventory.ListWarehouses”的业务数据
	wh, err := s.EnsureDefaultWarehouse(ctx)
	// 6. 在“inventory.ListWarehouses”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 返回“inventory.ListWarehouses”的业务处理结果
	return []entities.Warehouse{*wh}, nil
}

func (s *Service) ResolveWarehouse(ctx context.Context, actor *authdomain.ActorScope) (*entities.Warehouse, error) {
	// 1. 调用“s.EnsureDefaultWarehouse”校验“inventory.ResolveWarehouse”的业务前置条件或分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return s.EnsureDefaultWarehouse(ctx)
	}
	// 2. 调用“strings.TrimSpace”遍历并处理“inventory.ResolveWarehouse”的业务数据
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
	// 3. 返回“inventory.ResolveWarehouse”的业务处理结果
	return nil, nil
}

func (s *Service) EnsureDefaultWarehouse(ctx context.Context) (*entities.Warehouse, error) {
	// 1. 调用“errors.New”校验“inventory.EnsureDefaultWarehouse”的业务前置条件或分支条件
	if s == nil || s.warehouses == nil {
		return nil, errors.New("warehouses repo disabled")
	}
	// 2. 调用“s.warehouses.GetByName”获取或更新“inventory.EnsureDefaultWarehouse”的业务数据
	wh, err := s.warehouses.GetByName(ctx, DefaultWarehouseName)
	// 3. 在“inventory.EnsureDefaultWarehouse”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“inventory.EnsureDefaultWarehouse”中校验业务分支条件
	if wh != nil {
		return wh, nil
	}

	// 5. 调用“UTC”获取或更新“inventory.EnsureDefaultWarehouse”的业务数据
	now := time.Now().UTC()
	// 6. 在“inventory.EnsureDefaultWarehouse”中计算并保存业务中间结果
	wh = &entities.Warehouse{
		ID:        "wh_default",
		Status:    "active",
		Name:      DefaultWarehouseName,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 7. 调用“s.warehouses.Create”校验“inventory.EnsureDefaultWarehouse”的业务前置条件或分支条件
	if err := s.warehouses.Create(ctx, wh); err != nil {
		if wh2, err2 := s.warehouses.GetByName(ctx, DefaultWarehouseName); err2 == nil && wh2 != nil {
			return wh2, nil
		}
		return nil, err
	}
	// 8. 返回“inventory.EnsureDefaultWarehouse”的业务处理结果
	return wh, nil
}

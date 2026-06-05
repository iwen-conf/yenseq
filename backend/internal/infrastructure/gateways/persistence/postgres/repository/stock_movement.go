package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StockMovementRepository struct {
	pool *pgxpool.Pool
}

func NewStockMovementRepository(pool *pgxpool.Pool) repositories.StockMovement {
	return &StockMovementRepository{pool: pool}
}

func (r *StockMovementRepository) CreateMany(ctx context.Context, items []entities.StockMovement) error {
	return r.CreateManyWithQuerier(ctx, NewPoolQuerier(r.pool), items)
}

func (r *StockMovementRepository) CreateManyWithQuerier(ctx context.Context, q repositories.Querier, items []entities.StockMovement) error {
	if len(items) == 0 {
		return nil
	}
	if q == nil {
		return errors.New("nil querier")
	}
	for i := range items {
		item := &items[i]
		if err := q.Exec(ctx, `
			INSERT INTO stock_movements (
				id, movement_type, store_id, org_node_id, warehouse_id, product_id,
				qty_delta, unit_cost_cents, doc_type, doc_id, doc_no, occurred_at,
				created_by, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		`, item.ID, item.MovementType, item.StoreID, item.OrgNodeID, item.WarehouseID, item.ProductID, item.QtyDelta, item.UnitCostCents, item.DocType, item.DocID, item.DocNo, item.OccurredAt, item.CreatedBy, item.CreatedAt); err != nil {
			return err
		}
	}
	return nil
}

func (r *StockMovementRepository) ListRecent(ctx context.Context, limit int, productID string) ([]entities.StockMovement, error) {
	return r.listRecent(ctx, limit, productID, nil, false)
}

func (r *StockMovementRepository) ListRecentByWarehouses(ctx context.Context, limit int, productID string, warehouseIDs []string) ([]entities.StockMovement, error) {
	return r.listRecent(ctx, limit, productID, warehouseIDs, true)
}

func (r *StockMovementRepository) listRecent(ctx context.Context, limit int, productID string, warehouseIDs []string, scoped bool) ([]entities.StockMovement, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `
		SELECT id, movement_type, store_id, org_node_id, warehouse_id, product_id,
		       qty_delta, unit_cost_cents, doc_type, doc_id, doc_no, occurred_at,
		       created_by, created_at
		FROM stock_movements
	`
	args := make([]any, 0, 3)
	where := make([]string, 0, 2)
	if productID = strings.TrimSpace(productID); productID != "" {
		args = append(args, productID)
		where = append(where, "product_id = $"+itoa(len(args)))
	}
	if scoped {
		ids := trimmedStrings(warehouseIDs)
		if len(ids) == 0 {
			return []entities.StockMovement{}, nil
		}
		args = append(args, ids)
		where = append(where, "warehouse_id = ANY($"+itoa(len(args))+"::text[])")
	}
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, limit)
	query += " ORDER BY occurred_at DESC LIMIT $" + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.StockMovement, 0)
	for rows.Next() {
		var item entities.StockMovement
		if err := rows.Scan(
			&item.ID,
			&item.MovementType,
			&item.StoreID,
			&item.OrgNodeID,
			&item.WarehouseID,
			&item.ProductID,
			&item.QtyDelta,
			&item.UnitCostCents,
			&item.DocType,
			&item.DocID,
			&item.DocNo,
			&item.OccurredAt,
			&item.CreatedBy,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *StockMovementRepository) GetInventory(ctx context.Context, warehouseID string, keyword string) ([]repositories.InventoryItem, error) {
	warehouseID = strings.TrimSpace(warehouseID)
	if warehouseID == "" {
		return nil, errors.New("missing warehouse_id")
	}
	query := `
		SELECT sm.warehouse_id, sm.product_id, p.name, SUM(sm.qty_delta) AS on_hand_qty
		FROM stock_movements AS sm
		LEFT JOIN products AS p ON p.id = sm.product_id
		WHERE sm.warehouse_id = $1
	`
	args := []any{warehouseID}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		args = append(args, "%"+keyword+"%")
		query += " AND p.name ILIKE $" + itoa(len(args))
	}
	query += `
		GROUP BY sm.warehouse_id, sm.product_id, p.name
		ORDER BY on_hand_qty DESC
	`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]repositories.InventoryItem, 0)
	for rows.Next() {
		var item repositories.InventoryItem
		if err := rows.Scan(&item.WarehouseID, &item.ProductID, &item.ProductName, &item.OnHandQty); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func trimmedStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func itoa(value int) string {
	switch value {
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	default:
		return strconv.Itoa(value)
	}
}

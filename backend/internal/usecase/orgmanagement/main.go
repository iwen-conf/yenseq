package orgmanagement

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
)

type Service struct {
	q  repositories.Querier
	tx repositories.TxManager
}

func New(q repositories.Querier, tx repositories.TxManager) Contract {
	return &Service{q: q, tx: tx}
}

func (s *Service) ListStores(ctx context.Context, actor *authdomain.ActorScope, limit int, keyword string) ([]StoreView, error) {
	if s == nil || s.q == nil {
		return nil, errors.New("missing organization database")
	}
	if limit <= 0 {
		limit = 100
	}
	args := orgSQLArgs{}
	query := strings.Builder{}
	query.WriteString(storeSelectSQL())
	query.WriteString(" WHERE 1 = 1")
	appendStoreScope(&query, &args, actor, "s.id")
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		ph := args.add("%" + keyword + "%")
		query.WriteString(" AND (s.contact LIKE ")
		query.WriteString(ph)
		query.WriteString(" OR s.address LIKE ")
		query.WriteString(ph)
		query.WriteString(" OR o.code LIKE ")
		query.WriteString(ph)
		query.WriteString(" OR o.name LIKE ")
		query.WriteString(ph)
		query.WriteString(" OR w.name LIKE ")
		query.WriteString(ph)
		query.WriteString(")")
	}
	query.WriteString(" ORDER BY o.name ASC, s.id ASC LIMIT ")
	query.WriteString(args.add(limit))

	rows, err := s.q.Query(ctx, query.String(), args.values...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]StoreView, 0)
	for rows.Next() {
		item, err := scanStoreRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) GetStore(ctx context.Context, actor *authdomain.ActorScope, id string) (*StoreView, error) {
	if s == nil || s.q == nil {
		return nil, errors.New("missing organization database")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	args := orgSQLArgs{}
	query := strings.Builder{}
	query.WriteString(storeSelectSQL())
	query.WriteString(" WHERE s.id = ")
	query.WriteString(args.add(id))
	appendStoreScope(&query, &args, actor, "s.id")
	var item StoreView
	if err := scanStoreRowInto(s.q.QueryRow(ctx, query.String(), args.values...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (s *Service) CreateStore(ctx context.Context, actor *authdomain.ActorScope, p StoreParams) (*StoreView, error) {
	if s == nil || s.q == nil || s.tx == nil {
		return nil, errors.New("missing organization database")
	}
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		return nil, errors.New("FORBIDDEN")
	}
	normalized, err := normalizeStoreParams(p)
	if err != nil {
		return nil, err
	}
	parent, err := s.resolveParentNode(ctx, normalized.ParentOrgNodeID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, errors.New("PARENT_ORG_NOT_FOUND")
	}
	if exists, err := s.codeExists(ctx, normalized.Code, ""); err != nil {
		return nil, err
	} else if exists {
		return nil, errors.New("STORE_CODE_EXISTS")
	}
	if ok, err := s.warehouseExists(ctx, normalized.WarehouseID); err != nil {
		return nil, err
	} else if !ok {
		return nil, errors.New("WAREHOUSE_NOT_FOUND")
	}

	now := time.Now().UTC()
	storeID := uuid.NewString()
	orgNodeID := uuid.NewString()
	parentID := parent.ID
	orgPath := strings.TrimRight(parent.Path, "/") + "/" + normalized.Code
	_, err = s.tx.ExecWithReturn(ctx, func(txCtx context.Context, tx repositories.Tx) (any, error) {
		if _, err := tx.Exec(txCtx, `
			INSERT INTO org_nodes (id, parent_id, kind, code, name, path, depth, status, created_at, updated_at)
			VALUES ($1, $2, 'store', $3, $4, $5, $6, $7, $8, $9)
		`, orgNodeID, parentID, normalized.Code, normalized.Name, orgPath, parent.Depth+1, normalized.Status, now, now); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(txCtx, `
			INSERT INTO stores (id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, storeID, orgNodeID, normalized.WarehouseID, normalized.Contact, normalized.Address, normalized.Timezone, normalized.Status, now, now); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetStore(ctx, actor, storeID)
}

func (s *Service) UpdateStore(ctx context.Context, actor *authdomain.ActorScope, id string, p StoreParams) (*StoreView, error) {
	if s == nil || s.q == nil || s.tx == nil {
		return nil, errors.New("missing organization database")
	}
	current, err := s.GetStore(ctx, actor, id)
	if err != nil || current == nil {
		return current, err
	}
	if err := ensureStoreWritable(actor, current.ID); err != nil {
		return nil, err
	}
	normalized, err := normalizeStoreParams(p)
	if err != nil {
		return nil, err
	}
	parentID := strings.TrimSpace(normalized.ParentOrgNodeID)
	if parentID == "" {
		parentID = current.ParentOrgNodeID
	}
	parent, err := s.resolveParentNode(ctx, parentID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, errors.New("PARENT_ORG_NOT_FOUND")
	}
	if exists, err := s.codeExists(ctx, normalized.Code, current.OrgNodeID); err != nil {
		return nil, err
	} else if exists {
		return nil, errors.New("STORE_CODE_EXISTS")
	}
	if ok, err := s.warehouseExists(ctx, normalized.WarehouseID); err != nil {
		return nil, err
	} else if !ok {
		return nil, errors.New("WAREHOUSE_NOT_FOUND")
	}
	now := time.Now().UTC()
	parentIDValue := parent.ID
	orgPath := strings.TrimRight(parent.Path, "/") + "/" + normalized.Code
	_, err = s.tx.ExecWithReturn(ctx, func(txCtx context.Context, tx repositories.Tx) (any, error) {
		if _, err := tx.Exec(txCtx, `
			UPDATE org_nodes
			SET parent_id = $2, code = $3, name = $4, path = $5, depth = $6, status = $7, updated_at = $8
			WHERE id = $1
		`, current.OrgNodeID, parentIDValue, normalized.Code, normalized.Name, orgPath, parent.Depth+1, normalized.Status, now); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(txCtx, `
			UPDATE stores
			SET warehouse_id = $2, contact = $3, address = $4, timezone = $5, status = $6, updated_at = $7
			WHERE id = $1
		`, current.ID, normalized.WarehouseID, normalized.Contact, normalized.Address, normalized.Timezone, normalized.Status, now); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetStore(ctx, actor, current.ID)
}

func (s *Service) DeleteStore(ctx context.Context, actor *authdomain.ActorScope, id string) (bool, error) {
	if s == nil || s.q == nil || s.tx == nil {
		return false, errors.New("missing organization database")
	}
	current, err := s.GetStore(ctx, actor, id)
	if err != nil || current == nil {
		return false, err
	}
	if err := ensureStoreWritable(actor, current.ID); err != nil {
		return false, err
	}
	refs, err := s.countStoreReferences(ctx, current)
	if err != nil {
		return false, err
	}
	if refs > 0 {
		return false, errors.New("STORE_IN_USE")
	}
	if children, err := s.countOrgChildren(ctx, current.OrgNodeID); err != nil {
		return false, err
	} else if children > 0 {
		return false, errors.New("ORG_NODE_HAS_CHILDREN")
	}
	if err := s.tx.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		if _, err := tx.Exec(txCtx, `DELETE FROM stores WHERE id = $1`, current.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(txCtx, `DELETE FROM org_nodes WHERE id = $1`, current.OrgNodeID); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return false, err
	}
	return true, nil
}

type normalizedStoreParams struct {
	Code            string
	Name            string
	ParentOrgNodeID string
	WarehouseID     string
	Contact         string
	Address         string
	Timezone        string
	Status          string
}

type orgParentNode struct {
	ID    string
	Path  string
	Depth int
}

func normalizeStoreParams(p StoreParams) (normalizedStoreParams, error) {
	code := strings.TrimSpace(p.Code)
	if code == "" {
		return normalizedStoreParams{}, errors.New("STORE_CODE_REQUIRED")
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return normalizedStoreParams{}, errors.New("STORE_NAME_REQUIRED")
	}
	warehouseID := strings.TrimSpace(p.WarehouseID)
	if warehouseID == "" {
		return normalizedStoreParams{}, errors.New("WAREHOUSE_REQUIRED")
	}
	status := strings.TrimSpace(p.Status)
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "inactive" {
		return normalizedStoreParams{}, errors.New("INVALID_STORE_STATUS")
	}
	timezone := strings.TrimSpace(p.Timezone)
	if timezone == "" {
		timezone = "Asia/Shanghai"
	}
	contact := strings.TrimSpace(p.Contact)
	if contact == "" {
		contact = name
	}
	return normalizedStoreParams{
		Code:            code,
		Name:            name,
		ParentOrgNodeID: strings.TrimSpace(p.ParentOrgNodeID),
		WarehouseID:     warehouseID,
		Contact:         contact,
		Address:         strings.TrimSpace(p.Address),
		Timezone:        timezone,
		Status:          status,
	}, nil
}

func (s *Service) resolveParentNode(ctx context.Context, parentID string) (*orgParentNode, error) {
	var parent orgParentNode
	parentID = strings.TrimSpace(parentID)
	if parentID != "" {
		err := s.q.QueryRow(ctx, `
			SELECT id, path, depth
			FROM org_nodes
			WHERE id = $1 AND kind <> 'store'
		`, parentID).Scan(&parent.ID, &parent.Path, &parent.Depth)
		if err != nil {
			if isNoRows(err) {
				return nil, nil
			}
			return nil, err
		}
		return &parent, nil
	}
	err := s.q.QueryRow(ctx, `
		SELECT id, path, depth
		FROM org_nodes
		WHERE kind IN ('region', 'company') AND status = 'active'
		ORDER BY depth DESC, created_at ASC
		LIMIT 1
	`).Scan(&parent.ID, &parent.Path, &parent.Depth)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &parent, nil
}

func (s *Service) codeExists(ctx context.Context, code string, excludeOrgNodeID string) (bool, error) {
	args := orgSQLArgs{}
	query := strings.Builder{}
	query.WriteString("SELECT COUNT(*) FROM org_nodes WHERE code = ")
	query.WriteString(args.add(code))
	if excludeOrgNodeID = strings.TrimSpace(excludeOrgNodeID); excludeOrgNodeID != "" {
		query.WriteString(" AND id <> ")
		query.WriteString(args.add(excludeOrgNodeID))
	}
	var count int64
	if err := s.q.QueryRow(ctx, query.String(), args.values...).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Service) warehouseExists(ctx context.Context, warehouseID string) (bool, error) {
	var count int64
	if err := s.q.QueryRow(ctx, `SELECT COUNT(*) FROM warehouses WHERE id = $1`, warehouseID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Service) countStoreReferences(ctx context.Context, store *StoreView) (int64, error) {
	if store == nil {
		return 0, nil
	}
	var count int64
	err := s.q.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM user_store_memberships WHERE org_node_id = $1) +
			(SELECT COUNT(*) FROM purchase_inbounds WHERE store_id = $2) +
			(SELECT COUNT(*) FROM purchase_returns WHERE store_id = $2) +
			(SELECT COUNT(*) FROM sales_outbounds WHERE store_id = $2) +
			(SELECT COUNT(*) FROM sales_returns WHERE store_id = $2) +
			(SELECT COUNT(*) FROM stock_movements WHERE store_id = $2) +
			(SELECT COUNT(*) FROM order_requests WHERE store_id = $2) +
			(SELECT COUNT(*) FROM store_transfers WHERE from_store_id = $2 OR to_store_id = $2) +
			(SELECT COUNT(*) FROM stock_damages WHERE store_id = $2) +
			(SELECT COUNT(*) FROM ad_hoc_purchases WHERE store_id = $2) +
			(SELECT COUNT(*) FROM shipments WHERE from_store_id = $2 OR to_store_id = $2) +
			(SELECT COUNT(*) FROM assets WHERE store_id = $2 OR org_node_id = $1) +
			(SELECT COUNT(*) FROM asset_claims WHERE org_node_id = $1) +
			(SELECT COUNT(*) FROM asset_repairs WHERE org_node_id = $1) +
			(SELECT COUNT(*) FROM asset_scraps WHERE org_node_id = $1) +
			(SELECT COUNT(*) FROM workflow_instances WHERE biz_org_node_id = $1) +
			(SELECT COUNT(*) FROM freight_records WHERE org_node_id = $1)
	`, store.OrgNodeID, store.ID).Scan(&count)
	return count, err
}

func (s *Service) countOrgChildren(ctx context.Context, orgNodeID string) (int64, error) {
	var count int64
	if err := s.q.QueryRow(ctx, `SELECT COUNT(*) FROM org_nodes WHERE parent_id = $1`, orgNodeID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

type orgSQLArgs struct {
	values []any
}

func (a *orgSQLArgs) add(value any) string {
	a.values = append(a.values, value)
	return "$" + strconv.Itoa(len(a.values))
}

func appendStoreScope(query *strings.Builder, args *orgSQLArgs, actor *authdomain.ActorScope, column string) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return
	}
	ids := trimmedStrings(actor.StoreIDs)
	if len(ids) == 0 {
		query.WriteString(" AND 1 = 0")
		return
	}
	query.WriteString(" AND ")
	query.WriteString(column)
	query.WriteString(" IN (")
	for i, id := range ids {
		if i > 0 {
			query.WriteString(", ")
		}
		query.WriteString(args.add(id))
	}
	query.WriteString(")")
}

func ensureStoreWritable(actor *authdomain.ActorScope, storeID string) error {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil
	}
	for _, allowed := range actor.StoreIDs {
		if strings.TrimSpace(allowed) == storeID {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}

func storeSelectSQL() string {
	return `
		SELECT
			s.id,
			s.org_node_id,
			COALESCE(o.parent_id, '') AS parent_org_node_id,
			s.warehouse_id,
			COALESCE(w.name, '') AS warehouse_name,
			o.code,
			o.name,
			s.contact,
			s.address,
			s.timezone,
			s.status,
			s.created_at,
			s.updated_at
		FROM stores s
		JOIN org_nodes o ON o.id = s.org_node_id
		LEFT JOIN warehouses w ON w.id = s.warehouse_id
	`
}

type storeScanner interface {
	Scan(dest ...any) error
}

func scanStoreRow(scanner storeScanner) (StoreView, error) {
	var item StoreView
	if err := scanStoreRowInto(scanner, &item); err != nil {
		return StoreView{}, err
	}
	return item, nil
}

func scanStoreRowInto(scanner storeScanner, item *StoreView) error {
	if scanner == nil {
		return sql.ErrNoRows
	}
	return scanner.Scan(
		&item.ID,
		&item.OrgNodeID,
		&item.ParentOrgNodeID,
		&item.WarehouseID,
		&item.WarehouseName,
		&item.Code,
		&item.Name,
		&item.Contact,
		&item.Address,
		&item.Timezone,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func trimmedStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(fmt.Sprint(err)), "no rows")
}

package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrgNodeRepository struct {
	pool *pgxpool.Pool
}

func NewOrgNodeRepository(pool *pgxpool.Pool) repositories.OrgNode {
	return &OrgNodeRepository{pool: pool}
}

func (r *OrgNodeRepository) Create(ctx context.Context, node *entities.OrgNode) error {
	if node == nil {
		return errors.New("nil org node")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO org_nodes (id, parent_id, kind, code, name, path, depth, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, node.ID, node.ParentID, node.Kind, node.Code, node.Name, node.Path, node.Depth, node.Status, node.CreatedAt, node.UpdatedAt)
	return err
}

func (r *OrgNodeRepository) GetByID(ctx context.Context, id string) (*entities.OrgNode, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.OrgNode
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, kind, code, name, path, depth, status, created_at, updated_at
		FROM org_nodes
		WHERE id = $1
	`, id).Scan(&item.ID, &item.ParentID, &item.Kind, &item.Code, &item.Name, &item.Path, &item.Depth, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OrgNodeRepository) GetByCode(ctx context.Context, code string) (*entities.OrgNode, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var item entities.OrgNode
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, kind, code, name, path, depth, status, created_at, updated_at
		FROM org_nodes
		WHERE code = $1
	`, code).Scan(&item.ID, &item.ParentID, &item.Kind, &item.Code, &item.Name, &item.Path, &item.Depth, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OrgNodeRepository) ListChildren(ctx context.Context, parentID string) ([]entities.OrgNode, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, kind, code, name, path, depth, status, created_at, updated_at
		FROM org_nodes
		WHERE parent_id = $1
		ORDER BY name ASC
	`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.OrgNode, 0)
	for rows.Next() {
		var item entities.OrgNode
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Kind, &item.Code, &item.Name, &item.Path, &item.Depth, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *OrgNodeRepository) ListSubtree(ctx context.Context, path string) ([]entities.OrgNode, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("missing path")
	}
	pattern := path
	if !strings.HasSuffix(pattern, "/") {
		pattern += "/"
	}
	pattern += "%"
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, kind, code, name, path, depth, status, created_at, updated_at
		FROM org_nodes
		WHERE path = $1 OR path LIKE $2
		ORDER BY depth ASC, name ASC
	`, path, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.OrgNode, 0)
	for rows.Next() {
		var item entities.OrgNode
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Kind, &item.Code, &item.Name, &item.Path, &item.Depth, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type StoreRepository struct {
	pool *pgxpool.Pool
}

func NewStoreRepository(pool *pgxpool.Pool) repositories.Store {
	return &StoreRepository{pool: pool}
}

func (r *StoreRepository) Create(ctx context.Context, store *entities.Store) error {
	if store == nil {
		return errors.New("nil store")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO stores (id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, store.ID, store.OrgNodeID, store.WarehouseID, store.Contact, store.Address, store.Timezone, store.Status, store.CreatedAt, store.UpdatedAt)
	return err
}

func (r *StoreRepository) GetByID(ctx context.Context, id string) (*entities.Store, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.Store
	err := r.pool.QueryRow(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		WHERE id = $1
	`, id).Scan(&item.ID, &item.OrgNodeID, &item.WarehouseID, &item.Contact, &item.Address, &item.Timezone, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *StoreRepository) GetByOrgNodeID(ctx context.Context, orgNodeID string) (*entities.Store, error) {
	orgNodeID = strings.TrimSpace(orgNodeID)
	if orgNodeID == "" {
		return nil, nil
	}
	var item entities.Store
	err := r.pool.QueryRow(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		WHERE org_node_id = $1
	`, orgNodeID).Scan(&item.ID, &item.OrgNodeID, &item.WarehouseID, &item.Contact, &item.Address, &item.Timezone, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *StoreRepository) ListByIDs(ctx context.Context, ids []string) ([]entities.Store, error) {
	if len(ids) == 0 {
		return []entities.Store{}, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		WHERE id = ANY($1)
		ORDER BY id ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.Store, 0)
	for rows.Next() {
		var item entities.Store
		if err := rows.Scan(&item.ID, &item.OrgNodeID, &item.WarehouseID, &item.Contact, &item.Address, &item.Timezone, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *StoreRepository) List(ctx context.Context) ([]entities.Store, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.Store, 0)
	for rows.Next() {
		var item entities.Store
		if err := rows.Scan(&item.ID, &item.OrgNodeID, &item.WarehouseID, &item.Contact, &item.Address, &item.Timezone, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type UserStoreMembershipRepository struct {
	pool *pgxpool.Pool
}

func NewUserStoreMembershipRepository(pool *pgxpool.Pool) repositories.UserStoreMembership {
	return &UserStoreMembershipRepository{pool: pool}
}

func (r *UserStoreMembershipRepository) Create(ctx context.Context, membership *entities.UserStoreMembership) error {
	if membership == nil {
		return errors.New("nil membership")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_store_memberships (id, user_id, org_node_id, role, is_primary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, membership.ID, membership.UserID, membership.OrgNodeID, membership.Role, membership.IsPrimary, membership.CreatedAt)
	return err
}

func (r *UserStoreMembershipRepository) ListByUserID(ctx context.Context, userID string) ([]entities.UserStoreMembership, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, org_node_id, role, is_primary, created_at
		FROM user_store_memberships
		WHERE user_id = $1
		ORDER BY is_primary DESC, created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.UserStoreMembership, 0)
	for rows.Next() {
		var item entities.UserStoreMembership
		if err := rows.Scan(&item.ID, &item.UserID, &item.OrgNodeID, &item.Role, &item.IsPrimary, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *UserStoreMembershipRepository) ListByOrgNodeID(ctx context.Context, orgNodeID string) ([]entities.UserStoreMembership, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, org_node_id, role, is_primary, created_at
		FROM user_store_memberships
		WHERE org_node_id = $1
		ORDER BY created_at ASC
	`, orgNodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.UserStoreMembership, 0)
	for rows.Next() {
		var item entities.UserStoreMembership
		if err := rows.Scan(&item.ID, &item.UserID, &item.OrgNodeID, &item.Role, &item.IsPrimary, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *UserStoreMembershipRepository) ListByRole(ctx context.Context, role string) ([]entities.UserStoreMembership, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, org_node_id, role, is_primary, created_at
		FROM user_store_memberships
		WHERE role = $1
		ORDER BY created_at ASC
	`, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]entities.UserStoreMembership, 0)
	for rows.Next() {
		var item entities.UserStoreMembership
		if err := rows.Scan(&item.ID, &item.UserID, &item.OrgNodeID, &item.Role, &item.IsPrimary, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

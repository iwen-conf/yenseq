package repository

import (
	"context"
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type OrgNode struct {
	db *gorm.DB
}

func NewOrgNodeRepository(db *gorm.DB) repositories.OrgNode {
	return &OrgNode{db: db}
}

func (r *OrgNode) Create(ctx context.Context, node *entities.OrgNode) error {
	if node == nil {
		return errors.New("nil org node")
	}
	return r.db.WithContext(ctx).Create(node).Error
}

func (r *OrgNode) GetByID(ctx context.Context, id string) (*entities.OrgNode, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var node entities.OrgNode
	if err := r.db.WithContext(ctx).First(&node, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &node, nil
}

func (r *OrgNode) GetByCode(ctx context.Context, code string) (*entities.OrgNode, error) {
	if strings.TrimSpace(code) == "" {
		return nil, nil
	}
	var node entities.OrgNode
	if err := r.db.WithContext(ctx).First(&node, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &node, nil
}

func (r *OrgNode) ListChildren(ctx context.Context, parentID string) ([]entities.OrgNode, error) {
	var items []entities.OrgNode
	if err := r.db.WithContext(ctx).Where("parent_id = ?", parentID).Order("name asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *OrgNode) ListSubtree(ctx context.Context, path string) ([]entities.OrgNode, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("missing path")
	}
	pattern := path
	if !strings.HasSuffix(pattern, "/") {
		pattern += "/"
	}
	pattern += "%"
	var items []entities.OrgNode
	if err := r.db.WithContext(ctx).
		Where("path = ? OR path LIKE ?", path, pattern).
		Order("depth asc, name asc").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type Store struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) repositories.Store {
	return &Store{db: db}
}

func (r *Store) Create(ctx context.Context, store *entities.Store) error {
	if store == nil {
		return errors.New("nil store")
	}
	return r.db.WithContext(ctx).Create(store).Error
}

func (r *Store) GetByID(ctx context.Context, id string) (*entities.Store, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.Store
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Store) GetByOrgNodeID(ctx context.Context, orgNodeID string) (*entities.Store, error) {
	if strings.TrimSpace(orgNodeID) == "" {
		return nil, nil
	}
	var item entities.Store
	if err := r.db.WithContext(ctx).First(&item, "org_node_id = ?", orgNodeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Store) ListByIDs(ctx context.Context, ids []string) ([]entities.Store, error) {
	if len(ids) == 0 {
		return []entities.Store{}, nil
	}
	var items []entities.Store
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Order("id asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Store) List(ctx context.Context) ([]entities.Store, error) {
	var items []entities.Store
	if err := r.db.WithContext(ctx).Order("id asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type UserStoreMembership struct {
	db *gorm.DB
}

func NewUserStoreMembershipRepository(db *gorm.DB) repositories.UserStoreMembership {
	return &UserStoreMembership{db: db}
}

func (r *UserStoreMembership) Create(ctx context.Context, membership *entities.UserStoreMembership) error {
	if membership == nil {
		return errors.New("nil membership")
	}
	return r.db.WithContext(ctx).Create(membership).Error
}

func (r *UserStoreMembership) ListByUserID(ctx context.Context, userID string) ([]entities.UserStoreMembership, error) {
	var items []entities.UserStoreMembership
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_primary desc, created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *UserStoreMembership) ListByOrgNodeID(ctx context.Context, orgNodeID string) ([]entities.UserStoreMembership, error) {
	var items []entities.UserStoreMembership
	if err := r.db.WithContext(ctx).Where("org_node_id = ?", orgNodeID).Order("created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *UserStoreMembership) ListByRole(ctx context.Context, role string) ([]entities.UserStoreMembership, error) {
	var items []entities.UserStoreMembership
	if err := r.db.WithContext(ctx).Where("role = ?", role).Order("created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/infrastructure/persistence/scopes"
	"gorm.io/gorm"
)

type OrderRequestRepository struct {
	db *gorm.DB
}

func NewOrderRequestRepository(db *gorm.DB) repositories.OrderRequestRepository {
	return &OrderRequestRepository{db: db}
}

func (r *OrderRequestRepository) Create(ctx context.Context, doc *entities.OrderRequest) error {
	if doc == nil {
		return errors.New("nil order request")
	}
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *OrderRequestRepository) Update(ctx context.Context, doc *entities.OrderRequest) error {
	if doc == nil {
		return errors.New("nil order request")
	}
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Updates(doc).Error
}

func (r *OrderRequestRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.OrderRequest, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.OrderRequest
	err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
		First(&item, "id = ?", id).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *OrderRequestRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.OrderRequest, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
		Order("created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.OrderRequest
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type StoreTransferRepository struct {
	db *gorm.DB
}

func NewStoreTransferRepository(db *gorm.DB) repositories.StoreTransferRepository {
	return &StoreTransferRepository{db: db}
}

func (r *StoreTransferRepository) Create(ctx context.Context, doc *entities.StoreTransfer) error {
	if doc == nil {
		return errors.New("nil store transfer")
	}
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *StoreTransferRepository) Update(ctx context.Context, doc *entities.StoreTransfer) error {
	if doc == nil {
		return errors.New("nil store transfer")
	}
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Updates(doc).Error
}

func (r *StoreTransferRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StoreTransfer, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.StoreTransfer
	err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "from_store_id")).
		Preload("Items").
		First(&item, "id = ?", id).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *StoreTransferRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StoreTransfer, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "from_store_id")).
		Preload("Items").
		Order("created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.StoreTransfer
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

type StockDamageRepository struct {
	db *gorm.DB
}

func NewStockDamageRepository(db *gorm.DB) repositories.StockDamageRepository {
	return &StockDamageRepository{db: db}
}

func (r *StockDamageRepository) Create(ctx context.Context, doc *entities.StockDamage) error {
	if doc == nil {
		return errors.New("nil stock damage")
	}
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *StockDamageRepository) Update(ctx context.Context, doc *entities.StockDamage) error {
	if doc == nil {
		return errors.New("nil stock damage")
	}
	return r.db.WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Updates(doc).Error
}

func (r *StockDamageRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.StockDamage, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil
	}
	var item entities.StockDamage
	err := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
		First(&item, "id = ?", id).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *StockDamageRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.StockDamage, error) {
	if limit <= 0 {
		limit = 100
	}
	q := r.db.WithContext(ctx).
		Scopes(scopes.ApplyStoreScope(actor, "store_id")).
		Preload("Items").
		Order("created_at desc").
		Limit(limit)
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var items []entities.StockDamage
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

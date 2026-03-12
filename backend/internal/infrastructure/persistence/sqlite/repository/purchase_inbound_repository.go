package repository

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type PurchaseInboundRepository struct {
	db *gorm.DB
}

func NewPurchaseInboundRepository(db *gorm.DB) repositories.PurchaseInboundRepository {
	return &PurchaseInboundRepository{db: db}
}

func (r *PurchaseInboundRepository) Create(ctx context.Context, doc *entities.PurchaseInbound) error {
	if doc == nil {
		return errors.New("nil purchase inbound")
	}
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *PurchaseInboundRepository) GetByID(ctx context.Context, id string) (*entities.PurchaseInbound, error) {
	if id == "" {
		return nil, nil
	}
	var doc entities.PurchaseInbound
	err := r.db.WithContext(ctx).Preload("Lines").First(&doc, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (r *PurchaseInboundRepository) ListRecent(ctx context.Context, limit int) ([]entities.PurchaseInbound, error) {
	if limit <= 0 {
		limit = 50
	}
	var docs []entities.PurchaseInbound
	err := r.db.WithContext(ctx).Order("created_at desc").Limit(limit).Find(&docs).Error
	return docs, err
}

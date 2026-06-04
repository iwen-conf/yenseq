package controllers

import (
	"errors"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

const defaultWarehouseName = "默认仓库"

func (c *Controllers) GetInventory(ctx *gin.Context) {
	wh, err := c.resolveInventoryWarehouse(ctx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if wh == nil {
		responses.Success(ctx, gin.H{"warehouse_id": "", "items": []repositories.InventoryItem{}})
		return
	}
	keyword := strings.TrimSpace(ctx.Query("keyword"))

	items, err := c.repos.StockMovements.GetInventory(ctx, wh.ID, keyword)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"warehouse_id": wh.ID, "items": items})
}

func (c *Controllers) ListStockMovements(ctx *gin.Context) {
	limit := 100
	if v := strings.TrimSpace(ctx.Query("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > 500 {
				n = 500
			}
			limit = n
		}
	}
	productID := strings.TrimSpace(ctx.Query("product_id"))
	actor := actorScopeFromGin(ctx)
	var (
		items []entities.StockMovement
		err   error
	)
	if actor != nil && actor.Mode != authdomain.ScopeModeGlobal {
		items, err = c.repos.StockMovements.ListRecentByWarehouses(ctx, limit, productID, actor.WarehouseIDs)
	} else {
		items, err = c.repos.StockMovements.ListRecent(ctx, limit, productID)
	}
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) resolveInventoryWarehouse(ctx *gin.Context) (*entities.Warehouse, error) {
	actor := actorScopeFromGin(ctx)
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return c.ensureDefaultWarehouse(ctx)
	}
	for _, id := range actor.WarehouseIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if c.repos.Warehouses != nil {
			wh, err := c.repos.Warehouses.GetByID(ctx, id)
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

func (c *Controllers) ensureDefaultWarehouse(ctx *gin.Context) (*entities.Warehouse, error) {
	if c.repos.Warehouses == nil {
		return nil, errors.New("warehouses repo disabled")
	}
	wh, err := c.repos.Warehouses.GetByName(ctx, defaultWarehouseName)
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
		Name:      defaultWarehouseName,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := c.repos.Warehouses.Create(ctx, wh); err != nil {
		// concurrent create: try re-fetch once
		if wh2, err2 := c.repos.Warehouses.GetByName(ctx, defaultWarehouseName); err2 == nil && wh2 != nil {
			return wh2, nil
		}
		return nil, err
	}
	return wh, nil
}

package controllers

import (
	"errors"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	inventoryUC "cloudpsi-backend/internal/usecase/inventory"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) GetInventory(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	summary, err := service.Summary(ctx.Request.Context(), actorScopeFromGin(ctx), ctx.Query("keyword"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"warehouse_id": summary.WarehouseID, "items": summary.Items})
}

func (c *Controllers) ListStockMovements(ctx *gin.Context) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListMovements(
		ctx.Request.Context(),
		actorScopeFromGin(ctx),
		parsePositiveInt(ctx.Query("limit"), 100, 500),
		strings.TrimSpace(ctx.Query("product_id")),
	)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) resolveInventoryWarehouse(ctx *gin.Context) (*entities.Warehouse, error) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.ResolveWarehouse(ctx.Request.Context(), actorScopeFromGin(ctx))
}

func (c *Controllers) ensureDefaultWarehouse(ctx *gin.Context) (*entities.Warehouse, error) {
	service, err := c.inventoryServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.EnsureDefaultWarehouse(ctx.Request.Context())
}

func (c *Controllers) inventoryServiceOrError() (inventoryUC.Contract, error) {
	if c.inventoryService == nil {
		return nil, errors.New("missing inventory service")
	}
	return c.inventoryService, nil
}

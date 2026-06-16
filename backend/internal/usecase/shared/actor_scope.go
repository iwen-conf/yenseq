package shared

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type actorScopeContextKey struct{}

func WithActorScope(ctx context.Context, actor *authdomain.ActorScope) context.Context {
	// 1. 调用“context.Background”校验“shared.WithActorScope”的业务前置条件或分支条件
	if ctx == nil {
		ctx = context.Background()
	}
	// 2. 调用“context.WithValue”生成并返回“shared.WithActorScope”的业务处理结果
	return context.WithValue(ctx, actorScopeContextKey{}, actor)
}

func ActorScopeFromContext(ctx context.Context) *authdomain.ActorScope {
	// 1. 在“shared.ActorScopeFromContext”中校验业务分支条件
	if ctx == nil {
		return nil
	}
	// 2. 调用“ctx.Value”获取或更新“shared.ActorScopeFromContext”的业务数据
	actor, _ := ctx.Value(actorScopeContextKey{}).(*authdomain.ActorScope)
	// 3. 返回“shared.ActorScopeFromContext”的业务处理结果
	return actor
}

func ResolveScopedStore(ctx context.Context, q repositories.Querier) (*entities.Store, error) {
	// 1. 调用“ActorScopeFromContext”获取或更新“shared.ResolveScopedStore”的业务数据
	actor := ActorScopeFromContext(ctx)
	// 2. 在“shared.ResolveScopedStore”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil, nil
	}
	// 3. 调用“len”校验“shared.ResolveScopedStore”的业务前置条件或分支条件
	if len(actor.StoreIDs) == 0 {
		return nil, nil
	}

	// 4. 调用“strings.TrimSpace”获取或更新“shared.ResolveScopedStore”的业务数据
	storeID := strings.TrimSpace(actor.StoreIDs[0])
	// 5. 在“shared.ResolveScopedStore”中校验业务分支条件
	if storeID == "" {
		return nil, nil
	}

	// 6. 在“shared.ResolveScopedStore”中声明业务处理所需数据
	var store entities.Store
	// 7. 在“shared.ResolveScopedStore”中校验业务分支条件
	if q == nil {
		return nil, nil
	}
	// 8. 调用“Scan”校验“shared.ResolveScopedStore”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		WHERE id = $1
	`, storeID).Scan(
		&store.ID,
		&store.OrgNodeID,
		&store.WarehouseID,
		&store.Contact,
		&store.Address,
		&store.Timezone,
		&store.Status,
		&store.CreatedAt,
		&store.UpdatedAt,
	); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// 9. 返回“shared.ResolveScopedStore”的业务处理结果
	return &store, nil
}

func ResolveStoreByWarehouse(ctx context.Context, q repositories.Querier, warehouseID string) (*entities.Store, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“shared.ResolveStoreByWarehouse”的业务数据
	warehouseID = strings.TrimSpace(warehouseID)
	// 2. 在“shared.ResolveStoreByWarehouse”中校验业务分支条件
	if warehouseID == "" {
		return nil, nil
	}

	// 3. 在“shared.ResolveStoreByWarehouse”中声明业务处理所需数据
	var store entities.Store
	// 4. 在“shared.ResolveStoreByWarehouse”中校验业务分支条件
	if q == nil {
		return nil, nil
	}
	// 5. 调用“Scan”校验“shared.ResolveStoreByWarehouse”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at
		FROM stores
		WHERE warehouse_id = $1
		ORDER BY id ASC
		LIMIT 1
	`, warehouseID).Scan(
		&store.ID,
		&store.OrgNodeID,
		&store.WarehouseID,
		&store.Contact,
		&store.Address,
		&store.Timezone,
		&store.Status,
		&store.CreatedAt,
		&store.UpdatedAt,
	); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// 6. 返回“shared.ResolveStoreByWarehouse”的业务处理结果
	return &store, nil
}

func ResolveWarehouseScope(ctx context.Context, q repositories.Querier, warehouseID string) (*string, *string, error) {
	// 1. 调用“ResolveStoreByWarehouse”获取或更新“shared.ResolveWarehouseScope”的业务数据
	store, err := ResolveStoreByWarehouse(ctx, q, warehouseID)
	// 2. 在“shared.ResolveWarehouseScope”中校验业务分支条件
	if err != nil || store == nil {
		return nil, nil, err
	}

	// 3. 在“shared.ResolveWarehouseScope”中计算并保存业务中间结果
	storeID := store.ID
	// 4. 在“shared.ResolveWarehouseScope”中计算并保存业务中间结果
	orgNodeID := store.OrgNodeID
	// 5. 返回“shared.ResolveWarehouseScope”的业务处理结果
	return &storeID, &orgNodeID, nil
}

func EnsureWarehouseAllowed(actor *authdomain.ActorScope, warehouseID string) error {
	// 1. 在“shared.EnsureWarehouseAllowed”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.EnsureWarehouseAllowed”的业务数据
	warehouseID = strings.TrimSpace(warehouseID)
	// 3. 调用“strings.TrimSpace”遍历并处理“shared.EnsureWarehouseAllowed”的业务数据
	for _, item := range actor.WarehouseIDs {
		if strings.TrimSpace(item) == warehouseID {
			return nil
		}
	}
	// 4. 调用“errors.New”生成并返回“shared.EnsureWarehouseAllowed”的业务处理结果
	return errors.New("FORBIDDEN")
}

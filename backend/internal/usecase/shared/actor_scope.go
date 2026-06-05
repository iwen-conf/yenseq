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
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, actorScopeContextKey{}, actor)
}

func ActorScopeFromContext(ctx context.Context) *authdomain.ActorScope {
	if ctx == nil {
		return nil
	}
	actor, _ := ctx.Value(actorScopeContextKey{}).(*authdomain.ActorScope)
	return actor
}

func ResolveScopedStore(ctx context.Context, q repositories.Querier) (*entities.Store, error) {
	actor := ActorScopeFromContext(ctx)
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil, nil
	}
	if len(actor.StoreIDs) == 0 {
		return nil, nil
	}

	storeID := strings.TrimSpace(actor.StoreIDs[0])
	if storeID == "" {
		return nil, nil
	}

	var store entities.Store
	if q == nil {
		return nil, nil
	}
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
	return &store, nil
}

func ResolveStoreByWarehouse(ctx context.Context, q repositories.Querier, warehouseID string) (*entities.Store, error) {
	warehouseID = strings.TrimSpace(warehouseID)
	if warehouseID == "" {
		return nil, nil
	}

	var store entities.Store
	if q == nil {
		return nil, nil
	}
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
	return &store, nil
}

func ResolveWarehouseScope(ctx context.Context, q repositories.Querier, warehouseID string) (*string, *string, error) {
	store, err := ResolveStoreByWarehouse(ctx, q, warehouseID)
	if err != nil || store == nil {
		return nil, nil, err
	}

	storeID := store.ID
	orgNodeID := store.OrgNodeID
	return &storeID, &orgNodeID, nil
}

func EnsureWarehouseAllowed(actor *authdomain.ActorScope, warehouseID string) error {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return nil
	}
	warehouseID = strings.TrimSpace(warehouseID)
	for _, item := range actor.WarehouseIDs {
		if strings.TrimSpace(item) == warehouseID {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}

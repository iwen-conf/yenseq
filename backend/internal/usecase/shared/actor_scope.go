package shared

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"gorm.io/gorm"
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

func ResolveScopedStore(ctx context.Context, tx *gorm.DB) (*entities.Store, error) {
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
	if err := tx.First(&store, "id = ?", storeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &store, nil
}

func ResolveStoreByWarehouse(tx *gorm.DB, warehouseID string) (*entities.Store, error) {
	warehouseID = strings.TrimSpace(warehouseID)
	if warehouseID == "" {
		return nil, nil
	}

	var store entities.Store
	if err := tx.Where("warehouse_id = ?", warehouseID).Order("id asc").First(&store).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &store, nil
}

func ResolveWarehouseScope(tx *gorm.DB, warehouseID string) (*string, *string, error) {
	store, err := ResolveStoreByWarehouse(tx, warehouseID)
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

func ScopeWarehouseQuery(q *gorm.DB, actor *authdomain.ActorScope, column string) *gorm.DB {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return q
	}
	if len(actor.WarehouseIDs) == 0 {
		return q.Where("1=0")
	}
	return q.Where(strings.TrimSpace(column)+" IN ?", actor.WarehouseIDs)
}

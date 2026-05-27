package scopes

import (
	"fmt"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"gorm.io/gorm"
)

func ApplyStoreScope(actor *authdomain.ActorScope, storeColumn string) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
			return tx
		}
		if len(actor.StoreIDs) == 0 {
			return tx.Where("1=0")
		}
		return tx.Where(fmt.Sprintf("%s IN ?", storeColumn), actor.StoreIDs)
	}
}

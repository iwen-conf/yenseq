package scopes

import (
	"fmt"
	"strings"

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

func ApplyOrgScope(actor *authdomain.ActorScope, orgColumn string) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
			return tx
		}
		if len(actor.OrgNodeIDs) == 0 {
			return tx.Where("1=0")
		}
		return tx.Where(fmt.Sprintf("%s IN ?", orgColumn), actor.OrgNodeIDs)
	}
}

func ApplyAssetScope(actor *authdomain.ActorScope, storeColumn, orgColumn string) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
			return tx
		}
		storeColumn = strings.TrimSpace(storeColumn)
		orgColumn = strings.TrimSpace(orgColumn)
		hasStores := len(actor.StoreIDs) > 0 && storeColumn != ""
		hasOrgs := len(actor.OrgNodeIDs) > 0 && orgColumn != ""
		switch {
		case hasStores && hasOrgs:
			return tx.Where(
				fmt.Sprintf("(%s IN ? OR ((%s IS NULL OR %s = '') AND %s IN ?))", storeColumn, storeColumn, storeColumn, orgColumn),
				actor.StoreIDs,
				actor.OrgNodeIDs,
			)
		case hasStores:
			return tx.Where(fmt.Sprintf("%s IN ?", storeColumn), actor.StoreIDs)
		case hasOrgs:
			return tx.Where(fmt.Sprintf("%s IN ?", orgColumn), actor.OrgNodeIDs)
		default:
			return tx.Where("1=0")
		}
	}
}

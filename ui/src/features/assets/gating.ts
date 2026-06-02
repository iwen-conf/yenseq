import type { UserRole, User } from '@/types/api'

export const ASSET_ROLES = {
  // Roles allowed to manage categories and edit basic info
  adminLike: ['admin', 'owner'] as UserRole[],
  
  // Roles allowed to submit claims, repairs, etc.
  storeLevel: ['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner'] as UserRole[],
  scrapLevel: ['store_manager', 'supply_chain_lead', 'admin', 'owner'] as UserRole[],
}

export function canSubmitClaim(user: User | null, assetStatus: string) {
  if (!user) return false
  if (assetStatus !== 'in_stock') return false
  return ASSET_ROLES.storeLevel.includes(user.role as UserRole)
}

export function canReturnAsset(user: User | null, assetStatus: string, holderUserId?: string) {
  if (!user) return false
  if (assetStatus !== 'assigned') return false
  if (['supply_chain_lead', 'admin', 'owner'].includes(user.role as UserRole)) return true
  return user.id === holderUserId
}

export function canSubmitRepair(user: User | null, assetStatus: string) {
  if (!user) return false
  if (!['in_stock', 'assigned'].includes(assetStatus)) return false
  return ASSET_ROLES.storeLevel.includes(user.role as UserRole)
}

export function canSubmitScrap(user: User | null, assetStatus: string) {
  if (!user) return false
  if (assetStatus === 'retired') return false
  return ASSET_ROLES.scrapLevel.includes(user.role as UserRole)
}

export function canEditAssetBaseInfo(user: User | null) {
  if (!user) return false
  return ASSET_ROLES.adminLike.includes(user.role as UserRole)
}

export function canManageCategories(user: User | null) {
  if (!user) return false
  return ASSET_ROLES.adminLike.includes(user.role as UserRole)
}

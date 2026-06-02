import type { UserRole } from '@/types/api'

export const AD_HOC_PURCHASE_ROLES: readonly (UserRole | string)[] = [
  'store_clerk',
  'store_manager',
  'supply_chain_lead',
  'admin',
  'owner',
] as const

export function canAccessAdHocPurchases(role: UserRole | string | null | undefined): boolean {
  return !!role && AD_HOC_PURCHASE_ROLES.includes(role)
}

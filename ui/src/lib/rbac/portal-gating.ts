import type { UserRole } from '@/types/api'

// Legacy roles that should retain their previous access
export const LEGACY_ROLES: readonly (UserRole | string)[] = ['buyer', 'seller', 'warehouse_clerk', 'auditor']

export const PORTAL_GATING = {
  // 门店视图 (Store View)
  store_order_requests: ['store_clerk', 'store_manager', 'product_lead', 'operations_lead', 'supply_chain_lead', 'admin', 'owner'] as const,
  store_damages: ['store_clerk', 'store_manager', 'supply_chain_lead', 'admin', 'owner'] as const,
  store_transfers: ['store_manager', 'supply_chain_lead', 'admin', 'owner'] as const,
  store_todos: [] as const, // all authenticated
  
  // 总部视图 (HQ View)
  hq_approvals: ['supply_chain_lead', 'admin', 'owner'] as const,
  hq_bi: ['product_lead', 'operations_lead', 'supply_chain_lead', 'admin', 'owner', ...LEGACY_ROLES] as const,
  hq_master_data: ['admin', 'owner', ...LEGACY_ROLES] as const, // admin/owner + legacy for master data & console
}

export const FEATURES = {
  supply_chain_documents: false, // Set to true when 01a routes are merged
}

export function resolveLandingRoute(role: UserRole | string | undefined): string {
  if (!role) return '/dashboard'
  
  if (['store_clerk', 'store_manager'].includes(role)) {
    return FEATURES.supply_chain_documents ? '/workflow/inbox' : '/dashboard'
  }
  
  if (['product_lead', 'operations_lead', 'supply_chain_lead'].includes(role)) {
    return '/dashboard'
  }
  
  return '/dashboard'
}

import type { User, UserRole } from '@/types/api'

export function canAllocateShipment(user: User | null): boolean {
  if (!user) return false
  return ['supply_chain_lead', 'admin', 'owner'].includes(user.role as UserRole)
}

export function canShipShipment(user: User | null): boolean {
  if (!user) return false
  return ['supply_chain_lead', 'admin', 'owner'].includes(user.role as UserRole)
}

export function canReceiveShipment(user: User | null): boolean {
  if (!user) return false
  return ['store_manager', 'store_clerk', 'admin', 'owner'].includes(user.role as UserRole)
}

import { useAuthStore } from '@/lib/stores/auth-store'
import type { PermissionKey, UserRole } from '@/types/api'

/** 非响应式：路由守卫等场景。 */
export function can(permission: PermissionKey): boolean {
  const profile = useAuthStore.getState().permissionProfile
  return !!profile?.[permission]
}

export function hasRole(role: UserRole | string | undefined, allowed: readonly (UserRole | string)[]): boolean {
  if (!role) return false
  return allowed.includes(role as UserRole)
}

/** 响应式 hook 版。 */
export function usePermission(permission: PermissionKey): boolean {
  return useAuthStore((s) => !!s.permissionProfile?.[permission])
}

export function useRole(): UserRole | string | undefined {
  return useAuthStore((s) => s.me?.role)
}

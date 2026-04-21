import type { PropsWithChildren } from 'react'
import { useAuthStore } from '@/lib/stores/auth-store'
import { BootSplash } from '@/app/suspense-fallback'
import { ForbiddenPage } from '@/app/pages/forbidden'
import type { PermissionKey, UserRole } from '@/types/api'

interface RequireRoleProps {
  roles?: readonly (UserRole | string)[]
  permissions?: readonly PermissionKey[]
}

export function RequireRole({
  roles,
  permissions,
  children,
}: PropsWithChildren<RequireRoleProps>) {
  const me = useAuthStore((s) => s.me)
  const profile = useAuthStore((s) => s.permissionProfile)

  if (!me) return <BootSplash />

  if (roles && roles.length > 0 && !roles.includes(me.role as UserRole)) {
    return <ForbiddenPage />
  }

  if (permissions && permissions.length > 0) {
    const ok = permissions.every((p) => !!profile?.[p])
    if (!ok) return <ForbiddenPage />
  }

  return <>{children}</>
}

export default RequireRole

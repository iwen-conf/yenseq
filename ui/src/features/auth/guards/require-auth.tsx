import type { PropsWithChildren } from 'react'
import { Navigate, useLocation } from '@/lib/router'
import { useAuthStore } from '@/lib/stores/auth-store'
import { BootSplash } from '@/app/suspense-fallback'
import { useHydrateCurrentUser } from '../hooks/use-hydrate-current-user'

export function RequireAuth({ children }: PropsWithChildren) {
  const location = useLocation()
  const accessToken = useAuthStore((s) => s.accessToken)
  const isHydrated = useAuthStore((s) => s.isHydrated)
  const me = useAuthStore((s) => s.me)
  const { isLoading } = useHydrateCurrentUser()

  if (!isHydrated) return <BootSplash />

  if (!accessToken) {
    return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  }

  if (!me && isLoading) return <BootSplash />

  return <>{children}</>
}

export default RequireAuth

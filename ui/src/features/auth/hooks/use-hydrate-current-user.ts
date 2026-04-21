import { useEffect } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { authApi } from '@/lib/api/resources/auth'
import { queryKeys } from '@/lib/queries/keys'
import { useAuthStore } from '@/lib/stores/auth-store'
import { profileForRole } from '@/lib/rbac/role-matrix'
import { getErrorStatus } from '@/lib/api/envelope'

/**
 * 在持有 access token 但本地缺 me/permission 时，主动拉取 /me 和 /admin-console。
 * 401 时交给 axios 拦截器做 refresh → 失败再跳登录。
 */
export function useHydrateCurrentUser() {
  const qc = useQueryClient()
  const accessToken = useAuthStore((s) => s.accessToken)
  const me = useAuthStore((s) => s.me)
  const profile = useAuthStore((s) => s.permissionProfile)

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: ({ signal }) => authApi.me(signal),
    enabled: !!accessToken,
    staleTime: 60_000,
    retry: (count, err) => getErrorStatus(err) !== 401 && count < 1,
  })

  const consoleQuery = useQuery({
    queryKey: queryKeys.adminConsole,
    queryFn: ({ signal }) => authApi.adminConsole(signal),
    enabled: !!accessToken && !!meQuery.data,
    staleTime: 5 * 60_000,
    retry: (count, err) => getErrorStatus(err) !== 401 && count < 1,
  })

  useEffect(() => {
    if (meQuery.data) {
      useAuthStore.getState().setMe(meQuery.data)
    }
  }, [meQuery.data])

  useEffect(() => {
    const user = meQuery.data
    const settings = consoleQuery.data
    if (!user) return
    const resolved = profileForRole(settings?.permissions, user.role)
    useAuthStore.getState().setPermissionProfile(resolved)
  }, [meQuery.data, consoleQuery.data])

  useEffect(() => {
    if (!accessToken) {
      qc.removeQueries({ queryKey: queryKeys.me })
      qc.removeQueries({ queryKey: queryKeys.adminConsole })
    }
  }, [accessToken, qc])

  return {
    isLoading: !!accessToken && (meQuery.isLoading || (!!meQuery.data && consoleQuery.isLoading)),
    me,
    profile,
    error: meQuery.error ?? consoleQuery.error ?? null,
  }
}

import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { PermissionProfile, User } from '@/types/api'

export interface AuthState {
  accessToken: string
  refreshToken: string
  accessTokenExpires: number
  me: User | null
  permissionProfile: PermissionProfile | null
  isHydrated: boolean
  setTokens: (access: string, refresh: string, accessExpiresSec?: number) => void
  updateAccessToken: (access: string, accessExpiresSec?: number) => void
  setMe: (me: User | null) => void
  setPermissionProfile: (profile: PermissionProfile | null) => void
  clear: () => void
}

const STORE_KEY = 'cloudpsi:auth'

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: '',
      refreshToken: '',
      accessTokenExpires: 0,
      me: null,
      permissionProfile: null,
      isHydrated: false,
      setTokens: (accessToken, refreshToken, accessExpiresSec) =>
        set({
          accessToken,
          refreshToken,
          accessTokenExpires: expireEpoch(accessExpiresSec),
        }),
      updateAccessToken: (accessToken, accessExpiresSec) =>
        set({
          accessToken,
          accessTokenExpires: expireEpoch(accessExpiresSec),
        }),
      setMe: (me) => set({ me }),
      setPermissionProfile: (permissionProfile) => set({ permissionProfile }),
      clear: () =>
        set({
          accessToken: '',
          refreshToken: '',
          accessTokenExpires: 0,
          me: null,
          permissionProfile: null,
        }),
    }),
    {
      name: STORE_KEY,
      partialize: (s) => ({
        accessToken: s.accessToken,
        refreshToken: s.refreshToken,
        accessTokenExpires: s.accessTokenExpires,
      }),
      onRehydrateStorage: () => (state) => {
        if (state) state.isHydrated = true
      },
    },
  ),
)

/** 非 React 环境访问 store（拦截器中使用）。 */
export const getAuthStore = useAuthStore

function expireEpoch(remainingSec: number | undefined): number {
  if (!remainingSec || remainingSec <= 0) return 0
  return Date.now() + remainingSec * 1000
}

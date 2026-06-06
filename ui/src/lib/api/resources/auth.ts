import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'
import type { AxiosRequestConfig } from 'axios'
import type {
  AdminConsoleSettings,
  AuthOptions,
  AuthTokens,
  LoginPayload,
  RefreshedAccess,
  RegisterPayload,
  User,
} from '@/types/api'

function buildConfig(signal: AbortSignal | undefined, params?: Record<string, unknown>): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  if (params) cfg.params = params
  return cfg
}

export const authApi = {
  options: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<AuthOptions>>('/auth/options', buildConfig(signal))
    return unwrap(res.data)
  },
  login: async (payload: LoginPayload) => {
    const res = await api.post<Envelope<AuthTokens>>('/auth/login', payload)
    return unwrap(res.data)
  },
  onepasskeyLogin: async () => {
    const res = await api.post<Envelope<AuthTokens>>('/auth/onepasskey/login')
    return unwrap(res.data)
  },
  register: async (payload: RegisterPayload) => {
    const res = await api.post<Envelope<AuthTokens>>('/auth/register', payload)
    return unwrap(res.data)
  },
  refresh: async (refreshToken: string) => {
    const res = await api.post<Envelope<RefreshedAccess>>('/auth/refresh', {
      refresh_token: refreshToken,
    })
    return unwrap(res.data)
  },
  me: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<User>>('/me', buildConfig(signal, { _ts: Date.now() }))
    return unwrap(res.data)
  },
  adminConsole: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<AdminConsoleSettings>>('/admin-console', buildConfig(signal))
    return unwrap(res.data)
  },
}

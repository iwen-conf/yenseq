import axios, { type AxiosError, AxiosHeaders, type AxiosRequestConfig, type InternalAxiosRequestConfig } from 'axios'
import { getAuthStore } from '@/lib/stores/auth-store'
import { ensureIdempotencyKey } from './idempotency'
import type { Envelope, EnvelopeError } from './envelope'

type RetriableConfig = InternalAxiosRequestConfig & { _retry?: boolean; _purchaseNetworkRetry?: boolean }

const API_BASE_URL = (import.meta.env['VITE_API_BASE_URL'] as string | undefined) || '/api/v1'

export const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 20_000,
  headers: {
    Accept: 'application/json',
  },
})

api.interceptors.request.use((config) => {
  const mutable = config as InternalAxiosRequestConfig
  const headers = AxiosHeaders.from(mutable.headers ?? {})
  const token = getAuthStore.getState().accessToken
  if (token && !headers.get('Authorization')) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  mutable.headers = headers
  ensureIdempotencyKey(mutable)
  return mutable
})

let refreshInflight: Promise<string> | null = null

api.interceptors.response.use(
  (res) => res,
  async (error: AxiosError<Envelope<unknown>>) => {
    const status = error.response?.status
    const original = error.config as RetriableConfig | undefined
    if (
      !error.response &&
      original &&
      !original._purchaseNetworkRetry &&
      ['ERR_NETWORK', 'ECONNABORTED', 'ETIMEDOUT'].includes(error.code ?? '') &&
      original.method?.toLowerCase() === 'post' &&
      /\/purchase-inbounds(?:\/[^/?]+\/(?:submit|approve|cancel))?$/.test(original.url ?? '') &&
      original.headers.get('Idempotency-Key')
    ) {
      original._purchaseNetworkRetry = true
      return api(original)
    }
    if (status !== 401 || !original || original._retry) {
      return Promise.reject(error)
    }
    const url = original.url ?? ''
    if (/\/auth\/(login|register|refresh|logout|options|oidc|onepasskey)/.test(url)) {
      return Promise.reject(error)
    }
    const store = getAuthStore.getState()
    if (!store.refreshToken) {
      store.clear()
      return Promise.reject(error)
    }
    original._retry = true
    try {
      refreshInflight ??= refreshAccessToken(store.refreshToken)
      const newToken = await refreshInflight
      const headers = AxiosHeaders.from(original.headers ?? {})
      headers.set('Authorization', `Bearer ${newToken}`)
      original.headers = headers
      return api(original)
    } catch (e) {
      getAuthStore.getState().clear()
      return Promise.reject(e)
    } finally {
      refreshInflight = null
    }
  },
)

async function refreshAccessToken(refreshToken: string): Promise<string> {
  const res = await axios.post<Envelope<{ access_token: string; access_token_expires?: number }>>(
    `${API_BASE_URL}/auth/refresh`,
    { refresh_token: refreshToken },
    { timeout: 15_000 },
  )
  const data = res.data?.data
  if (!data?.access_token) throw new Error('NO_ACCESS_TOKEN')
  getAuthStore.getState().updateAccessToken(data.access_token, data.access_token_expires)
  return data.access_token
}

/** 从 axios 抛出的错误里拎出后端的 envelope.error。 */
export function extractEnvelopeError(err: unknown): EnvelopeError | null {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as Partial<Envelope<unknown>> | undefined
    return data?.error ?? null
  }
  return null
}

/** 根据环境计算绝对 URL（用于需要整页跳转的链接，例如 OIDC 启动）。 */
export function buildApiURL(path: string, params?: Record<string, string | undefined>): string {
  const query = new URLSearchParams()
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      if (v !== undefined && v !== null && v !== '') query.set(k, v)
    }
  }
  const qs = query.toString()
  const sep = path.startsWith('/') ? '' : '/'
  const base = api.defaults.baseURL ?? API_BASE_URL
  const absolute = `${base}${sep}${path}`
  return qs ? `${absolute}?${qs}` : absolute
}

export type { AxiosRequestConfig }

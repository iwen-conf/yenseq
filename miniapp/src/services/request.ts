import Taro from '@tarojs/taro'
import config from '@/config/index'
import * as storage from '@/utils/storage'
import { createIdempotencyKey, shouldAttach } from '@/utils/idempotency'
import { getActiveRole, clearActiveRole } from '@/utils/session-role'

let refreshInflight: Promise<any> | null = null

export function buildURL(apiPath: string) {
  if (/^https?:\/\//.test(apiPath)) return apiPath
  const base = config.apiBaseURL.replace(/\/$/, '')
  const suffix = String(apiPath || '').replace(/^\//, '')
  return base + '/' + suffix
}

function taroRequest(options: any) {
  return new Promise<any>((resolve, reject) => {
    Taro.request({ timeout: config.requestTimeout, ...options, success: resolve, fail: reject })
  })
}

export async function request(options: any) {
  const method = String(options.method || 'GET').toUpperCase()
  const header: Record<string, any> = {
    Accept: 'application/json',
    ...(method === 'GET' ? {} : { 'Content-Type': 'application/json' }),
    ...(options.headers || {}),
  }
  const tokens = storage.getTokens()
  if (!options.skipAuth && tokens.accessToken && !header.Authorization) header.Authorization = 'Bearer ' + tokens.accessToken
  const activeRole = getActiveRole()
  if (!options.skipAuth && activeRole && !header['X-CloudPSI-Role']) header['X-CloudPSI-Role'] = activeRole
  if (shouldAttach(method) && !header['Idempotency-Key']) header['Idempotency-Key'] = createIdempotencyKey()

  const res = await taroRequest({ url: buildURL(options.url), method, data: options.data, header })
  return handleResponse(res, options)
}

async function handleResponse(res: any, originalOptions: any) {
  const status = res.statusCode
  const body = res.data || {}
  if (status === 401 && !originalOptions.skipAuth && !originalOptions._retry) {
    try {
      await refreshAccessToken()
      return request({ ...originalOptions, _retry: true })
    } catch (err) {
      storage.clearSession()
      throw err
    }
  }
  if (status === 403 && !originalOptions.skipAuth && !originalOptions._retryRole && isRoleUnavailable(body)) {
    clearActiveRole()
    return request({ ...originalOptions, _retryRole: true })
  }
  if (status < 200 || status >= 300 || body.success === false || body.error) throw normalizeError(status, body)
  return body.data !== undefined ? body.data : body
}

function isRoleUnavailable(body: any) {
  return body?.error?.code === 'ROLE_NOT_AVAILABLE' || body?.code === 'ROLE_NOT_AVAILABLE'
}

function normalizeError(status: number, body: any) {
  const error = body?.error || null
  const err: any = new Error(error?.message || body?.message || 'HTTP ' + status)
  err.statusCode = status
  err.code = error?.code || body?.code
  err.detail = error || body
  return err
}

export function extractMessage(err: any, fallback = '请求失败，请稍后重试') {
  if (!err) return fallback
  if (/timeout|network/i.test(err.message || '')) return '网络不稳定，请检查后重试'
  return err.message || err.detail?.message || fallback
}

export function refreshAccessToken() {
  if (refreshInflight) return refreshInflight
  const { refreshToken } = storage.getTokens()
  if (!refreshToken) return Promise.reject(new Error('NO_REFRESH_TOKEN'))
  refreshInflight = taroRequest({
    url: buildURL('/auth/refresh'),
    method: 'POST',
    data: { refresh_token: refreshToken },
    header: { Accept: 'application/json', 'Content-Type': 'application/json' },
  }).then((res) => {
    const body = res.data || {}
    if (res.statusCode < 200 || res.statusCode >= 300 || body.success === false || body.error) throw normalizeError(res.statusCode, body)
    if (!body.data?.access_token) throw new Error('NO_ACCESS_TOKEN')
    storage.updateAccessToken(body.data.access_token, body.data.access_token_expires)
    return body.data.access_token
  }).finally(() => { refreshInflight = null })
  return refreshInflight
}

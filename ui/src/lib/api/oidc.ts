import { api, buildApiURL } from './client'
import { unwrap, type Envelope } from './envelope'
import type { OIDCCallbackFragment } from '@/types/api'

/**
 * 整页跳转到后端 `/auth/oidc/start`，由后端发起 OIDC 授权。
 * 成功后后端会 302 回到 `<front>/auth/oidc/callback#...`。
 */
export function startOIDCLogin(redirectPath: string = window.location.pathname + window.location.search): void {
  const url = buildApiURL('/auth/oidc/start', { redirect: redirectPath })
  window.location.href = url
}

export async function startOIDCBinding(redirectPath = '/settings?oidc_bind=success'): Promise<void> {
  const res = await api.post<Envelope<{ auth_url: string }>>('/auth/oidc/bind/start', null, {
    params: { redirect: redirectPath },
  })
  const data = unwrap(res.data)
  window.location.href = data.auth_url
}

/**
 * 解析 `location.hash`，提取 OIDC 回调参数。
 * 支持正常字段与 `errorMessage`。
 */
export function consumeOIDCCallback(hash: string): OIDCCallbackFragment {
  const raw = hash.startsWith('#') ? hash.slice(1) : hash
  const params = new URLSearchParams(raw)
  const result: OIDCCallbackFragment = {}
  const access = params.get('accessToken')
  const refresh = params.get('refreshToken')
  const expires = params.get('expiresIn')
  const next = params.get('next')
  const errorMessage = params.get('errorMessage')
  const message = params.get('message')
  if (access) result.accessToken = access
  if (refresh) result.refreshToken = refresh
  if (expires) result.expiresIn = expires
  if (next) result.next = next
  if (errorMessage) result.errorMessage = errorMessage
  if (message) result.message = message
  return result
}

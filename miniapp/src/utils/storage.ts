import Taro from '@tarojs/taro'

export const keys = {
  tokens: 'cloudpsi:tokens',
  user: 'cloudpsi:user',
  scope: 'cloudpsi:scope',
  activeRole: 'cloudpsi:activeRole',
  orderDraft: 'cloudpsi:orderDraft',
}

export function get(key: string, fallback: any = null) {
  try {
    const value = Taro.getStorageSync(key)
    return value === '' || value === undefined ? fallback : value
  } catch {
    return fallback
  }
}

export function set(key: string, value: any) {
  Taro.setStorageSync(key, value)
}

export function remove(key: string) {
  Taro.removeStorageSync(key)
}

export function getTokens() {
  const tokens = get(keys.tokens, {}) || {}
  return {
    accessToken: tokens.access_token || tokens.accessToken || '',
    refreshToken: tokens.refresh_token || tokens.refreshToken || '',
    accessTokenExpires: tokens.access_token_expires || tokens.accessTokenExpires || 0,
    refreshTokenExpires: tokens.refresh_token_expires || tokens.refreshTokenExpires || 0,
  }
}

export function setTokens(payload: Record<string, any> = {}) {
  set(keys.tokens, {
    access_token: payload.access_token || payload.accessToken || '',
    refresh_token: payload.refresh_token || payload.refreshToken || '',
    access_token_expires: payload.access_token_expires || payload.accessTokenExpires || 0,
    refresh_token_expires: payload.refresh_token_expires || payload.refreshTokenExpires || 0,
  })
  if (payload.user) set(keys.user, payload.user)
}

export function updateAccessToken(accessToken: string, expires: any) {
  const current = get(keys.tokens, {}) || {}
  set(keys.tokens, {
    ...current,
    access_token: accessToken,
    access_token_expires: expires || 0,
  })
}

export function getUser() {
  return get(keys.user, null)
}

export function getScope() {
  return get(keys.scope, null)
}

export function clearSession() {
  remove(keys.tokens)
  remove(keys.user)
  remove(keys.scope)
  remove(keys.activeRole)
}

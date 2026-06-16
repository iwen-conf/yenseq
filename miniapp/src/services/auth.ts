import Taro from '@tarojs/taro'
import { request } from './request'
import * as storage from '@/utils/storage'
import { ensureActiveRole, clearActiveRole } from '@/utils/session-role'

function saveSession(payload: any) {
  clearActiveRole()
  storage.setTokens(payload)
  if (payload.user) storage.set(storage.keys.user, payload.user)
  return payload
}

export function getAuthOptions() { return request({ url: '/auth/options', skipAuth: true }) }
export function loginWithPassword(email: string, password: string) { return request({ url: '/auth/login', method: 'POST', skipAuth: true, data: { email, password } }).then(saveSession) }
export function loginWithWechat() { return requestWechatCode().then((code) => request({ url: '/auth/wechat/login', method: 'POST', skipAuth: true, data: { code } }).then(saveSession)) }
export function bindWechatOfficialAccount() { return requestWechatCode().then((code) => request({ url: '/auth/wechat/bind', method: 'POST', data: { code } }).then(saveSession)) }

function requestWechatCode() {
  return new Promise<string>((resolve, reject) => {
    Taro.login({ success: ({ code }) => code ? resolve(code) : reject(new Error('微信登录 code 为空')), fail: reject })
  })
}

export async function loadCurrentUser() {
  const [user, scope] = await Promise.all([request({ url: '/me' }), request({ url: '/me/scope' }).catch(() => null)])
  storage.set(storage.keys.user, user)
  if (scope) storage.set(storage.keys.scope, scope)
  const activeRole = ensureActiveRole(user, scope)
  return { user, scope, activeRole }
}

export function logout() { return request({ url: '/auth/logout', method: 'POST' }).catch(() => null).then(() => storage.clearSession()) }

const config = require('../config/index')

const keys = {
  accessToken: 'cloudpsi.access_token',
  refreshToken: 'cloudpsi.refresh_token',
  accessExpires: 'cloudpsi.access_token_expires',
  refreshExpires: 'cloudpsi.refresh_token_expires',
  user: 'cloudpsi.user',
  scope: 'cloudpsi.scope',
  apiBaseURL: 'cloudpsi.api_base_url',
  selectedTask: 'cloudpsi.selected_task',
  orderDraft: 'cloudpsi.order_request_draft',
  activeRole: 'cloudpsi.active_role',
}

function get(key, fallback = null) {
  try {
    const value = wx.getStorageSync(key)
    return value === '' || value === undefined ? fallback : value
  } catch (err) {
    return fallback
  }
}

function set(key, value) {
  wx.setStorageSync(key, value)
}

function remove(key) {
  wx.removeStorageSync(key)
}

function getTokens() {
  return {
    accessToken: get(keys.accessToken, ''),
    refreshToken: get(keys.refreshToken, ''),
  }
}

function setTokens(payload) {
  if (payload.access_token) set(keys.accessToken, payload.access_token)
  if (payload.refresh_token) set(keys.refreshToken, payload.refresh_token)
  if (payload.access_token_expires !== undefined) set(keys.accessExpires, payload.access_token_expires)
  if (payload.refresh_token_expires !== undefined) set(keys.refreshExpires, payload.refresh_token_expires)
  if (payload.user) set(keys.user, payload.user)
}

function updateAccessToken(accessToken, expires) {
  set(keys.accessToken, accessToken)
  if (expires !== undefined) set(keys.accessExpires, expires)
}

function clearSession() {
  remove(keys.accessToken)
  remove(keys.refreshToken)
  remove(keys.accessExpires)
  remove(keys.refreshExpires)
  remove(keys.user)
  remove(keys.scope)
  remove(keys.activeRole)
}

function hasAccessToken() {
  return Boolean(get(keys.accessToken, ''))
}

function getApiBaseURL() {
  return get(keys.apiBaseURL, config.apiBaseURL)
}

function setApiBaseURL(value) {
  set(keys.apiBaseURL, value || config.apiBaseURL)
}

module.exports = {
  keys,
  get,
  set,
  remove,
  getTokens,
  setTokens,
  updateAccessToken,
  clearSession,
  hasAccessToken,
  getApiBaseURL,
  setApiBaseURL,
}

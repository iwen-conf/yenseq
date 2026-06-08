const config = require('../config/index')
const storage = require('../utils/storage')
const sessionRole = require('../utils/session-role')
const { createIdempotencyKey, shouldAttach } = require('../utils/idempotency')

let refreshInflight = null

function buildURL(path) {
  if (/^https?:\/\//.test(path)) return path
  const base = (storage.getApiBaseURL() || config.apiBaseURL).replace(/\/$/, '')
  const suffix = String(path || '').replace(/^\//, '')
  return `${base}/${suffix}`
}

function wxRequest(options) {
  return new Promise((resolve, reject) => {
    wx.request({
      timeout: config.requestTimeout,
      ...options,
      success: resolve,
      fail: reject,
    })
  })
}

function request(options) {
  const method = String(options.method || 'GET').toUpperCase()
  const headers = {
    Accept: 'application/json',
    ...(options.headers || {}),
  }
  const tokens = storage.getTokens()
  if (!options.skipAuth && tokens.accessToken && !headers.Authorization) {
    headers.Authorization = `Bearer ${tokens.accessToken}`
  }
  if (!options.skipAuth && tokens.accessToken && !headers['X-CloudPSI-Role']) {
    const activeRole = sessionRole.getStoredActiveRole()
    if (activeRole) headers['X-CloudPSI-Role'] = activeRole
  }
  if (shouldAttach(method) && !headers['Idempotency-Key']) {
    headers['Idempotency-Key'] = createIdempotencyKey()
  }

  return wxRequest({
    url: buildURL(options.url),
    method,
    data: options.data,
    header: headers,
  }).then((res) => handleResponse(res, options))
}

function handleResponse(res, originalOptions) {
  const status = res.statusCode
  const body = res.data || {}
  if (status === 401 && !originalOptions.skipAuth && !originalOptions._retry) {
    return refreshAccessToken()
      .then(() => request({ ...originalOptions, _retry: true }))
      .catch((err) => {
        storage.clearSession()
        throw err
      })
  }
  if (status === 403 && !originalOptions.skipAuth && !originalOptions._retryRole && isRoleUnavailable(body)) {
    sessionRole.clearActiveRole()
    return request({ ...originalOptions, _retryRole: true })
  }
  if (status < 200 || status >= 300 || body.success === false || body.error) {
    throw normalizeError(status, body)
  }
  return body.data !== undefined ? body.data : body
}

function isRoleUnavailable(body) {
  return body?.error?.code === 'ROLE_NOT_AVAILABLE' || body?.code === 'ROLE_NOT_AVAILABLE'
}

function normalizeError(status, body) {
  const error = body && body.error ? body.error : null
  const err = new Error(error?.message || body?.message || `HTTP ${status}`)
  err.statusCode = status
  err.code = error?.code || body?.code
  err.detail = error || body
  return err
}

function refreshAccessToken() {
  if (refreshInflight) return refreshInflight
  const { refreshToken } = storage.getTokens()
  if (!refreshToken) {
    return Promise.reject(new Error('NO_REFRESH_TOKEN'))
  }
  refreshInflight = wxRequest({
    url: buildURL('/auth/refresh'),
    method: 'POST',
    data: { refresh_token: refreshToken },
    header: { Accept: 'application/json' },
  })
    .then((res) => {
      const data = handleRefreshResponse(res)
      storage.updateAccessToken(data.access_token, data.access_token_expires)
      return data.access_token
    })
    .finally(() => {
      refreshInflight = null
    })
  return refreshInflight
}

function handleRefreshResponse(res) {
  const status = res.statusCode
  const body = res.data || {}
  if (status < 200 || status >= 300 || body.success === false || body.error) {
    throw normalizeError(status, body)
  }
  if (!body.data?.access_token) {
    throw new Error('NO_ACCESS_TOKEN')
  }
  return body.data
}

function extractMessage(err, fallback = '请求失败，请稍后重试') {
  return err?.message || err?.detail?.message || fallback
}

module.exports = {
  request,
  extractMessage,
  refreshAccessToken,
}

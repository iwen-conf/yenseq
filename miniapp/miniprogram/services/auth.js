const { request } = require('./request')
const storage = require('../utils/storage')
const sessionRole = require('../utils/session-role')

function saveSession(payload) {
  sessionRole.clearActiveRole()
  storage.setTokens(payload)
  if (payload.user) storage.set(storage.keys.user, payload.user)
  return payload
}

function loginWithPassword(email, password) {
  return request({
    url: '/auth/login',
    method: 'POST',
    skipAuth: true,
    data: { email, password },
  }).then(saveSession)
}

function loginWithWechat() {
  return new Promise((resolve, reject) => {
    wx.login({
      success: ({ code }) => {
        if (!code) {
          reject(new Error('微信登录 code 为空'))
          return
        }
        request({
          url: '/auth/wechat/login',
          method: 'POST',
          skipAuth: true,
          data: { code },
        }).then((payload) => resolve(saveSession(payload))).catch(reject)
      },
      fail: reject,
    })
  })
}

function loadCurrentUser() {
  return Promise.all([
    request({ url: '/me' }),
    request({ url: '/me/scope' }).catch(() => null),
  ]).then(([user, scope]) => {
    storage.set(storage.keys.user, user)
    if (scope) storage.set(storage.keys.scope, scope)
    const activeRole = sessionRole.ensureActiveRole(user, scope)
    return { user, scope, activeRole }
  })
}

function logout() {
  return request({ url: '/auth/logout', method: 'POST' })
    .catch(() => null)
    .then(() => storage.clearSession())
}

module.exports = {
  loginWithPassword,
  loginWithWechat,
  loadCurrentUser,
  logout,
}

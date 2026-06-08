const auth = require('../../../services/auth')
const storage = require('../../../utils/storage')
const sessionRole = require('../../../utils/session-role')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    email: '',
    password: '',
    apiBaseURL: '',
    logoURL: '',
    logoFailed: false,
    submitting: false,
  },

  onLoad() {
    const apiBaseURL = storage.getApiBaseURL()
    this.setData({
      apiBaseURL,
      logoURL: buildLogoURL(apiBaseURL),
      logoFailed: false,
    })
  },

  onEmailChange(event) {
    this.setData({ email: event.detail.value })
  },

  onPasswordChange(event) {
    this.setData({ password: event.detail.value })
  },

  onApiBaseChange(event) {
    const apiBaseURL = event.detail.value
    this.setData({
      apiBaseURL,
      logoURL: buildLogoURL(apiBaseURL),
      logoFailed: false,
    })
  },

  onSaveEndpoint() {
    storage.setApiBaseURL(this.data.apiBaseURL)
    this.setData({
      logoURL: buildLogoURL(storage.getApiBaseURL()),
      logoFailed: false,
    })
    wx.showToast({ title: '已保存', icon: 'success' })
  },

  onLogoError() {
    this.setData({ logoFailed: true })
  },

  onPasswordLogin() {
    const email = this.data.email.trim()
    const password = this.data.password
    if (!email || !password) {
      wx.showToast({ title: '请输入账号密码', icon: 'none' })
      return
    }
    this.setData({ submitting: true })
    auth.loginWithPassword(email, password)
      .then(() => {
        const app = getApp()
        return app.refreshActor()
      })
      .then(routeAfterLogin)
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '登录失败'), icon: 'none' })
      })
      .finally(() => this.setData({ submitting: false }))
  },

  onWechatLogin() {
    this.setData({ submitting: true })
    auth.loginWithWechat()
      .then(() => getApp().refreshActor())
      .then(routeAfterLogin)
      .catch((err) => {
        wx.showToast({
          title: extractMessage(err, '微信登录桥接尚未可用'),
          icon: 'none',
        })
      })
      .finally(() => this.setData({ submitting: false }))
  },
})

function buildLogoURL(apiBaseURL) {
  const base = String(apiBaseURL || '').replace(/\/$/, '')
  if (!base) return ''
  return `${base}/branding/logo.png`
}

function routeAfterLogin(actor) {
  if (sessionRole.hasMultipleRoles(actor?.user, actor?.scope)) {
    return wx.reLaunch({ url: '/pages/auth/role-select/index' })
  }
  return wx.reLaunch({ url: '/pages/home/index' })
}

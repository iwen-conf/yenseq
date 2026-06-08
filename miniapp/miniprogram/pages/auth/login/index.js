const auth = require('../../../services/auth')
const storage = require('../../../utils/storage')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    email: '',
    password: '',
    apiBaseURL: '',
    submitting: false,
  },

  onLoad() {
    this.setData({ apiBaseURL: storage.getApiBaseURL() })
  },

  onEmailChange(event) {
    this.setData({ email: event.detail.value })
  },

  onPasswordChange(event) {
    this.setData({ password: event.detail.value })
  },

  onApiBaseChange(event) {
    this.setData({ apiBaseURL: event.detail.value })
  },

  onSaveEndpoint() {
    storage.setApiBaseURL(this.data.apiBaseURL)
    wx.showToast({ title: '已保存', icon: 'success' })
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
      .then(() => wx.reLaunch({ url: '/pages/home/index' }))
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '登录失败'), icon: 'none' })
      })
      .finally(() => this.setData({ submitting: false }))
  },

  onWechatLogin() {
    this.setData({ submitting: true })
    auth.loginWithWechat()
      .then(() => getApp().refreshActor())
      .then(() => wx.reLaunch({ url: '/pages/home/index' }))
      .catch((err) => {
        wx.showToast({
          title: extractMessage(err, '微信登录桥接尚未可用'),
          icon: 'none',
        })
      })
      .finally(() => this.setData({ submitting: false }))
  },
})

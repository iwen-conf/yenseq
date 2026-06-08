const storage = require('../../../utils/storage')
const sessionRole = require('../../../utils/session-role')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    loading: false,
    fromHome: false,
    user: null,
    activeRole: '',
    options: [],
  },

  onLoad(query) {
    this.setData({ fromHome: query?.from === 'home' })
  },

  onShow() {
    if (!storage.hasAccessToken()) {
      wx.reLaunch({ url: '/pages/auth/login/index' })
      return
    }
    this.refresh()
  },

  refresh() {
    this.setData({ loading: true })
    return getApp().refreshActor()
      .then((actor) => {
        const user = actor?.user || storage.get(storage.keys.user, null)
        const scope = actor?.scope || storage.get(storage.keys.scope, null)
        this.setData({
          user,
          activeRole: sessionRole.ensureActiveRole(user, scope),
          options: sessionRole.roleOptions(user, scope),
        })
      })
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '读取身份失败'), icon: 'none' })
      })
      .finally(() => this.setData({ loading: false }))
  },

  onSelect(event) {
    const role = event.currentTarget.dataset.role
    if (!role || role === this.data.activeRole) {
      wx.reLaunch({ url: '/pages/home/index' })
      return
    }
    sessionRole.setActiveRole(role)
    this.setData({ loading: true })
    getApp().refreshActor()
      .then((actor) => {
        if (actor?.activeRole !== role) {
          throw new Error('当前账号不可切换到该角色')
        }
        wx.reLaunch({ url: '/pages/home/index' })
      })
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '切换失败'), icon: 'none' })
        this.refresh()
      })
      .finally(() => this.setData({ loading: false }))
  },

  onHome() {
    wx.reLaunch({ url: '/pages/home/index' })
  },
})

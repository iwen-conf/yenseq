const { hasAccessToken } = require('./utils/storage')
const { loadCurrentUser } = require('./services/auth')
const { preloadSkylineView } = require('./utils/skyline')

App({
  globalData: {
    user: null,
    scope: null,
    activeRole: '',
    skyline: null,
  },

  onLaunch() {
    this.globalData.skyline = preloadSkylineView()
    if (hasAccessToken()) {
      this.refreshActor()
    }
  },

  refreshActor() {
    return loadCurrentUser()
      .then(({ user, scope, activeRole }) => {
        this.globalData.user = user
        this.globalData.scope = scope
        this.globalData.activeRole = activeRole
        return { user, scope, activeRole }
      })
      .catch(() => {
        this.globalData.user = null
        this.globalData.scope = null
        this.globalData.activeRole = ''
        return null
      })
  },
})

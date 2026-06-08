const { hasAccessToken } = require('./utils/storage')
const { loadCurrentUser } = require('./services/auth')
const { preloadSkylineView } = require('./utils/skyline')

App({
  globalData: {
    user: null,
    scope: null,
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
      .then(({ user, scope }) => {
        this.globalData.user = user
        this.globalData.scope = scope
        return { user, scope }
      })
      .catch(() => {
        this.globalData.user = null
        this.globalData.scope = null
        return null
      })
  },
})

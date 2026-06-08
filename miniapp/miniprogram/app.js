const { hasAccessToken } = require('./utils/storage')
const { loadCurrentUser } = require('./services/auth')

App({
  globalData: {
    user: null,
    scope: null,
  },

  onLaunch() {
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

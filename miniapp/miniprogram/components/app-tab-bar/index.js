const { visibleTabs, currentTab } = require('../../utils/role')
const storage = require('../../utils/storage')

Component({
  properties: {
    path: {
      type: String,
      value: '',
    },
  },

  data: {
    value: 'home',
    tabs: [],
  },

  lifetimes: {
    attached() {
      this.refresh()
    },
  },

  pageLifetimes: {
    show() {
      this.refresh()
    },
  },

  methods: {
    refresh() {
      const user = storage.get(storage.keys.user, null)
      const role = user?.role || ''
      const pages = getCurrentPages()
      const route = this.data.path || pages[pages.length - 1]?.route || '/pages/home/index'
      this.setData({
        tabs: visibleTabs(role),
        value: currentTab(route),
      })
    },

    onChange(event) {
      const value = event.detail.value
      if (value === this.data.value) return
      const target = this.data.tabs.find((item) => item.value === value)
      if (!target) return
      wx.redirectTo({ url: target.url })
    },
  },
})

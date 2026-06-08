Component({
  properties: {
    title: {
      type: String,
      value: 'CloudPSI',
    },
    back: {
      type: Boolean,
      value: false,
    },
  },

  methods: {
    onBack() {
      const pages = getCurrentPages()
      if (pages.length > 1) {
        wx.navigateBack()
        return
      }
      wx.reLaunch({ url: '/pages/home/index' })
    },
  },
})

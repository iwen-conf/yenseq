Page({
  data: {
    result: '',
    scanType: '',
  },

  onShow() {
    if (!this.data.result) this.onScan()
  },

  onScan() {
    wx.scanCode({
      success: (res) => {
        this.setData({
          result: res.result || '',
          scanType: res.scanType || '',
        })
      },
      fail: () => {
        if (!this.data.result) {
          wx.showToast({ title: '扫码已取消', icon: 'none' })
        }
      },
    })
  },

  onInventory() {
    if (!this.data.result) return
    wx.navigateTo({
      url: `/packages/inventory/index/index?keyword=${encodeURIComponent(this.data.result)}`,
    })
  },

  onOrderDraft() {
    if (!this.data.result) return
    wx.navigateTo({
      url: `/packages/order/draft/index?keyword=${encodeURIComponent(this.data.result)}`,
    })
  },

  onAsset() {
    wx.showToast({ title: '资产分包将在 M3 接入', icon: 'none' })
  },
})

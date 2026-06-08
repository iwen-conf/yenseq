const orders = require('../../../services/order-requests')
const { cents, dateTime } = require('../../../utils/format')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    loading: false,
    items: [],
  },

  onShow() {
    this.load()
  },

  load() {
    this.setData({ loading: true })
    return orders.list({ limit: 50 })
      .then((res) => this.setData({ items: (res.items || []).map(normalizeOrder) }))
      .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
      .finally(() => this.setData({ loading: false }))
  },

  onCreate() {
    wx.navigateTo({ url: '/packages/order/draft/index' })
  },

  onOpen(event) {
    const item = this.data.items[event.currentTarget.dataset.index]
    if (!item) return
    wx.navigateTo({ url: `/packages/order/detail/index?id=${item.id}` })
  },
})

function normalizeOrder(item) {
  return {
    id: item.id,
    title: item.no || item.id,
    note: `${dateTime(item.created_at)}  ¥${cents(item.total_amount_cents)}`,
    status: item.status,
  }
}

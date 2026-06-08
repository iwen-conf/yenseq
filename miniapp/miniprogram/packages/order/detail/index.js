const orders = require('../../../services/order-requests')
const { cents, dateTime, quantity } = require('../../../utils/format')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    id: '',
    order: null,
    items: [],
    submitting: false,
  },

  onLoad(query) {
    this.setData({ id: query.id || '' })
    this.load()
  },

  load() {
    if (!this.data.id) return Promise.resolve()
    return orders.get(this.data.id)
      .then((order) => this.setData({
        order: normalizeOrder(order),
        items: (order.items || []).map(normalizeItem),
      }))
      .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
  },

  onResubmit() {
    wx.showModal({
      title: '重新提交',
      content: '确认将该订货请求重新送审。',
      confirmColor: '#0f766e',
      success: (res) => {
        if (!res.confirm) return
        this.setData({ submitting: true })
        orders.resubmit(this.data.id)
          .then(() => this.load())
          .then(() => wx.showToast({ title: '已提交', icon: 'success' }))
          .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
          .finally(() => this.setData({ submitting: false }))
      },
    })
  },
})

function normalizeOrder(item) {
  return {
    id: item.id,
    no: item.no || item.id,
    status: item.status,
    storeId: item.store_id || '-',
    amount: cents(item.total_amount_cents),
    remark: item.remark || '-',
    createdAt: dateTime(item.created_at),
  }
}

function normalizeItem(item) {
  return {
    id: item.id,
    title: item.product_name || item.product_id || '商品',
    note: item.remark || '',
    qty: quantity(item.quantity),
    amount: cents((item.unit_price_cents || 0) * (item.quantity || 0)),
  }
}

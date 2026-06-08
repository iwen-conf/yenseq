const orders = require('../../../services/order-requests')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    storeId: '',
    productId: '',
    quantity: 1,
    unitPriceYuan: '',
    remark: '',
    lineRemark: '',
    submitting: false,
  },

  onStoreChange(event) {
    this.setData({ storeId: event.detail.value })
  },

  onProductChange(event) {
    this.setData({ productId: event.detail.value })
  },

  onQuantityChange(event) {
    this.setData({ quantity: Number(event.detail.value || 1) })
  },

  onPriceChange(event) {
    this.setData({ unitPriceYuan: event.detail.value })
  },

  onRemarkChange(event) {
    this.setData({ remark: event.detail.value })
  },

  onLineRemarkChange(event) {
    this.setData({ lineRemark: event.detail.value })
  },

  onSubmit() {
    const payload = buildPayload(this.data)
    if (!payload.store_id || !payload.items[0].product_id || payload.items[0].quantity <= 0) {
      wx.showToast({ title: '请填写门店、商品和数量', icon: 'none' })
      return
    }
    wx.showModal({
      title: '提交订货请求',
      content: `商品 ${payload.items[0].product_id}，数量 ${payload.items[0].quantity}`,
      confirmColor: '#0f766e',
      success: (res) => {
        if (!res.confirm) return
        this.setData({ submitting: true })
        orders.create(payload)
          .then((created) => {
            wx.showToast({ title: '已创建', icon: 'success' })
            wx.redirectTo({ url: `/packages/order/detail/index?id=${created.id}` })
          })
          .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
          .finally(() => this.setData({ submitting: false }))
      },
    })
  },
})

function buildPayload(data) {
  const price = Number(data.unitPriceYuan || 0)
  return {
    store_id: data.storeId.trim(),
    remark: data.remark.trim(),
    items: [
      {
        product_id: data.productId.trim(),
        quantity: Number(data.quantity || 0),
        unit_price_cents: Math.round(price * 100),
        remark: data.lineRemark.trim(),
      },
    ],
  }
}

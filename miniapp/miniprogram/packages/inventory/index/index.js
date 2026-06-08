const inventory = require('../../../services/inventory')
const { quantity } = require('../../../utils/format')
const { extractMessage } = require('../../../services/request')

Page({
  data: {
    keyword: '',
    loading: false,
    items: [],
  },

  onLoad(query) {
    if (query.keyword) {
      this.setData({ keyword: decodeURIComponent(query.keyword) })
    }
  },

  onShow() {
    this.load()
  },

  onKeywordChange(event) {
    this.setData({ keyword: event.detail.value })
  },

  onSearch() {
    this.load()
  },

  onScan() {
    wx.scanCode({
      success: (res) => {
        this.setData({ keyword: res.result || '' })
        this.load()
      },
    })
  },

  load() {
    this.setData({ loading: true })
    return inventory.listInventory({ keyword: this.data.keyword, limit: 50 })
      .then((res) => this.setData({ items: (res.items || []).map(normalizeItem) }))
      .catch((err) => wx.showToast({ title: extractMessage(err), icon: 'none' }))
      .finally(() => this.setData({ loading: false }))
  },
})

function normalizeItem(item) {
  return {
    id: item.id || `${item.warehouse_id || ''}-${item.product_id || item.sku_id || ''}`,
    title: item.product_name || item.sku_name || item.name || item.product_id || item.sku_id || '商品',
    note: item.warehouse_name || item.warehouse_id || '',
    qty: quantity(item.on_hand_qty || item.on_hand || item.quantity || item.qty || 0),
    unit: item.unit || '',
  }
}

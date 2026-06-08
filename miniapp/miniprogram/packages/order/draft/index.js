const orders = require('../../../services/order-requests')
const masterData = require('../../../services/master-data')
const { extractMessage } = require('../../../services/request')
const storage = require('../../../utils/storage')

Page({
  data: {
    loadingStores: false,
    storeOptions: [],
    storePickerVisible: false,
    storePickerValue: [],
    pickerKeys: { label: 'label', value: 'value' },
    storeId: '',
    selectedStoreName: '',
    productKeyword: '',
    productLoading: false,
    products: [],
    selectedProductId: '',
    selectedProduct: null,
    productId: '',
    quantity: 1,
    unitPriceYuan: '',
    remark: '',
    lineRemark: '',
    submitting: false,
  },

  onLoad() {
    this.searchTimer = null
    this.loadScope()
    this.loadProducts('')
  },

  onUnload() {
    if (this.searchTimer) clearTimeout(this.searchTimer)
  },

  loadScope() {
    const app = getApp()
    const cachedScope = app.globalData.scope || storage.get(storage.keys.scope, null)
    if (cachedScope) {
      this.applyScope(cachedScope)
      return Promise.resolve(cachedScope)
    }
    if (!app.refreshActor) return Promise.resolve(null)
    this.setData({ loadingStores: true })
    return app.refreshActor()
      .then((actor) => {
        const scope = actor && actor.scope ? actor.scope : null
        if (scope) this.applyScope(scope)
        return scope
      })
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '门店范围加载失败'), icon: 'none' })
        return null
      })
      .finally(() => this.setData({ loadingStores: false }))
  },

  applyScope(scope) {
    const storeOptions = normalizeStores(scope)
    const nextData = { storeOptions }
    if (!this.data.storeId && storeOptions.length === 1) {
      nextData.storeId = storeOptions[0].value
      nextData.selectedStoreName = storeOptions[0].label
      nextData.storePickerValue = [storeOptions[0].value]
    }
    this.setData(nextData)
  },

  onOpenStorePicker() {
    if (!this.data.storeOptions.length) {
      wx.showToast({ title: '当前账号没有可选门店', icon: 'none' })
      return
    }
    this.setData({
      storePickerVisible: true,
      storePickerValue: this.data.storeId ? [this.data.storeId] : [],
    })
  },

  onStoreConfirm(event) {
    const value = event.detail.value && event.detail.value[0]
    const label = event.detail.label && event.detail.label[0]
    if (!value) return
    this.setData({
      storeId: value,
      selectedStoreName: label || value,
      storePickerValue: [value],
      storePickerVisible: false,
    })
  },

  onStorePickerClose() {
    this.setData({ storePickerVisible: false })
  },

  onProductKeywordChange(event) {
    const value = event.detail.value || ''
    const nextData = { productKeyword: value }
    if (this.data.selectedProduct && value !== this.data.selectedProduct.label) {
      nextData.selectedProductId = ''
      nextData.selectedProduct = null
      nextData.productId = ''
    }
    this.setData(nextData)
    if (this.searchTimer) clearTimeout(this.searchTimer)
    this.searchTimer = setTimeout(() => this.loadProducts(value), 300)
  },

  onProductSearchSubmit(event) {
    this.loadProducts(event.detail.value || this.data.productKeyword)
  },

  onProductSearchAction() {
    this.loadProducts(this.data.productKeyword)
  },

  onProductSearchClear() {
    if (this.searchTimer) clearTimeout(this.searchTimer)
    this.setData({
      productKeyword: '',
      selectedProductId: '',
      selectedProduct: null,
      productId: '',
    })
    this.loadProducts('')
  },

  loadProducts(keyword) {
    this.setData({ productLoading: true })
    return masterData.listProducts({ keyword: String(keyword || '').trim(), limit: 20 })
      .then((res) => {
        this.setData({ products: (res.items || []).map(normalizeProduct) })
      })
      .catch((err) => wx.showToast({ title: extractMessage(err, '商品加载失败'), icon: 'none' }))
      .finally(() => this.setData({ productLoading: false }))
  },

  onSelectProduct(event) {
    const product = this.data.products[event.currentTarget.dataset.index]
    if (!product) return
    const nextData = {
      selectedProductId: product.id,
      selectedProduct: product,
      productId: product.id,
      productKeyword: product.label,
    }
    if (!this.data.unitPriceYuan && product.defaultPurchasePriceCents > 0) {
      nextData.unitPriceYuan = centsToYuan(product.defaultPurchasePriceCents)
    }
    this.setData(nextData)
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
      wx.showToast({ title: '请选择门店、商品并填写数量', icon: 'none' })
      return
    }
    wx.showModal({
      title: '提交订货请求',
      content: `${payload.items[0].product_name || payload.items[0].product_id}，数量 ${payload.items[0].quantity}`,
      confirmColor: '#0052d9',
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
  const product = data.selectedProduct || {}
  const line = {
    product_id: data.productId.trim(),
    product_code: product.skuCode || '',
    product_name: product.name || '',
    quantity: Number(data.quantity || 0),
    remark: data.lineRemark.trim(),
  }
  const priceText = String(data.unitPriceYuan || '').trim()
  if (priceText !== '') {
    line.unit_price_cents = Math.round(Number(priceText || 0) * 100)
  }
  return {
    store_id: data.storeId.trim(),
    remark: data.remark.trim(),
    items: [line],
  }
}

function normalizeStores(scope) {
  const stores = Array.isArray(scope?.stores) ? scope.stores : []
  if (stores.length) {
    return stores
      .map((item) => ({
        label: item.name || item.id,
        value: item.id,
      }))
      .filter((item) => item.value)
  }
  return (scope?.store_ids || [])
    .map((id) => ({ label: id, value: id }))
    .filter((item) => item.value)
}

function normalizeProduct(item) {
  const sku = item.sku_code || item.barcode || ''
  const unit = item.unit_name || ''
  const price = item.default_purchase_price_cents || 0
  return {
    id: item.id,
    name: item.name || item.id,
    skuCode: sku,
    label: item.name || item.id,
    subtitle: [sku, unit, price > 0 ? `默认采购价 ¥${centsToYuan(price)}` : '']
      .filter(Boolean)
      .join(' · '),
    defaultPurchasePriceCents: price,
  }
}

function centsToYuan(value) {
  return (Number(value || 0) / 100).toFixed(2)
}

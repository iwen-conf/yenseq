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
    lines: [],
    lineCount: 0,
    totalQuantityText: '0',
    totalAmountYuan: '0.00',
    draftRestored: false,
    submitting: false,
  },

  onLoad(query = {}) {
    this.searchTimer = null
    this.loadDraft()
    const scannedKeyword = query.keyword ? decodeURIComponent(query.keyword) : ''
    if (scannedKeyword) {
      this.setData({ productKeyword: scannedKeyword })
    }
    this.loadScope()
    this.loadProducts(scannedKeyword || this.data.productKeyword || '')
  },

  onUnload() {
    if (this.searchTimer) clearTimeout(this.searchTimer)
  },

  loadDraft() {
    const draft = storage.get(storage.keys.orderDraft, null)
    if (!draft || typeof draft !== 'object') return
    const lines = Array.isArray(draft.lines) ? draft.lines.map(normalizeDraftLine).filter(Boolean) : []
    this.setData({
      storeId: draft.storeId || '',
      selectedStoreName: draft.selectedStoreName || '',
      storePickerValue: draft.storeId ? [draft.storeId] : [],
      remark: draft.remark || '',
      lines,
      draftRestored: Boolean(draft.remark || lines.length),
      ...buildTotals(lines),
    })
  },

  saveDraft() {
    storage.set(storage.keys.orderDraft, {
      storeId: this.data.storeId,
      selectedStoreName: this.data.selectedStoreName,
      remark: this.data.remark,
      lines: this.data.lines,
      updatedAt: Date.now(),
    })
  },

  clearDraftStorage() {
    storage.remove(storage.keys.orderDraft)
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
    if (this.data.storeId && !this.data.selectedStoreName) {
      const selected = storeOptions.find((item) => item.value === this.data.storeId)
      if (selected) nextData.selectedStoreName = selected.label
    }
    this.setData(nextData, () => this.saveDraft())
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
    }, () => this.saveDraft())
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

  onScanProduct() {
    wx.scanCode({
      success: (res) => {
        const keyword = res.result || ''
        if (!keyword) return
        this.setData({
          productKeyword: keyword,
          selectedProductId: '',
          selectedProduct: null,
          productId: '',
        })
        this.loadProducts(keyword).then((products) => {
          const exact = findExactProduct(products, keyword)
          if (exact) {
            this.applySelectedProduct(exact)
            wx.showToast({ title: '已匹配商品', icon: 'success' })
          }
        })
      },
    })
  },

  loadProducts(keyword) {
    this.setData({ productLoading: true })
    return masterData.listProducts({ keyword: String(keyword || '').trim(), limit: 20 })
      .then((res) => {
        const products = (res.items || []).map(normalizeProduct)
        this.setData({ products })
        return products
      })
      .catch((err) => {
        wx.showToast({ title: extractMessage(err, '商品加载失败'), icon: 'none' })
        return []
      })
      .finally(() => this.setData({ productLoading: false }))
  },

  onSelectProduct(event) {
    const product = this.data.products[event.currentTarget.dataset.index]
    if (!product) return
    this.applySelectedProduct(product)
  },

  applySelectedProduct(product) {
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
    this.setData({ remark: event.detail.value }, () => this.saveDraft())
  },

  onLineRemarkChange(event) {
    this.setData({ lineRemark: event.detail.value })
  },

  onAddLine() {
    const line = buildLine(this.data)
    if (!line) {
      wx.showToast({ title: '请选择商品并填写数量', icon: 'none' })
      return
    }
    if (line.quantity <= 0) {
      wx.showToast({ title: '数量必须大于 0', icon: 'none' })
      return
    }
    if (line.unitPriceCents !== null && line.unitPriceCents < 0) {
      wx.showToast({ title: '单价不能小于 0', icon: 'none' })
      return
    }
    const lines = [...this.data.lines, line]
    this.setData({
      lines,
      selectedProductId: '',
      selectedProduct: null,
      productId: '',
      productKeyword: '',
      quantity: 1,
      unitPriceYuan: '',
      lineRemark: '',
      ...buildTotals(lines),
    }, () => {
      this.saveDraft()
      this.loadProducts('')
    })
  },

  onRemoveLine(event) {
    const index = Number(event.currentTarget.dataset.index)
    const lines = this.data.lines.filter((_, idx) => idx !== index)
    this.setData({
      lines,
      ...buildTotals(lines),
    }, () => this.saveDraft())
  },

  onResetDraft() {
    wx.showModal({
      title: '清空草稿',
      content: '将清空门店、备注和已添加的商品明细。',
      confirmColor: '#d54941',
      success: (res) => {
        if (!res.confirm) return
        this.clearDraftStorage()
        this.setData({
          storeId: '',
          selectedStoreName: '',
          storePickerValue: [],
          remark: '',
          lines: [],
          lineCount: 0,
          totalQuantityText: '0',
          totalAmountYuan: '0.00',
          draftRestored: false,
        })
      },
    })
  },

  onSubmit() {
    const payload = buildPayload(this.data)
    if (!payload.store_id || payload.items.length === 0) {
      wx.showToast({ title: '请选择门店并添加商品明细', icon: 'none' })
      return
    }
    wx.showModal({
      title: '提交订货请求',
      content: `${payload.items.length} 个商品，合计 ¥${this.data.totalAmountYuan}`,
      confirmColor: '#0052d9',
      success: (res) => {
        if (!res.confirm) return
        this.setData({ submitting: true })
        orders.create(payload)
          .then((created) => {
            this.clearDraftStorage()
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
  return {
    store_id: data.storeId.trim(),
    remark: data.remark.trim(),
    items: data.lines.map((item) => {
      const line = {
        product_id: item.productId,
        product_code: item.productCode || '',
        product_name: item.productName || '',
        quantity: Number(item.quantity || 0),
        remark: item.remark || '',
      }
      if (item.unitPriceCents !== null && item.unitPriceCents !== undefined) {
        line.unit_price_cents = item.unitPriceCents
      }
      return line
    }),
  }
}

function buildLine(data) {
  const product = data.selectedProduct
  const quantity = Number(data.quantity || 0)
  if (!product || !product.id) return null
  const unitPriceCents = parsePriceCents(data.unitPriceYuan)
  const displayUnitPriceCents = unitPriceCents === null ? product.defaultPurchasePriceCents : unitPriceCents
  const amountCents = Math.round(quantity * Number(displayUnitPriceCents || 0))
  return {
    id: `line_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
    productId: product.id,
    productCode: product.skuCode || '',
    barcode: product.barcode || '',
    productName: product.name || product.id,
    quantity,
    qtyText: formatQuantity(quantity),
    unitPriceCents,
    displayUnitPriceCents,
    priceText: unitPriceCents === null ? '默认价' : `¥${centsToYuan(unitPriceCents)}`,
    amountCents,
    amountYuan: centsToYuan(amountCents),
    remark: String(data.lineRemark || '').trim(),
  }
}

function buildTotals(lines) {
  const totalQuantity = lines.reduce((sum, item) => sum + Number(item.quantity || 0), 0)
  const totalAmount = lines.reduce((sum, item) => sum + Number(item.amountCents || 0), 0)
  return {
    lineCount: lines.length,
    totalQuantityText: formatQuantity(totalQuantity),
    totalAmountYuan: centsToYuan(totalAmount),
  }
}

function normalizeDraftLine(item) {
  if (!item || !item.productId) return null
  const quantity = Number(item.quantity || 0)
  const unitPriceCents = item.unitPriceCents === undefined ? null : item.unitPriceCents
  const displayUnitPriceCents = Number(item.displayUnitPriceCents || 0)
  const amountCents = Number.isFinite(Number(item.amountCents))
    ? Number(item.amountCents || 0)
    : Math.round(quantity * displayUnitPriceCents)
  return {
    id: item.id || `line_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
    productId: item.productId,
    productCode: item.productCode || '',
    barcode: item.barcode || '',
    productName: item.productName || item.productId,
    quantity,
    qtyText: formatQuantity(quantity),
    unitPriceCents,
    displayUnitPriceCents,
    priceText: item.priceText || (unitPriceCents === null ? '默认价' : `¥${centsToYuan(unitPriceCents)}`),
    amountCents,
    amountYuan: centsToYuan(amountCents),
    remark: item.remark || '',
  }
}

function parsePriceCents(value) {
  const text = String(value || '').trim()
  if (text === '') return null
  const amount = Number(text)
  if (!Number.isFinite(amount)) return -1
  return Math.round(amount * 100)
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
  const sku = item.sku_code || ''
  const barcode = item.barcode || ''
  const unit = item.unit_name || ''
  const price = item.default_purchase_price_cents || 0
  return {
    id: item.id,
    name: item.name || item.id,
    skuCode: sku,
    barcode,
    label: item.name || item.id,
    subtitle: [sku || barcode, unit, price > 0 ? `默认采购价 ¥${centsToYuan(price)}` : '']
      .filter(Boolean)
      .join(' · '),
    defaultPurchasePriceCents: price,
  }
}

function findExactProduct(products, keyword) {
  const text = String(keyword || '').trim().toLowerCase()
  if (!text) return null
  return products.find((item) => [item.id, item.skuCode, item.barcode, item.name]
    .some((value) => String(value || '').trim().toLowerCase() === text)) || null
}

function centsToYuan(value) {
  return (Number(value || 0) / 100).toFixed(2)
}

function formatQuantity(value) {
  const n = Number(value || 0)
  return Number.isInteger(n) ? String(n) : n.toFixed(2)
}

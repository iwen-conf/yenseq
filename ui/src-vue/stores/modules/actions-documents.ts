// @ts-nocheck
import {
  approvePurchaseInbound,
  approvePurchaseReturn,
  approveSalesOutbound,
  approveSalesReturn,
  approveStockAdjust,
  approveStockCount,
  cancelPurchaseInbound,
  cancelPurchaseReturn,
  cancelSalesOutbound,
  cancelSalesReturn,
  cancelStockAdjust,
  cancelStockCount,
  createPurchaseInbound,
  createPurchaseReturn,
  createSalesOutbound,
  createSalesReturn,
  createStockAdjust,
  createStockCount,
  exportInventorySummary,
  exportPurchaseInbound,
  exportStockMovementWorkbook,
  getInventory,
  getPurchaseInbound,
  getPurchaseReturn,
  getSalesOutbound,
  getSalesReturn,
  getStockAdjust,
  getStockCount,
  getStockMovements,
  listAuditLogs,
  listPurchaseInbounds,
  listPurchaseReturns,
  listSalesOutbounds,
  listSalesReturns,
  listStockAdjusts,
  listStockCounts,
  submitPurchaseInbound,
  submitPurchaseReturn,
  submitSalesOutbound,
  submitSalesReturn,
  submitStockAdjust,
  submitStockCount,
} from '../../../src/api'
import { buildReturnLineDrafts, emptyAdjustLine, emptyCountLine, emptyPricedLine } from '../../../src/workspace/helpers'
import { useShellStore } from '../shell'
import { useWorkspaceStore } from '../workspace'
import { finishPageTask, runPageTask } from './action-runner'

async function selectDetailedDocument(store, id, options) {
  const requestVersion = ++store[options.versionKey]
  store[options.selectedIdKey] = id
  if (!id) {
    store[options.selectedDocKey] = null
    return
  }
  const doc = await options.fetcher(id)
  if (requestVersion !== store[options.versionKey] || store[options.selectedIdKey] !== id) return
  store[options.selectedDocKey] = doc
}

async function loadDocumentCollection(store, options) {
  const items = await options.listFetcher()
  store[options.itemsKey] = items
  const currentId = store[options.selectedIdKey]
  const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
  const nextSummary = items.find((item) => item.id === nextId)
  if (nextSummary && store[options.selectedDocKey] && store[options.selectedDocKey].id === nextId) {
    store[options.selectedDocKey] = { ...store[options.selectedDocKey], status: nextSummary.status, no: nextSummary.no }
  }
  await options.select(store, nextId)
}

function addDraftLine(store, key, createLine) {
  store[key].push(createLine())
}

function removeDraftLine(store, key, index) {
  if (store[key].length === 1) return
  store[key].splice(index, 1)
}

function updateDraftLine(store, key, index, field, value) {
  const next = store[key].slice()
  if (!next[index]) return
  next[index] = { ...next[index], [field]: value }
  store[key] = next
}

async function runDocumentLifecycle(store, action, id, config) {
  const shell = useShellStore()
  const workspace = useWorkspaceStore()
  await runPageTask(store, config.errorMessage, async () => {
    const execute = config.execute[action]
    const scopes = config.scopes[action]
    const notice = config.notices[action]
    if (!execute || !scopes || !notice) return
    await execute(id)
    await config.reload(store, shell, workspace)
    finishPageTask(store, notice, scopes)
  })
}

const documentLifecycleConfigs = {
  purchaseReturn: {
    errorMessage: '暂时无法更新退货单状态',
    execute: {
      submit: submitPurchaseReturn,
      approve: approvePurchaseReturn,
      cancel: cancelPurchaseReturn,
    },
    notices: {
      submit: '采购退货单已提交审核',
      approve: '采购退货单已审核通过',
      cancel: '采购退货单已作废',
    },
    scopes: {
      submit: ['purchaseReturnDocs', 'dashboard', 'audit'],
      approve: ['purchaseReturnDocs', 'dashboard', 'audit', 'inventory', 'settlement'],
      cancel: ['purchaseReturnDocs', 'dashboard', 'audit', 'inventory', 'settlement'],
    },
    reload(store, shell, workspace) {
      return Promise.all([store.loadPurchaseReturnDocs(), shell.loadDashboardView(), store.loadInventoryView(), workspace.loadSettlementView(), store.loadAuditLogs()])
    },
  },
  salesReturn: {
    errorMessage: '暂时无法更新退货单状态',
    execute: {
      submit: submitSalesReturn,
      approve: approveSalesReturn,
      cancel: cancelSalesReturn,
    },
    notices: {
      submit: '销售退货单已提交审核',
      approve: '销售退货单已审核通过',
      cancel: '销售退货单已作废',
    },
    scopes: {
      submit: ['salesReturnDocs', 'dashboard', 'audit'],
      approve: ['salesReturnDocs', 'dashboard', 'audit', 'inventory', 'settlement'],
      cancel: ['salesReturnDocs', 'dashboard', 'audit', 'inventory', 'settlement'],
    },
    reload(store, shell, workspace) {
      return Promise.all([store.loadSalesReturnDocs(), shell.loadDashboardView(), store.loadInventoryView(), workspace.loadSettlementView(), store.loadAuditLogs()])
    },
  },
  sales: {
    errorMessage: '暂时无法更新销售单状态',
    execute: {
      submit: submitSalesOutbound,
      approve: approveSalesOutbound,
      cancel: cancelSalesOutbound,
    },
    notices: {
      submit: '销售单已提交审核',
      approve: '销售单已审核通过',
      cancel: '销售单已作废',
    },
    scopes: {
      submit: ['salesDocs', 'dashboard', 'audit'],
      approve: ['salesDocs', 'dashboard', 'audit', 'settlement'],
      cancel: ['salesDocs', 'dashboard', 'audit', 'settlement'],
    },
    reload(store, shell) {
      return Promise.all([store.loadSalesDocs(), shell.loadDashboardView()])
    },
  },
  count: {
    errorMessage: '暂时无法更新盘点单状态',
    execute: {
      submit: submitStockCount,
      approve: approveStockCount,
      cancel: cancelStockCount,
    },
    notices: {
      submit: '盘点单已提交审核',
      approve: '盘点单已审核通过',
      cancel: '盘点单已作废',
    },
    scopes: {
      submit: ['countDocs', 'dashboard', 'audit'],
      approve: ['countDocs', 'dashboard', 'audit', 'inventory'],
      cancel: ['countDocs', 'dashboard', 'audit', 'inventory'],
    },
    reload(store, shell) {
      return Promise.all([store.loadCountDocs(), shell.loadDashboardView(), store.loadInventoryView(), store.loadAuditLogs()])
    },
  },
  adjust: {
    errorMessage: '暂时无法更新调整单状态',
    execute: {
      submit: submitStockAdjust,
      approve: approveStockAdjust,
      cancel: cancelStockAdjust,
    },
    notices: {
      submit: '调整单已提交审核',
      approve: '调整单已审核通过',
      cancel: '调整单已作废',
    },
    scopes: {
      submit: ['adjustDocs', 'dashboard', 'audit'],
      approve: ['adjustDocs', 'dashboard', 'audit', 'inventory'],
      cancel: ['adjustDocs', 'dashboard', 'audit', 'inventory'],
    },
    reload(store, shell) {
      return Promise.all([store.loadAdjustDocs(), shell.loadDashboardView(), store.loadInventoryView(), store.loadAuditLogs()])
    },
  },
  purchase: {
    errorMessage: '暂时无法更新单据状态',
    execute: {
      submit: submitPurchaseInbound,
      approve: approvePurchaseInbound,
      cancel: cancelPurchaseInbound,
    },
    notices: {
      submit: '采购单已提交审核',
      approve: '采购单已审核通过',
      cancel: '采购单已作废',
    },
    scopes: {
      submit: ['purchaseDocs', 'dashboard', 'audit'],
      approve: ['purchaseDocs', 'dashboard', 'audit', 'settlement'],
      cancel: ['purchaseDocs', 'dashboard', 'audit', 'settlement'],
    },
    reload(store, shell) {
      return Promise.all([store.loadPurchaseDocs(), shell.loadDashboardView()])
    },
  },
}

export const documentActions = {
  async selectPurchase(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_purchaseSelectionVersion',
      selectedIdKey: 'selectedPurchaseId',
      selectedDocKey: 'selectedPurchase',
      fetcher: getPurchaseInbound,
    })
  },
  async loadPurchaseDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'purchaseDocs',
      selectedIdKey: 'selectedPurchaseId',
      selectedDocKey: 'selectedPurchase',
      listFetcher: listPurchaseInbounds,
      select: (store, id) => store.selectPurchase(id),
    })
  },
  async selectPurchaseReturn(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_purchaseReturnSelectionVersion',
      selectedIdKey: 'selectedPurchaseReturnId',
      selectedDocKey: 'selectedPurchaseReturn',
      fetcher: getPurchaseReturn,
    })
  },
  async selectPurchaseReturnSource(id) {
    await this.selectPurchase(id)
    const doc = this.selectedPurchase
    if (!doc || doc.id !== id) return
    this.purchaseReturnLines = buildReturnLineDrafts((doc.lines || []).map((line) => ({
      id: line.id,
      product_name: line.product_name,
      qty: line.qty,
    })))
  },
  async openPurchaseReturnFromPurchase(id) {
    if (!id) return
    await this.selectPurchaseReturnSource(id)
    const doc = this.selectedPurchase
    if (!doc || doc.id !== id) {
      this.pageError = '暂时无法读取当前采购单'
      return
    }
    const shell = useShellStore()
    shell.navigateToTab('purchaseReturns')
  },
  async loadPurchaseReturnDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'purchaseReturnDocs',
      selectedIdKey: 'selectedPurchaseReturnId',
      selectedDocKey: 'selectedPurchaseReturn',
      listFetcher: listPurchaseReturns,
      select: (store, id) => store.selectPurchaseReturn(id),
    })
  },
  async createPurchaseReturnDraft() {
    await runPageTask(this, '暂时无法创建退货单', async () => {
      const sourceDocId = this.selectedPurchaseId
      const lines = this.purchaseReturnLines
        .map((line) => ({ source_line_id: line.source_line_id, qty: Number(line.qty) }))
        .filter((line) => line.qty > 0)
      if (!sourceDocId || lines.length === 0) {
        this.pageError = '请先选择原单并填写退货数量'
        return
      }
      const doc = await createPurchaseReturn({
        source_doc_id: sourceDocId,
        remark: this.purchaseReturnRemark.trim(),
        lines,
      })
      this.purchaseReturnRemark = ''
      this.purchaseReturnLines = []
      this.selectedPurchaseReturnId = doc.id
      this.selectedPurchaseReturn = doc
      await this.loadPurchaseReturnDocs()
      finishPageTask(this, '采购退货单已创建', ['purchaseReturnDocs', 'dashboard', 'audit'])
    })
  },
  async takePurchaseReturnAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.purchaseReturn)
  },
  async selectSales(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_salesSelectionVersion',
      selectedIdKey: 'selectedSalesId',
      selectedDocKey: 'selectedSales',
      fetcher: getSalesOutbound,
    })
  },
  async loadSalesDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'salesDocs',
      selectedIdKey: 'selectedSalesId',
      selectedDocKey: 'selectedSales',
      listFetcher: listSalesOutbounds,
      select: (store, id) => store.selectSales(id),
    })
  },
  async selectSalesReturn(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_salesReturnSelectionVersion',
      selectedIdKey: 'selectedSalesReturnId',
      selectedDocKey: 'selectedSalesReturn',
      fetcher: getSalesReturn,
    })
  },
  async selectSalesReturnSource(id) {
    await this.selectSales(id)
    const doc = this.selectedSales
    if (!doc || doc.id !== id) return
    this.salesReturnLines = buildReturnLineDrafts((doc.lines || []).map((line) => ({
      id: line.id,
      product_name: line.product_name,
      qty: line.qty,
    })))
  },
  async openSalesReturnFromSales(id) {
    if (!id) return
    await this.selectSalesReturnSource(id)
    const doc = this.selectedSales
    if (!doc || doc.id !== id) {
      this.pageError = '暂时无法读取当前销售单'
      return
    }
    const shell = useShellStore()
    shell.navigateToTab('salesReturns')
  },
  async loadSalesReturnDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'salesReturnDocs',
      selectedIdKey: 'selectedSalesReturnId',
      selectedDocKey: 'selectedSalesReturn',
      listFetcher: listSalesReturns,
      select: (store, id) => store.selectSalesReturn(id),
    })
  },
  async createSalesReturnDraft() {
    await runPageTask(this, '暂时无法创建退货单', async () => {
      const sourceDocId = this.selectedSalesId
      const lines = this.salesReturnLines
        .map((line) => ({ source_line_id: line.source_line_id, qty: Number(line.qty) }))
        .filter((line) => line.qty > 0)
      if (!sourceDocId || lines.length === 0) {
        this.pageError = '请先选择原单并填写退货数量'
        return
      }
      const doc = await createSalesReturn({
        source_doc_id: sourceDocId,
        remark: this.salesReturnRemark.trim(),
        lines,
      })
      this.salesReturnRemark = ''
      this.salesReturnLines = []
      this.selectedSalesReturnId = doc.id
      this.selectedSalesReturn = doc
      await this.loadSalesReturnDocs()
      finishPageTask(this, '销售退货单已创建', ['salesReturnDocs', 'dashboard', 'audit'])
    })
  },
  async takeSalesReturnAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.salesReturn)
  },
  addSalesLine() {
    addDraftLine(this, 'salesLines', emptyPricedLine)
  },
  removeSalesLine(index) {
    removeDraftLine(this, 'salesLines', index)
  },
  updateSalesLine(index, key, value) {
    updateDraftLine(this, 'salesLines', index, key, value)
  },
  async createSalesDraft() {
    await runPageTask(this, '暂时无法创建销售出库单', async () => {
      const lines = this.salesLines
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: Math.round((Number(line.unit_price || '0') || 0) * 100),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createSalesOutbound({
        customer_name: this.salesCustomer.trim(),
        remark: this.salesRemark.trim(),
        lines,
      })
      this.salesCustomer = ''
      this.salesRemark = ''
      this.salesLines = [emptyPricedLine()]
      await this.loadSalesDocs()
      finishPageTask(this, '销售单已创建', ['salesDocs', 'dashboard', 'audit'])
    })
  },
  async takeSalesAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.sales)
  },
  async loadInventoryView() {
    const data = await getInventory()
    this.inventory = data.items
    this.movements = await getStockMovements()
  },
  async exportInventoryWorkbook() {
    await runPageTask(this, '暂时无法导出库存汇总', async () => {
      await exportInventorySummary()
    })
  },
  async exportMovementWorkbook() {
    await runPageTask(this, '暂时无法导出库存流水', async () => {
      await exportStockMovementWorkbook()
    })
  },
  async selectCount(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_countSelectionVersion',
      selectedIdKey: 'selectedCountId',
      selectedDocKey: 'selectedCount',
      fetcher: getStockCount,
    })
  },
  async loadCountDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'countDocs',
      selectedIdKey: 'selectedCountId',
      selectedDocKey: 'selectedCount',
      listFetcher: listStockCounts,
      select: (store, id) => store.selectCount(id),
    })
  },
  addCountLine() {
    addDraftLine(this, 'countLines', emptyCountLine)
  },
  removeCountLine(index) {
    removeDraftLine(this, 'countLines', index)
  },
  updateCountLine(index, key, value) {
    updateDraftLine(this, 'countLines', index, key, value)
  },
  async createCountDraft() {
    await runPageTask(this, '暂时无法创建盘点单', async () => {
      const lines = this.countLines
        .map((line) => ({
          product_name: line.product_name.trim(),
          count_qty: Number(line.count_qty),
        }))
        .filter((line) => line.product_name && line.count_qty >= 0)
      await createStockCount({ remark: this.countRemark.trim(), lines })
      this.countRemark = ''
      this.countLines = [emptyCountLine()]
      await this.loadCountDocs()
      finishPageTask(this, '盘点单已创建', ['countDocs', 'dashboard', 'audit'])
    })
  },
  async takeCountAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.count)
  },
  async selectAdjust(id) {
    await selectDetailedDocument(this, id, {
      versionKey: '_adjustSelectionVersion',
      selectedIdKey: 'selectedAdjustId',
      selectedDocKey: 'selectedAdjust',
      fetcher: getStockAdjust,
    })
  },
  async loadAdjustDocs() {
    await loadDocumentCollection(this, {
      itemsKey: 'adjustDocs',
      selectedIdKey: 'selectedAdjustId',
      selectedDocKey: 'selectedAdjust',
      listFetcher: listStockAdjusts,
      select: (store, id) => store.selectAdjust(id),
    })
  },
  addAdjustLine() {
    addDraftLine(this, 'adjustLines', emptyAdjustLine)
  },
  removeAdjustLine(index) {
    removeDraftLine(this, 'adjustLines', index)
  },
  updateAdjustLine(index, key, value) {
    updateDraftLine(this, 'adjustLines', index, key, value)
  },
  async createAdjustDraft() {
    await runPageTask(this, '暂时无法创建调整单', async () => {
      const lines = this.adjustLines
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty_delta: Number(line.qty_delta),
        }))
        .filter((line) => line.product_name && line.qty_delta !== 0)
      await createStockAdjust({
        reason: this.adjustReason.trim(),
        remark: this.adjustRemark.trim(),
        lines,
      })
      this.adjustReason = ''
      this.adjustRemark = ''
      this.adjustLines = [emptyAdjustLine()]
      await this.loadAdjustDocs()
      finishPageTask(this, '调整单已创建', ['adjustDocs', 'dashboard', 'audit'])
    })
  },
  async takeAdjustAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.adjust)
  },
  async loadAuditLogs() {
    this.auditLogs = await listAuditLogs()
  },
  addPurchaseLine() {
    addDraftLine(this, 'purchaseLines', emptyPricedLine)
  },
  removePurchaseLine(index) {
    removeDraftLine(this, 'purchaseLines', index)
  },
  updatePurchaseLine(index, key, value) {
    updateDraftLine(this, 'purchaseLines', index, key, value)
  },
  async createPurchaseDraft() {
    await runPageTask(this, '暂时无法创建采购入库单', async () => {
      const lines = this.purchaseLines
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: Math.round((Number(line.unit_price || '0') || 0) * 100),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createPurchaseInbound({
        supplier_name: this.purchaseSupplier.trim(),
        remark: this.purchaseRemark.trim(),
        lines,
      })
      this.purchaseSupplier = ''
      this.purchaseRemark = ''
      this.purchaseLines = [emptyPricedLine()]
      await this.loadPurchaseDocs()
      finishPageTask(this, '采购单已创建', ['purchaseDocs', 'dashboard', 'audit'])
    })
  },
  async takePurchaseAction(action, id) {
    await runDocumentLifecycle(this, action, id, documentLifecycleConfigs.purchase)
  },
  async exportPurchaseDetail(id) {
    await runPageTask(this, '暂时无法导出采购明细', async () => {
      await exportPurchaseInbound(id)
    })
  },
}

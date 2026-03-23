import { createSignal } from 'solid-js'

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
  getErrorMessage,
  getPurchaseInbound,
  getPurchaseReturn,
  getSalesOutbound,
  getSalesReturn,
  getStockAdjust,
  getStockCount,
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
  type PurchaseInbound,
  type PurchaseReturn,
  type SalesOutbound,
  type SalesReturn,
  type StockAdjust,
  type StockCount,
} from '../../api'
import { buildReturnLineDrafts, emptyAdjustLine, emptyCountLine, emptyPricedLine, moneyToCents } from '../helpers'
import type { AdjustLineDraft, CountLineDraft, PricedLineDraft, ReturnLineDraft } from '../types'

type UseDocumentsWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  setPageNotice?: (value: string) => void
  navigateToTab: (tab: 'purchase' | 'purchaseReturns' | 'sales' | 'salesReturns' | 'counts' | 'adjusts') => void
  onAfterInventorySync: () => Promise<void>
  onAfterAuditSync: () => Promise<void>
  onAfterSettlementSync: () => Promise<void>
}

function documentKindLabel(kind: 'purchase' | 'sales' | 'count' | 'adjust') {
  switch (kind) {
    case 'purchase':
      return '采购单'
    case 'sales':
      return '销售单'
    case 'count':
      return '盘点单'
    case 'adjust':
      return '调整单'
  }
}

function returnKindLabel(kind: 'purchase' | 'sales') {
  return kind === 'purchase' ? '采购退货单' : '销售退货单'
}

function actionNotice(action: 'submit' | 'approve' | 'cancel') {
  switch (action) {
    case 'submit':
      return '已提交审核'
    case 'approve':
      return '已审核通过'
    case 'cancel':
      return '已作废'
  }
}

export function useDocumentsWorkspace(options: UseDocumentsWorkspaceOptions) {
  const [purchaseDocs, setPurchaseDocs] = createSignal<PurchaseInbound[]>([])
  const [purchaseReturnDocs, setPurchaseReturnDocs] = createSignal<PurchaseReturn[]>([])
  const [salesDocs, setSalesDocs] = createSignal<SalesOutbound[]>([])
  const [salesReturnDocs, setSalesReturnDocs] = createSignal<SalesReturn[]>([])
  const [countDocs, setCountDocs] = createSignal<StockCount[]>([])
  const [adjustDocs, setAdjustDocs] = createSignal<StockAdjust[]>([])
  const [selectedPurchaseId, setSelectedPurchaseId] = createSignal('')
  const [selectedPurchaseReturnId, setSelectedPurchaseReturnId] = createSignal('')
  const [selectedSalesId, setSelectedSalesId] = createSignal('')
  const [selectedSalesReturnId, setSelectedSalesReturnId] = createSignal('')
  const [selectedCountId, setSelectedCountId] = createSignal('')
  const [selectedAdjustId, setSelectedAdjustId] = createSignal('')
  const [selectedPurchase, setSelectedPurchase] = createSignal<PurchaseInbound | null>(null)
  const [selectedPurchaseReturn, setSelectedPurchaseReturn] = createSignal<PurchaseReturn | null>(null)
  const [selectedSales, setSelectedSales] = createSignal<SalesOutbound | null>(null)
  const [selectedSalesReturn, setSelectedSalesReturn] = createSignal<SalesReturn | null>(null)
  const [selectedCount, setSelectedCount] = createSignal<StockCount | null>(null)
  const [selectedAdjust, setSelectedAdjust] = createSignal<StockAdjust | null>(null)

  const [purchaseSupplier, setPurchaseSupplier] = createSignal('')
  const [purchaseRemark, setPurchaseRemark] = createSignal('')
  const [purchaseLines, setPurchaseLines] = createSignal<PricedLineDraft[]>([emptyPricedLine()])
  const [purchaseReturnRemark, setPurchaseReturnRemark] = createSignal('')
  const [purchaseReturnLines, setPurchaseReturnLines] = createSignal<ReturnLineDraft[]>([])

  const [salesCustomer, setSalesCustomer] = createSignal('')
  const [salesRemark, setSalesRemark] = createSignal('')
  const [salesLines, setSalesLines] = createSignal<PricedLineDraft[]>([emptyPricedLine()])
  const [salesReturnRemark, setSalesReturnRemark] = createSignal('')
  const [salesReturnLines, setSalesReturnLines] = createSignal<ReturnLineDraft[]>([])

  const [countRemark, setCountRemark] = createSignal('')
  const [countLines, setCountLines] = createSignal<CountLineDraft[]>([emptyCountLine()])

  const [adjustReason, setAdjustReason] = createSignal('')
  const [adjustRemark, setAdjustRemark] = createSignal('')
  const [adjustLines, setAdjustLines] = createSignal<AdjustLineDraft[]>([emptyAdjustLine()])

  async function loadPurchaseDocs() {
    const items = await listPurchaseInbounds()
    setPurchaseDocs(items)
    const currentId = selectedPurchaseId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedPurchaseId(nextId)
    setSelectedPurchase(nextId ? await getPurchaseInbound(nextId) : null)
  }

  async function selectPurchaseReturnSource(id: string) {
    setSelectedPurchaseId(id)
    const doc = await getPurchaseInbound(id)
    setSelectedPurchase(doc)
    setPurchaseReturnLines(buildReturnLineDrafts((doc.lines || []).map((line) => ({
      id: line.id,
      product_name: line.product_name,
      qty: line.qty,
    }))))
  }

  async function loadPurchaseReturnDocs() {
    const items = await listPurchaseReturns()
    setPurchaseReturnDocs(items)
    const currentId = selectedPurchaseReturnId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedPurchaseReturnId(nextId)
    setSelectedPurchaseReturn(nextId ? await getPurchaseReturn(nextId) : null)
  }

  async function loadSalesDocs() {
    const items = await listSalesOutbounds()
    setSalesDocs(items)
    const currentId = selectedSalesId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedSalesId(nextId)
    setSelectedSales(nextId ? await getSalesOutbound(nextId) : null)
  }

  async function selectSalesReturnSource(id: string) {
    setSelectedSalesId(id)
    const doc = await getSalesOutbound(id)
    setSelectedSales(doc)
    setSalesReturnLines(buildReturnLineDrafts((doc.lines || []).map((line) => ({
      id: line.id,
      product_name: line.product_name,
      qty: line.qty,
    }))))
  }

  async function loadSalesReturnDocs() {
    const items = await listSalesReturns()
    setSalesReturnDocs(items)
    const currentId = selectedSalesReturnId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedSalesReturnId(nextId)
    setSelectedSalesReturn(nextId ? await getSalesReturn(nextId) : null)
  }

  async function loadCountDocs() {
    const items = await listStockCounts()
    setCountDocs(items)
    const currentId = selectedCountId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedCountId(nextId)
    setSelectedCount(nextId ? await getStockCount(nextId) : null)
  }

  async function loadAdjustDocs() {
    const items = await listStockAdjusts()
    setAdjustDocs(items)
    const currentId = selectedAdjustId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedAdjustId(nextId)
    setSelectedAdjust(nextId ? await getStockAdjust(nextId) : null)
  }

  async function createPurchaseDraft() {
    options.setPageBusy(true)
    try {
      const lines = purchaseLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: moneyToCents(line.unit_price),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createPurchaseInbound({
        supplier_name: purchaseSupplier().trim(),
        remark: purchaseRemark().trim(),
        lines,
      })
      setPurchaseSupplier('')
      setPurchaseRemark('')
      setPurchaseLines([emptyPricedLine()])
      await loadPurchaseDocs()
      options.setPageNotice?.('采购单已创建')
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法创建采购入库单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function createSalesDraft() {
    options.setPageBusy(true)
    try {
      const lines = salesLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: moneyToCents(line.unit_price),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createSalesOutbound({
        customer_name: salesCustomer().trim(),
        remark: salesRemark().trim(),
        lines,
      })
      setSalesCustomer('')
      setSalesRemark('')
      setSalesLines([emptyPricedLine()])
      await loadSalesDocs()
      options.setPageNotice?.('销售单已创建')
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法创建销售出库单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function createCountDraft() {
    options.setPageBusy(true)
    try {
      const lines = countLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          count_qty: Number(line.count_qty),
        }))
        .filter((line) => line.product_name && line.count_qty >= 0)
      await createStockCount({ remark: countRemark().trim(), lines })
      setCountRemark('')
      setCountLines([emptyCountLine()])
      await loadCountDocs()
      options.setPageNotice?.('盘点单已创建')
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法创建盘点单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function createAdjustDraft() {
    options.setPageBusy(true)
    try {
      const lines = adjustLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty_delta: Number(line.qty_delta),
        }))
        .filter((line) => line.product_name && line.qty_delta !== 0)
      await createStockAdjust({
        reason: adjustReason().trim(),
        remark: adjustRemark().trim(),
        lines,
      })
      setAdjustReason('')
      setAdjustRemark('')
      setAdjustLines([emptyAdjustLine()])
      await loadAdjustDocs()
      options.setPageNotice?.('调整单已创建')
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法创建调整单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function takeDocumentAction(kind: 'purchase' | 'sales' | 'count' | 'adjust', action: 'submit' | 'approve' | 'cancel', id: string) {
    options.setPageBusy(true)
    try {
      if (kind === 'purchase') {
        if (action === 'submit') await submitPurchaseInbound(id)
        if (action === 'approve') await approvePurchaseInbound(id)
        if (action === 'cancel') await cancelPurchaseInbound(id)
        await loadPurchaseDocs()
      }
      if (kind === 'sales') {
        if (action === 'submit') await submitSalesOutbound(id)
        if (action === 'approve') await approveSalesOutbound(id)
        if (action === 'cancel') await cancelSalesOutbound(id)
        await loadSalesDocs()
      }
      if (kind === 'count') {
        if (action === 'submit') await submitStockCount(id)
        if (action === 'approve') await approveStockCount(id)
        if (action === 'cancel') await cancelStockCount(id)
        await loadCountDocs()
      }
      if (kind === 'adjust') {
        if (action === 'submit') await submitStockAdjust(id)
        if (action === 'approve') await approveStockAdjust(id)
        if (action === 'cancel') await cancelStockAdjust(id)
        await loadAdjustDocs()
      }
      await options.onAfterInventorySync()
      await options.onAfterAuditSync()
      await options.onAfterSettlementSync()
      options.setPageNotice?.(`${documentKindLabel(kind)}${actionNotice(action)}`)
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法更新单据状态'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function generateReturn(kind: 'purchase' | 'sales', sourceDocId: string) {
    options.setPageBusy(true)
    try {
      if (kind === 'purchase') {
        const doc = await createPurchaseReturn({ source_doc_id: sourceDocId })
        setSelectedPurchaseReturnId(doc.id)
        setSelectedPurchaseReturn(doc)
        await loadPurchaseReturnDocs()
        options.navigateToTab('purchaseReturns')
        options.setPageNotice?.('采购退货单已生成')
      } else {
        const doc = await createSalesReturn({ source_doc_id: sourceDocId })
        setSelectedSalesReturnId(doc.id)
        setSelectedSalesReturn(doc)
        await loadSalesReturnDocs()
        options.navigateToTab('salesReturns')
        options.setPageNotice?.('销售退货单已生成')
      }
      await options.onAfterAuditSync()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法生成退货单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function createCustomReturn(kind: 'purchase' | 'sales') {
    options.setPageBusy(true)
    try {
      if (kind === 'purchase') {
        const sourceDocId = selectedPurchaseId()
        const lines = purchaseReturnLines()
          .map((line) => ({ source_line_id: line.source_line_id, qty: Number(line.qty) }))
          .filter((line) => line.qty > 0)
        if (!sourceDocId || lines.length === 0) {
          options.setPageError('请先选择原单并填写退货数量')
          return
        }
        const doc = await createPurchaseReturn({
          source_doc_id: sourceDocId,
          remark: purchaseReturnRemark().trim(),
          lines,
        })
        setPurchaseReturnRemark('')
        setPurchaseReturnLines([])
        setSelectedPurchaseReturnId(doc.id)
        setSelectedPurchaseReturn(doc)
        await loadPurchaseReturnDocs()
        options.setPageNotice?.('采购退货单已创建')
      } else {
        const sourceDocId = selectedSalesId()
        const lines = salesReturnLines()
          .map((line) => ({ source_line_id: line.source_line_id, qty: Number(line.qty) }))
          .filter((line) => line.qty > 0)
        if (!sourceDocId || lines.length === 0) {
          options.setPageError('请先选择原单并填写退货数量')
          return
        }
        const doc = await createSalesReturn({
          source_doc_id: sourceDocId,
          remark: salesReturnRemark().trim(),
          lines,
        })
        setSalesReturnRemark('')
        setSalesReturnLines([])
        setSelectedSalesReturnId(doc.id)
        setSelectedSalesReturn(doc)
        await loadSalesReturnDocs()
        options.setPageNotice?.('销售退货单已创建')
      }
      await options.onAfterAuditSync()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法创建退货单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function takeReturnAction(kind: 'purchase' | 'sales', action: 'submit' | 'approve' | 'cancel', id: string) {
    options.setPageBusy(true)
    try {
      if (kind === 'purchase') {
        if (action === 'submit') await submitPurchaseReturn(id)
        if (action === 'approve') await approvePurchaseReturn(id)
        if (action === 'cancel') await cancelPurchaseReturn(id)
        await loadPurchaseReturnDocs()
      } else {
        if (action === 'submit') await submitSalesReturn(id)
        if (action === 'approve') await approveSalesReturn(id)
        if (action === 'cancel') await cancelSalesReturn(id)
        await loadSalesReturnDocs()
      }
      await options.onAfterInventorySync()
      await options.onAfterSettlementSync()
      await options.onAfterAuditSync()
      options.setPageNotice?.(`${returnKindLabel(kind)}${actionNotice(action)}`)
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法更新退货单状态'))
    } finally {
      options.setPageBusy(false)
    }
  }

  function updatePricedLine(setter: (value: PricedLineDraft[]) => void, items: PricedLineDraft[], index: number, key: keyof PricedLineDraft, value: string) {
    const next = items.slice()
    if (!next[index]) return
    next[index][key] = value
    setter(next)
  }

  function updateCountLine(setter: (value: CountLineDraft[]) => void, items: CountLineDraft[], index: number, value: CountLineDraft) {
    const next = items.slice()
    if (!next[index]) return
    Object.assign(next[index], value)
    setter(next)
  }

  function updateAdjustLine(setter: (value: AdjustLineDraft[]) => void, items: AdjustLineDraft[], index: number, value: AdjustLineDraft) {
    const next = items.slice()
    if (!next[index]) return
    Object.assign(next[index], value)
    setter(next)
  }

  return {
    purchaseDocs,
    purchaseReturnDocs,
    salesDocs,
    salesReturnDocs,
    countDocs,
    adjustDocs,
    selectedPurchaseId,
    setSelectedPurchaseId,
    selectedPurchaseReturnId,
    setSelectedPurchaseReturnId,
    selectedSalesId,
    setSelectedSalesId,
    selectedSalesReturnId,
    setSelectedSalesReturnId,
    selectedCountId,
    setSelectedCountId,
    selectedAdjustId,
    setSelectedAdjustId,
    selectedPurchase,
    setSelectedPurchase,
    selectedPurchaseReturn,
    setSelectedPurchaseReturn,
    selectedSales,
    setSelectedSales,
    selectedSalesReturn,
    setSelectedSalesReturn,
    selectedCount,
    setSelectedCount,
    selectedAdjust,
    setSelectedAdjust,
    purchaseSupplier,
    setPurchaseSupplier,
    purchaseRemark,
    setPurchaseRemark,
    purchaseLines,
    setPurchaseLines,
    purchaseReturnRemark,
    setPurchaseReturnRemark,
    purchaseReturnLines,
    setPurchaseReturnLines,
    salesCustomer,
    setSalesCustomer,
    salesRemark,
    setSalesRemark,
    salesLines,
    setSalesLines,
    salesReturnRemark,
    setSalesReturnRemark,
    salesReturnLines,
    setSalesReturnLines,
    countRemark,
    setCountRemark,
    countLines,
    setCountLines,
    adjustReason,
    setAdjustReason,
    adjustRemark,
    setAdjustRemark,
    adjustLines,
    setAdjustLines,
    loadPurchaseDocs,
    selectPurchaseReturnSource,
    loadPurchaseReturnDocs,
    loadSalesDocs,
    selectSalesReturnSource,
    loadSalesReturnDocs,
    loadCountDocs,
    loadAdjustDocs,
    createPurchaseDraft,
    createSalesDraft,
    createCountDraft,
    createAdjustDraft,
    takeDocumentAction,
    generateReturn,
    createCustomReturn,
    takeReturnAction,
    updatePricedLine,
    updateCountLine,
    updateAdjustLine,
  }
}

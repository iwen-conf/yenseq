import { render, waitFor } from '@solidjs/testing-library'
import { vi, describe, it, expect, beforeEach } from 'vitest'

const documentsApiMocks = vi.hoisted(() => ({
  approvePurchaseInbound: vi.fn(),
  approvePurchaseReturn: vi.fn(),
  approveSalesOutbound: vi.fn(),
  approveSalesReturn: vi.fn(),
  approveStockAdjust: vi.fn(),
  approveStockCount: vi.fn(),
  cancelPurchaseInbound: vi.fn(),
  cancelPurchaseReturn: vi.fn(),
  cancelSalesOutbound: vi.fn(),
  cancelSalesReturn: vi.fn(),
  cancelStockAdjust: vi.fn(),
  cancelStockCount: vi.fn(),
  createPurchaseInbound: vi.fn(),
  createPurchaseReturn: vi.fn(),
  createSalesOutbound: vi.fn(),
  createSalesReturn: vi.fn(),
  createStockAdjust: vi.fn(),
  createStockCount: vi.fn(),
  getErrorMessage: vi.fn(),
  getPurchaseInbound: vi.fn(),
  getPurchaseReturn: vi.fn(),
  getSalesOutbound: vi.fn(),
  getSalesReturn: vi.fn(),
  getStockAdjust: vi.fn(),
  getStockCount: vi.fn(),
  listPurchaseInbounds: vi.fn(),
  listPurchaseReturns: vi.fn(),
  listSalesOutbounds: vi.fn(),
  listSalesReturns: vi.fn(),
  listStockAdjusts: vi.fn(),
  listStockCounts: vi.fn(),
  submitPurchaseInbound: vi.fn(),
  submitPurchaseReturn: vi.fn(),
  submitSalesOutbound: vi.fn(),
  submitSalesReturn: vi.fn(),
  submitStockAdjust: vi.fn(),
  submitStockCount: vi.fn(),
}))

vi.mock('../../api', () => ({
  approvePurchaseInbound: documentsApiMocks.approvePurchaseInbound,
  approvePurchaseReturn: documentsApiMocks.approvePurchaseReturn,
  approveSalesOutbound: documentsApiMocks.approveSalesOutbound,
  approveSalesReturn: documentsApiMocks.approveSalesReturn,
  approveStockAdjust: documentsApiMocks.approveStockAdjust,
  approveStockCount: documentsApiMocks.approveStockCount,
  cancelPurchaseInbound: documentsApiMocks.cancelPurchaseInbound,
  cancelPurchaseReturn: documentsApiMocks.cancelPurchaseReturn,
  cancelSalesOutbound: documentsApiMocks.cancelSalesOutbound,
  cancelSalesReturn: documentsApiMocks.cancelSalesReturn,
  cancelStockAdjust: documentsApiMocks.cancelStockAdjust,
  cancelStockCount: documentsApiMocks.cancelStockCount,
  createPurchaseInbound: documentsApiMocks.createPurchaseInbound,
  createPurchaseReturn: documentsApiMocks.createPurchaseReturn,
  createSalesOutbound: documentsApiMocks.createSalesOutbound,
  createSalesReturn: documentsApiMocks.createSalesReturn,
  createStockAdjust: documentsApiMocks.createStockAdjust,
  createStockCount: documentsApiMocks.createStockCount,
  getErrorMessage: documentsApiMocks.getErrorMessage,
  getPurchaseInbound: documentsApiMocks.getPurchaseInbound,
  getPurchaseReturn: documentsApiMocks.getPurchaseReturn,
  getSalesOutbound: documentsApiMocks.getSalesOutbound,
  getSalesReturn: documentsApiMocks.getSalesReturn,
  getStockAdjust: documentsApiMocks.getStockAdjust,
  getStockCount: documentsApiMocks.getStockCount,
  listPurchaseInbounds: documentsApiMocks.listPurchaseInbounds,
  listPurchaseReturns: documentsApiMocks.listPurchaseReturns,
  listSalesOutbounds: documentsApiMocks.listSalesOutbounds,
  listSalesReturns: documentsApiMocks.listSalesReturns,
  listStockAdjusts: documentsApiMocks.listStockAdjusts,
  listStockCounts: documentsApiMocks.listStockCounts,
  submitPurchaseInbound: documentsApiMocks.submitPurchaseInbound,
  submitPurchaseReturn: documentsApiMocks.submitPurchaseReturn,
  submitSalesOutbound: documentsApiMocks.submitSalesOutbound,
  submitSalesReturn: documentsApiMocks.submitSalesReturn,
  submitStockAdjust: documentsApiMocks.submitStockAdjust,
  submitStockCount: documentsApiMocks.submitStockCount,
}))

import { useDocumentsWorkspace } from './useDocumentsWorkspace'

describe('useDocumentsWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    documentsApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
  })

  it('loads purchase docs and purchase return source lines', async () => {
    documentsApiMocks.listPurchaseInbounds.mockResolvedValue([
      { id: 'pi-1', no: 'PI-001', status: 'COMPLETED' },
      { id: 'pi-2', no: 'PI-002', status: 'DRAFT' },
    ])
    documentsApiMocks.getPurchaseInbound.mockImplementation(async (id: string) => ({
      id,
      no: id === 'pi-1' ? 'PI-001' : 'PI-002',
      status: id === 'pi-1' ? 'COMPLETED' : 'DRAFT',
      lines: [
        { id: 'line-1', product_name: '可乐', qty: 4 },
        { id: 'line-2', product_name: '雪碧', qty: 2 },
      ],
    }))

    let workspace!: ReturnType<typeof useDocumentsWorkspace>
    render(() => {
      workspace = useDocumentsWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        navigateToTab: vi.fn(),
        onAfterInventorySync: vi.fn().mockResolvedValue(undefined),
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
        onAfterSettlementSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.loadPurchaseDocs()
    await workspace.selectPurchaseReturnSource('pi-1')

    expect(workspace.purchaseDocs()).toHaveLength(2)
    expect(workspace.selectedPurchaseId()).toBe('pi-1')
    expect(workspace.selectedPurchase()?.no).toBe('PI-001')
    expect(workspace.purchaseReturnLines()).toEqual([
      { source_line_id: 'line-1', product_name: '可乐', max_qty: 4, qty: '4' },
      { source_line_id: 'line-2', product_name: '雪碧', max_qty: 2, qty: '2' },
    ])
  })

  it('creates purchase draft and refreshes list', async () => {
    documentsApiMocks.createPurchaseInbound.mockResolvedValue({})
    documentsApiMocks.listPurchaseInbounds.mockResolvedValue([{ id: 'pi-1', no: 'PI-001', status: 'DRAFT' }])
    documentsApiMocks.getPurchaseInbound.mockResolvedValue({ id: 'pi-1', no: 'PI-001', status: 'DRAFT', lines: [] })

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useDocumentsWorkspace>
    render(() => {
      workspace = useDocumentsWorkspace({
        setPageBusy,
        setPageError,
        navigateToTab: vi.fn(),
        onAfterInventorySync: vi.fn().mockResolvedValue(undefined),
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
        onAfterSettlementSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    workspace.setPurchaseSupplier('杭州供应商')
    workspace.setPurchaseRemark('补货')
    workspace.setPurchaseLines([{ product_name: '可乐', qty: '6', unit_price: '3.5' }])
    await workspace.createPurchaseDraft()

    expect(documentsApiMocks.createPurchaseInbound).toHaveBeenCalledWith({
      supplier_name: '杭州供应商',
      remark: '补货',
      lines: [{ product_name: '可乐', qty: 6, unit_price_cents: 350 }],
    })
    expect(workspace.purchaseSupplier()).toBe('')
    expect(workspace.purchaseRemark()).toBe('')
    expect(workspace.purchaseLines()).toEqual([{ product_name: '', qty: '', unit_price: '' }])
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('submits document action and syncs dependent views', async () => {
    documentsApiMocks.submitPurchaseInbound.mockResolvedValue({})
    documentsApiMocks.listPurchaseInbounds.mockResolvedValue([{ id: 'pi-1', no: 'PI-001', status: 'PENDING_REVIEW' }])
    documentsApiMocks.getPurchaseInbound.mockResolvedValue({ id: 'pi-1', no: 'PI-001', status: 'PENDING_REVIEW', lines: [] })

    const onAfterInventorySync = vi.fn().mockResolvedValue(undefined)
    const onAfterAuditSync = vi.fn().mockResolvedValue(undefined)
    const onAfterSettlementSync = vi.fn().mockResolvedValue(undefined)
    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useDocumentsWorkspace>
    render(() => {
      workspace = useDocumentsWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice,
        navigateToTab: vi.fn(),
        onAfterInventorySync,
        onAfterAuditSync,
        onAfterSettlementSync,
      })
      return null
    })

    await workspace.takeDocumentAction('purchase', 'submit', 'pi-1')

    expect(documentsApiMocks.submitPurchaseInbound).toHaveBeenCalledWith('pi-1')
    expect(onAfterInventorySync).toHaveBeenCalledTimes(1)
    expect(onAfterAuditSync).toHaveBeenCalledTimes(1)
    expect(onAfterSettlementSync).toHaveBeenCalledTimes(1)
    expect(workspace.purchaseDocs()).toHaveLength(1)
    expect(setPageNotice).toHaveBeenCalledWith('采购单已提交审核')
  })

  it('blocks custom return creation when no line quantity is set', async () => {
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useDocumentsWorkspace>
    render(() => {
      workspace = useDocumentsWorkspace({
        setPageBusy: vi.fn(),
        setPageError,
        navigateToTab: vi.fn(),
        onAfterInventorySync: vi.fn().mockResolvedValue(undefined),
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
        onAfterSettlementSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    workspace.setSelectedPurchaseId('pi-1')
    workspace.setPurchaseReturnLines([{ source_line_id: 'line-1', product_name: '可乐', max_qty: 4, qty: '0' }])
    await workspace.createCustomReturn('purchase')

    await waitFor(() => {
      expect(setPageError).toHaveBeenCalledWith('请先选择原单并填写退货数量')
    })
    expect(documentsApiMocks.createPurchaseReturn).not.toHaveBeenCalled()
  })
})

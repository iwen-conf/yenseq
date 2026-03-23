import { render } from '@solidjs/testing-library'
import { vi, describe, it, expect, beforeEach } from 'vitest'

const settlementApiMocks = vi.hoisted(() => ({
  exportCustomerReconciliation: vi.fn(),
  exportSupplierReconciliation: vi.fn(),
  listReceivables: vi.fn(),
  listPayables: vi.fn(),
  listCustomerReconciliation: vi.fn(),
  listSupplierReconciliation: vi.fn(),
  listSettlementTransactions: vi.fn(),
  registerReceipt: vi.fn(),
  registerPayment: vi.fn(),
  getErrorMessage: vi.fn(),
}))

vi.mock('../../api', () => ({
  exportCustomerReconciliation: settlementApiMocks.exportCustomerReconciliation,
  exportSupplierReconciliation: settlementApiMocks.exportSupplierReconciliation,
  listReceivables: settlementApiMocks.listReceivables,
  listPayables: settlementApiMocks.listPayables,
  listCustomerReconciliation: settlementApiMocks.listCustomerReconciliation,
  listSupplierReconciliation: settlementApiMocks.listSupplierReconciliation,
  listSettlementTransactions: settlementApiMocks.listSettlementTransactions,
  registerReceipt: settlementApiMocks.registerReceipt,
  registerPayment: settlementApiMocks.registerPayment,
  getErrorMessage: settlementApiMocks.getErrorMessage,
}))

import { useSettlementWorkspace } from './useSettlementWorkspace'

describe('useSettlementWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    settlementApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
  })

  it('loads ledgers, summaries, and transactions', async () => {
    settlementApiMocks.listReceivables.mockResolvedValue([
      { id: 'recv-1', direction: 'RECEIVABLE', counterparty_name: '零售客户', amount_outstanding_cents: 1200 },
    ])
    settlementApiMocks.listPayables.mockResolvedValue([
      { id: 'pay-1', direction: 'PAYABLE', counterparty_name: '供应商', amount_outstanding_cents: 800 },
    ])
    settlementApiMocks.listCustomerReconciliation.mockResolvedValue([{ counterparty_name: '零售客户', amount_outstanding_cents: 1200 }])
    settlementApiMocks.listSupplierReconciliation.mockResolvedValue([{ counterparty_name: '供应商', amount_outstanding_cents: 800 }])
    settlementApiMocks.listSettlementTransactions.mockResolvedValue([{ id: 'tx-1', amount_cents: 300, direction: 'RECEIPT' }])

    let workspace!: ReturnType<typeof useSettlementWorkspace>
    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.loadReceivablesView()
    await workspace.loadPayablesView()
    await workspace.loadReconciliation()
    await workspace.loadLedgerTransactions('recv-1')

    expect(workspace.receivables()).toHaveLength(1)
    expect(workspace.payables()).toHaveLength(1)
    expect(workspace.customerSummary()).toHaveLength(1)
    expect(workspace.supplierSummary()).toHaveLength(1)
    expect(workspace.selectedLedgerId()).toBe('recv-1')
    expect(workspace.ledgerTransactions()).toEqual([{ id: 'tx-1', amount_cents: 300, direction: 'RECEIPT' }])
    expect(workspace.selectedLedger()?.id).toBe('recv-1')
  })

  it('registers receipt and refreshes related views', async () => {
    settlementApiMocks.listReceivables
      .mockResolvedValueOnce([{ id: 'recv-1', direction: 'RECEIVABLE', counterparty_name: '零售客户', amount_outstanding_cents: 1500 }])
      .mockResolvedValueOnce([{ id: 'recv-1', direction: 'RECEIVABLE', counterparty_name: '零售客户', amount_outstanding_cents: 500 }])
    settlementApiMocks.listPayables
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([])
    settlementApiMocks.listSettlementTransactions
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([{ id: 'tx-1', amount_cents: 1000, direction: 'RECEIPT' }])
    settlementApiMocks.registerReceipt.mockResolvedValue({})

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const onAfterAuditSync = vi.fn().mockResolvedValue(undefined)
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy,
        setPageError,
        onAfterAuditSync,
      })
      return null
    })

    await workspace.loadReceivablesView()
    await workspace.loadPayablesView()
    await workspace.loadLedgerTransactions('recv-1')
    workspace.setSettlementAmount('10')
    workspace.setSettlementRemark('测试收款')
    await workspace.saveSettlement('receipt')

    expect(settlementApiMocks.registerReceipt).toHaveBeenCalledWith('recv-1', 1000, '测试收款')
    expect(onAfterAuditSync).toHaveBeenCalledTimes(1)
    expect(workspace.settlementAmount()).toBe('')
    expect(workspace.settlementRemark()).toBe('')
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('rejects invalid amount before requesting settlement api', async () => {
    settlementApiMocks.listReceivables.mockResolvedValue([
      { id: 'recv-1', direction: 'RECEIVABLE', counterparty_name: '零售客户', amount_outstanding_cents: 1500 },
    ])

    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy: vi.fn(),
        setPageError,
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.loadReceivablesView()
    await workspace.loadLedgerTransactions('recv-1')
    workspace.setSettlementAmount('0')
    await workspace.saveSettlement('receipt')

    expect(setPageError).toHaveBeenCalledWith('请填写有效金额')
    expect(settlementApiMocks.registerReceipt).not.toHaveBeenCalled()
  })

  it('exports customer reconciliation workbook', async () => {
    settlementApiMocks.exportCustomerReconciliation.mockResolvedValue(undefined)

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy,
        setPageError,
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.exportReconciliation('customers')

    expect(settlementApiMocks.exportCustomerReconciliation).toHaveBeenCalledTimes(1)
    expect(settlementApiMocks.exportSupplierReconciliation).not.toHaveBeenCalled()
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })
})

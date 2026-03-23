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
  openSettlementAttachment: vi.fn(),
  registerReceipt: vi.fn(),
  registerPayment: vi.fn(),
  uploadSettlementAttachment: vi.fn(),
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
  openSettlementAttachment: settlementApiMocks.openSettlementAttachment,
  registerReceipt: settlementApiMocks.registerReceipt,
  registerPayment: settlementApiMocks.registerPayment,
  uploadSettlementAttachment: settlementApiMocks.uploadSettlementAttachment,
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
    settlementApiMocks.listSettlementTransactions.mockResolvedValue([{ id: 'tx-1', amount_cents: 300, direction: 'RECEIPT', attachments: ['回单A'] }])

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
    expect(workspace.ledgerTransactions()).toEqual([{ id: 'tx-1', amount_cents: 300, direction: 'RECEIPT', attachments: ['回单A'] }])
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
      .mockResolvedValueOnce([{ id: 'tx-1', amount_cents: 1000, direction: 'RECEIPT', attachments: ['回单A', '回单B'] }])
    settlementApiMocks.registerReceipt.mockResolvedValue({})

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const setPageNotice = vi.fn()
    const onAfterAuditSync = vi.fn().mockResolvedValue(undefined)
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice,
        onAfterAuditSync,
      })
      return null
    })

    await workspace.loadReceivablesView()
    await workspace.loadPayablesView()
    await workspace.loadLedgerTransactions('recv-1')
    workspace.setSettlementAmount('10')
    workspace.setSettlementRemark('测试收款')
    workspace.setSettlementAttachments('手填回单')
    settlementApiMocks.uploadSettlementAttachment.mockResolvedValue({ url: '/api/v1/settlements/attachments/voucher-1.pdf?name=receipt.pdf', name: 'receipt.pdf', size: 12 })
    await workspace.uploadSettlementVoucher(new File(['pdf'], 'receipt.pdf', { type: 'application/pdf' }))
    await workspace.saveSettlement('receipt')

    expect(settlementApiMocks.registerReceipt).toHaveBeenCalledWith('recv-1', 1000, '测试收款', ['/api/v1/settlements/attachments/voucher-1.pdf?name=receipt.pdf', '手填回单'])
    expect(onAfterAuditSync).toHaveBeenCalledTimes(1)
    expect(workspace.settlementAmount()).toBe('')
    expect(workspace.settlementRemark()).toBe('')
    expect(workspace.settlementAttachments()).toBe('')
    expect(workspace.uploadedSettlementAttachments()).toEqual([])
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageNotice).toHaveBeenCalledWith('收款已登记，已记录 2 条凭证')
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('uploads and removes settlement voucher before save', async () => {
    settlementApiMocks.uploadSettlementAttachment.mockResolvedValue({
      url: '/api/v1/settlements/attachments/voucher-2.pdf?name=proof.pdf',
      name: 'proof.pdf',
      size: 128,
    })
    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice,
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.uploadSettlementVoucher(new File(['pdf'], 'proof.pdf', { type: 'application/pdf' }))
    expect(workspace.uploadedSettlementAttachments()).toEqual([
      { url: '/api/v1/settlements/attachments/voucher-2.pdf?name=proof.pdf', name: 'proof.pdf', size: 128 },
    ])
    expect(setPageNotice).toHaveBeenCalledWith('凭证已上传：proof.pdf')

    workspace.removeUploadedSettlementVoucher('/api/v1/settlements/attachments/voucher-2.pdf?name=proof.pdf')
    expect(workspace.uploadedSettlementAttachments()).toEqual([])
  })

  it('opens settlement voucher through api helper', async () => {
    settlementApiMocks.openSettlementAttachment.mockResolvedValue(undefined)
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.openSettlementVoucher('/api/v1/settlements/attachments/voucher-3.pdf?name=proof.pdf')
    expect(settlementApiMocks.openSettlementAttachment).toHaveBeenCalledWith('/api/v1/settlements/attachments/voucher-3.pdf?name=proof.pdf')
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
    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useSettlementWorkspace>

    render(() => {
      workspace = useSettlementWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice,
        onAfterAuditSync: vi.fn().mockResolvedValue(undefined),
      })
      return null
    })

    await workspace.exportReconciliation('customers')

    expect(settlementApiMocks.exportCustomerReconciliation).toHaveBeenCalledTimes(1)
    expect(settlementApiMocks.exportSupplierReconciliation).not.toHaveBeenCalled()
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageNotice).toHaveBeenCalledWith('客户对账单已下载')
    expect(setPageError).not.toHaveBeenCalled()
  })
})

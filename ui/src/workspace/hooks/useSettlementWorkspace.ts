import { createMemo, createSignal } from 'solid-js'

import {
  exportCustomerReconciliation,
  exportSupplierReconciliation,
  getErrorMessage,
  listCustomerReconciliation,
  listPayables,
  listReceivables,
  listSettlementTransactions,
  listSupplierReconciliation,
  registerPayment,
  registerReceipt,
  type CounterpartySummary,
  type SettlementLedger,
  type SettlementTransaction,
} from '../../api'
import { moneyToCents } from '../helpers'

type UseSettlementWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  onAfterAuditSync: () => Promise<void>
}

export function useSettlementWorkspace(options: UseSettlementWorkspaceOptions) {
  const [receivables, setReceivables] = createSignal<SettlementLedger[]>([])
  const [payables, setPayables] = createSignal<SettlementLedger[]>([])
  const [customerSummary, setCustomerSummary] = createSignal<CounterpartySummary[]>([])
  const [supplierSummary, setSupplierSummary] = createSignal<CounterpartySummary[]>([])
  const [selectedLedgerId, setSelectedLedgerId] = createSignal('')
  const [ledgerTransactions, setLedgerTransactions] = createSignal<SettlementTransaction[]>([])
  const [settlementAmount, setSettlementAmount] = createSignal('')
  const [settlementRemark, setSettlementRemark] = createSignal('')

  const selectedLedger = createMemo(() => {
    const id = selectedLedgerId()
    return receivables().find((item) => item.id === id) || payables().find((item) => item.id === id) || null
  })

  async function loadReceivablesView() {
    setReceivables(await listReceivables())
  }

  async function loadPayablesView() {
    setPayables(await listPayables())
  }

  async function loadReconciliation() {
    setCustomerSummary(await listCustomerReconciliation())
    setSupplierSummary(await listSupplierReconciliation())
  }

  async function loadLedgerTransactions(ledgerId: string) {
    setSelectedLedgerId(ledgerId)
    setLedgerTransactions(await listSettlementTransactions(ledgerId))
  }

  async function saveSettlement(kind: 'receipt' | 'payment') {
    const ledger = selectedLedger()
    if (!ledger) return
    const amount = moneyToCents(settlementAmount())
    if (amount <= 0) {
      options.setPageError('请填写有效金额')
      return
    }
    options.setPageBusy(true)
    try {
      if (kind === 'receipt') {
        await registerReceipt(ledger.id, amount, settlementRemark().trim())
      } else {
        await registerPayment(ledger.id, amount, settlementRemark().trim())
      }
      setSettlementAmount('')
      setSettlementRemark('')
      await Promise.all([loadReceivablesView(), loadPayablesView(), loadLedgerTransactions(ledger.id)])
      await options.onAfterAuditSync()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法登记结算'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function exportReconciliation(kind: 'customers' | 'suppliers') {
    options.setPageBusy(true)
    try {
      if (kind === 'customers') {
        await exportCustomerReconciliation()
      } else {
        await exportSupplierReconciliation()
      }
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法导出对账单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  return {
    receivables,
    payables,
    customerSummary,
    supplierSummary,
    selectedLedgerId,
    ledgerTransactions,
    settlementAmount,
    setSettlementAmount,
    settlementRemark,
    setSettlementRemark,
    selectedLedger,
    loadReceivablesView,
    loadPayablesView,
    loadReconciliation,
    loadLedgerTransactions,
    saveSettlement,
    exportReconciliation,
  }
}

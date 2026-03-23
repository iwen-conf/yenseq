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
  openSettlementAttachment,
  registerPayment,
  registerReceipt,
  uploadSettlementAttachment,
  type CounterpartySummary,
  type SettlementAttachmentUploadResult,
  type SettlementLedger,
  type SettlementTransaction,
} from '../../api'
import { moneyToCents } from '../helpers'

type UseSettlementWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  setPageNotice?: (value: string) => void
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
  const [settlementAttachments, setSettlementAttachments] = createSignal('')
  const [uploadedSettlementAttachments, setUploadedSettlementAttachments] = createSignal<SettlementAttachmentUploadResult[]>([])
  const [settlementAttachmentUploading, setSettlementAttachmentUploading] = createSignal(false)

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
    const attachments = mergeSettlementAttachments(settlementAttachments(), uploadedSettlementAttachments())
    if (amount <= 0) {
      options.setPageError('请填写有效金额')
      return
    }
    options.setPageBusy(true)
    try {
      if (kind === 'receipt') {
        await registerReceipt(ledger.id, amount, settlementRemark().trim(), attachments)
        options.setPageNotice?.(buildSettlementNotice('收款已登记', attachments.length))
      } else {
        await registerPayment(ledger.id, amount, settlementRemark().trim(), attachments)
        options.setPageNotice?.(buildSettlementNotice('付款已登记', attachments.length))
      }
      setSettlementAmount('')
      setSettlementRemark('')
      setSettlementAttachments('')
      setUploadedSettlementAttachments([])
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
        options.setPageNotice?.('客户对账单已下载')
      } else {
        await exportSupplierReconciliation()
        options.setPageNotice?.('供应商对账单已下载')
      }
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法导出对账单'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function uploadSettlementVoucher(file: File) {
    setSettlementAttachmentUploading(true)
    try {
      const uploaded = await uploadSettlementAttachment(file)
      setUploadedSettlementAttachments((items) => {
        if (items.some((item) => item.url === uploaded.url)) {
          return items
        }
        return [...items, uploaded]
      })
      options.setPageNotice?.(`凭证已上传：${uploaded.name}`)
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法上传凭证'))
    } finally {
      setSettlementAttachmentUploading(false)
    }
  }

  function removeUploadedSettlementVoucher(url: string) {
    setUploadedSettlementAttachments((items) => items.filter((item) => item.url !== url))
  }

  async function openSettlementVoucher(attachment: string) {
    try {
      await openSettlementAttachment(attachment)
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法打开凭证'))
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
    settlementAttachments,
    setSettlementAttachments,
    uploadedSettlementAttachments,
    settlementAttachmentUploading,
    selectedLedger,
    loadReceivablesView,
    loadPayablesView,
    loadReconciliation,
    loadLedgerTransactions,
    saveSettlement,
    exportReconciliation,
    uploadSettlementVoucher,
    removeUploadedSettlementVoucher,
    openSettlementVoucher,
  }
}

function parseSettlementAttachments(value: string) {
  return value
    .split(/\r?\n/)
    .map((item) => item.trim())
    .filter(Boolean)
}

function buildSettlementNotice(message: string, attachmentCount: number) {
  if (attachmentCount <= 0) {
    return message
  }
  return `${message}，已记录 ${attachmentCount} 条凭证`
}

function mergeSettlementAttachments(
  rawValue: string,
  uploaded: SettlementAttachmentUploadResult[],
) {
  const manual = parseSettlementAttachments(rawValue)
  const fileRefs = uploaded.map((item) => item.url)
  const merged = [...fileRefs, ...manual]
  return merged.filter((item, index) => merged.indexOf(item) === index)
}

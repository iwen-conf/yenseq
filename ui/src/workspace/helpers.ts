import type { AuditLog, ImportResultItem } from '../api'
import type { AdjustLineDraft, CountLineDraft, MasterTabKey, PartyForm, PricedLineDraft, ProductForm } from './types'

const repairTemplateMarker = 'cloudpsi-repair-template'

export const roleOptions = [
  { label: '所有者', value: 'owner' },
  { label: '管理员', value: 'admin' },
  { label: '采购', value: 'buyer' },
  { label: '销售', value: 'seller' },
  { label: '仓库', value: 'warehouse_clerk' },
  { label: '审计', value: 'auditor' },
]

export function moneyToCents(value: string) {
  const normalized = value.trim()
  if (!normalized) return 0
  const parsed = Number(normalized)
  return Number.isFinite(parsed) ? Math.round(parsed * 100) : 0
}

export function formatMoney(cents: number) {
  return `¥${(cents / 100).toFixed(2)}`
}

export function formatPercentFromBps(bps?: number) {
  return `${((bps || 0) / 100).toFixed(2)}%`
}

export function formatDate(value?: string) {
  if (!value) return '未记录'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

export function roleLabel(role?: string) {
  return (
    roleOptions.find((item) => item.value === role)?.label || role || '未设置'
  )
}

export function accountStatusLabel(status?: string) {
  switch ((status || '').trim()) {
    case 'inactive':
      return '已停用'
    case 'active':
    default:
      return '启用中'
  }
}

export function accountStatusBadgeColor(status?: string) {
  switch ((status || '').trim()) {
    case 'inactive':
      return 'bg-rose-500/15 text-rose-200 border-rose-400/20'
    case 'active':
    default:
      return 'bg-emerald-500/15 text-emerald-200 border-emerald-400/20'
  }
}

export function statusLabel(status?: string) {
  switch (status) {
    case 'DRAFT':
      return '草稿'
    case 'PENDING_REVIEW':
      return '待审核'
    case 'COMPLETED':
      return '已完成'
    case 'CANCELED':
      return '已作废'
    default:
      return status || '未知'
  }
}

export function shouldDisplayDocumentDueAt(status?: string) {
  return status !== 'DRAFT' && status !== 'PENDING_REVIEW'
}

export function badgeColor(status?: string) {
  switch (status) {
    case 'COMPLETED':
      return 'bg-emerald-500/15 text-emerald-200 border-emerald-400/20'
    case 'PENDING_REVIEW':
      return 'bg-amber-500/15 text-amber-200 border-amber-400/20'
    case 'CANCELED':
      return 'bg-rose-500/15 text-rose-200 border-rose-400/20'
    default:
      return 'bg-sky-500/10 text-sky-100 border-sky-400/20'
  }
}

export function settlementStatusLabel(status?: string) {
  switch ((status || '').trim()) {
    case 'OPEN':
      return '未结'
    case 'PARTIAL':
      return '部分结清'
    case 'SETTLED':
      return '已结清'
    default:
      return status || '未知'
  }
}

export function settlementStatusBadgeColor(status?: string) {
  switch ((status || '').trim()) {
    case 'SETTLED':
      return 'bg-emerald-500/15 text-emerald-200 border-emerald-400/20'
    case 'PARTIAL':
      return 'bg-sky-500/15 text-sky-200 border-sky-400/20'
    case 'OPEN':
    default:
      return 'bg-amber-500/15 text-amber-200 border-amber-400/20'
  }
}

export function movementLabel(type: string) {
  switch (type) {
    case 'INBOUND_PURCHASE':
      return '采购入库'
    case 'OUTBOUND_SALE':
      return '销售出库'
    case 'OUTBOUND_PURCHASE_RETURN':
      return '采购退货'
    case 'INBOUND_SALES_RETURN':
      return '销售退货'
    case 'COUNT_CORRECTION':
      return '盘点修正'
    case 'ADJUST_UP':
      return '调整增加'
    case 'ADJUST_DOWN':
      return '调整减少'
    default:
      return type
  }
}

export function emptyPricedLine(): PricedLineDraft {
  return { product_name: '', qty: '', unit_price: '' }
}

export function emptyCountLine(): CountLineDraft {
  return { product_name: '', count_qty: '' }
}

export function emptyAdjustLine(): AdjustLineDraft {
  return { product_name: '', qty_delta: '' }
}

export function buildReturnLineDrafts(lines: Array<{ id: string; product_name: string; qty: number }>) {
  return lines.map((line) => ({
    source_line_id: line.id,
    product_name: line.product_name,
    max_qty: line.qty,
    qty: String(line.qty),
  }))
}

export function emptyProductForm(): ProductForm {
  return {
    id: '',
    name: '',
    sku_code: '',
    barcode: '',
    category_name: '',
    unit_name: '件',
    default_purchase_price: '',
    default_sale_price: '',
    default_tax_rate: '0',
    low_stock_threshold: '',
    status: 'active',
  }
}

export function emptyPartyForm(): PartyForm {
  return {
    id: '',
    name: '',
    contact_name: '',
    phone: '',
    email: '',
    address: '',
    tax_no: '',
    payment_term_days: '0',
    status: 'active',
  }
}

export function importTemplateHeaders(kind: MasterTabKey) {
  switch (kind) {
    case 'products':
      return ['商品名称', 'SKU', '条码', '分类', '单位', '默认采购价', '默认销售价', '默认税率', '低库存阈值', '状态']
    case 'suppliers':
    case 'customers':
      return ['名称', '联系人', '电话', '邮箱', '地址', '税号', '账期', '状态']
    default:
      return []
  }
}

function importFieldKeys(kind: MasterTabKey) {
  switch (kind) {
    case 'products':
      return ['name', 'sku_code', 'barcode', 'category_name', 'unit_name', 'default_purchase_price', 'default_sale_price', 'default_tax_rate', 'low_stock_threshold', 'status']
    case 'suppliers':
    case 'customers':
      return ['name', 'contact_name', 'phone', 'email', 'address', 'tax_no', 'payment_term_days', 'status']
    default:
      return []
  }
}

export function buildFailedImportCsv(kind: MasterTabKey, items: ImportResultItem[]) {
  const failed = items.filter((item) => item.action === 'FAILED')
  const headers = [...importTemplateHeaders(kind), '错误说明']
  const keys = importFieldKeys(kind)
  const rows = [
    [`# ${repairTemplateMarker}`, `kind=${kind}`, `generated_at=${new Date().toISOString()}`],
    headers,
    ...failed.map((item) => [
      ...keys.map((key) => item.cells?.[key] || ''),
      item.message || '',
    ]),
  ]
  const escapeCell = (value: string) => `"${value.replaceAll('"', '""')}"`
  return `\uFEFF${rows.map((row) => row.map((cell) => escapeCell(cell)).join(',')).join('\n')}`
}

export async function detectRepairImportFile(file: File, kind: MasterTabKey) {
  const fileName = file.name.trim().toLowerCase()
  if (fileName === `cloudpsi-${kind}-import-failures.csv`) {
    return true
  }
  if (!fileName.endsWith('.csv')) {
    return false
  }
  try {
    const head = (await file.text()).slice(0, 512).replace(/^\uFEFF/, '').toLowerCase()
    return head.includes(repairTemplateMarker) && head.includes(`kind=${kind}`)
  } catch {
    return false
  }
}

export function isInternalSettlementAttachment(value: string) {
  return value.startsWith('/api/v1/settlements/attachments/') || value.startsWith('/v1/settlements/attachments/')
}

export function settlementAttachmentLabel(value: string) {
  try {
    const target = value.startsWith('http') ? value : `http://cloudpsi.local${value}`
    const parsed = new URL(target)
    const named = parsed.searchParams.get('name')
    if (named) {
      return named
    }
    const pathName = parsed.pathname.split('/').filter(Boolean).pop()
    if (pathName) {
      return decodeURIComponent(pathName)
    }
  } catch {
    return value
  }
  return value
}

function auditDocLabel(docType?: string) {
  switch ((docType || '').trim()) {
    case 'PurchaseInbound':
      return '采购入库单'
    case 'PurchaseReturn':
      return '采购退货单'
    case 'SalesOutbound':
      return '销售出库单'
    case 'SalesReturn':
      return '销售退货单'
    case 'StockCount':
      return '盘点单'
    case 'StockAdjust':
      return '调整单'
    case 'SettlementLedger':
      return '结算台账'
    case 'User':
      return '成员账号'
    default:
      return docType || '记录'
  }
}

export function auditActionLabel(action?: string) {
  switch ((action || '').trim()) {
    case 'purchase_inbound.created':
      return '创建采购入库'
    case 'purchase_inbound.submitted':
      return '提交采购入库'
    case 'purchase_inbound.approved':
      return '审核采购入库'
    case 'purchase_inbound.canceled':
      return '作废采购入库'
    case 'purchase_return.created':
      return '创建采购退货'
    case 'purchase_return.submitted':
      return '提交采购退货'
    case 'purchase_return.approved':
      return '审核采购退货'
    case 'purchase_return.canceled':
      return '作废采购退货'
    case 'sales_outbound.created':
      return '创建销售出库'
    case 'sales_outbound.submitted':
      return '提交销售出库'
    case 'sales_outbound.approved':
      return '审核销售出库'
    case 'sales_outbound.canceled':
      return '作废销售出库'
    case 'sales_return.created':
      return '创建销售退货'
    case 'sales_return.submitted':
      return '提交销售退货'
    case 'sales_return.approved':
      return '审核销售退货'
    case 'sales_return.canceled':
      return '作废销售退货'
    case 'stock_count.created':
      return '创建盘点单'
    case 'stock_count.submitted':
      return '提交盘点单'
    case 'stock_count.approved':
      return '审核盘点单'
    case 'stock_count.canceled':
      return '作废盘点单'
    case 'stock_adjust.created':
      return '创建调整单'
    case 'stock_adjust.submitted':
      return '提交调整单'
    case 'stock_adjust.approved':
      return '审核调整单'
    case 'stock_adjust.canceled':
      return '作废调整单'
    case 'settlement.receipt_registered':
      return '登记收款'
    case 'settlement.payment_registered':
      return '登记付款'
    case 'user.created':
      return '创建成员'
    case 'user.role_updated':
      return '调整成员角色'
    case 'user.status_updated':
      return '修改账号状态'
    case 'user.password_reset':
      return '重置成员密码'
    default:
      return action || '未知动作'
  }
}

function safeParseAuditDetail(raw?: string) {
  if (!raw) return null
  try {
    return JSON.parse(raw) as Record<string, unknown>
  } catch {
    return null
  }
}

function formatAuditValue(value: unknown) {
  if (typeof value === 'number') return String(value)
  if (typeof value === 'string') return value
  return ''
}

export function auditSummary(log: AuditLog) {
  const detail = safeParseAuditDetail(log.detail_json)
  if (!detail) {
    return `${auditDocLabel(log.doc_type)} · ${log.doc_no || log.doc_id || '未命名对象'}`
  }

  switch (log.action) {
    case 'user.created':
      return `${formatAuditValue(detail.email) || log.doc_no} · 角色 ${roleLabel(formatAuditValue(detail.role))} · 状态 ${accountStatusLabel(formatAuditValue(detail.status))}`
    case 'user.role_updated':
      return `角色 ${roleLabel(formatAuditValue(detail.from_role))} -> ${roleLabel(formatAuditValue(detail.to_role))}`
    case 'user.status_updated':
      return `状态 ${accountStatusLabel(formatAuditValue(detail.from_status))} -> ${accountStatusLabel(formatAuditValue(detail.to_status))}`
    case 'user.password_reset':
      return `${log.doc_no || '成员账号'} 的登录密码已重置`
    case 'settlement.receipt_registered':
    case 'settlement.payment_registered': {
      const pieces = [
        detail.amount_cents != null ? `金额 ${formatMoney(Number(detail.amount_cents))}` : '',
        detail.amount_outstanding_cents != null ? `未结 ${formatMoney(Number(detail.amount_outstanding_cents))}` : '',
        detail.attachment_count != null && Number(detail.attachment_count) > 0 ? `凭证 ${Number(detail.attachment_count)} 条` : '',
        detail.status ? `状态 ${formatAuditSettlementStatus(formatAuditValue(detail.status))}` : '',
      ].filter(Boolean)
      return pieces.join(' · ') || `${auditDocLabel(log.doc_type)} · ${log.doc_no || log.doc_id}`
    }
    default: {
      const pieces = [
        formatAuditValue(detail.supplier_name) || formatAuditValue(detail.customer_name),
        detail.line_count != null ? `${detail.line_count} 行` : '',
        detail.status ? `状态 ${statusLabel(formatAuditValue(detail.status))}` : '',
      ].filter(Boolean)
      return pieces.join(' · ') || `${auditDocLabel(log.doc_type)} · ${log.doc_no || log.doc_id || '未命名对象'}`
    }
  }
}

export function auditTargetLabel(log: AuditLog) {
  return `${auditDocLabel(log.doc_type)} · ${log.doc_no || log.doc_id || '未命名对象'}`
}

function formatAuditSettlementStatus(status: string) {
  return settlementStatusLabel(status)
}

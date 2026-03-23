import type { AdjustLineDraft, CountLineDraft, PartyForm, PricedLineDraft, ProductForm } from './types'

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

export function badgeColor(status?: string) {
  switch (status) {
    case 'COMPLETED':
      return 'bg-emerald-500/15 text-emerald-200 border-emerald-400/20'
    case 'PENDING_REVIEW':
      return 'bg-amber-500/15 text-amber-200 border-amber-400/20'
    case 'CANCELED':
      return 'bg-rose-500/15 text-rose-200 border-rose-400/20'
    default:
      return 'bg-white/10 text-white/70 border-white/10'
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

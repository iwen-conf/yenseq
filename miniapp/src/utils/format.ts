export function money(cents: any) {
  const value = Number(cents || 0) / 100
  return '¥' + value.toFixed(2)
}

export function dateTime(value: any) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return date.getFullYear() + '-' + pad(date.getMonth() + 1) + '-' + pad(date.getDate()) + ' ' + pad(date.getHours()) + ':' + pad(date.getMinutes())
}

export function statusText(status: any) {
  const key = String(status || '').toLowerCase()
  const map: Record<string, string> = {
    draft: '草稿',
    pending: '待处理',
    pending_review: '待审核',
    submitted: '已提交',
    approved: '已通过',
    rejected: '已驳回',
    cancelled: '已取消',
    canceled: '已取消',
    completed: '已完成',
    allocating: '待分配',
    allocated: '已分配',
    shipped: '已发运',
    received: '已收货',
    unpaid: '未付款',
    paid: '已付款',
    active: '启用',
    inactive: '停用',
    in_stock: '在库',
    assigned: '领用中',
    under_repair: '维修中',
    retired: '已报废',
    returned: '已归还',
  }
  return map[key] || status || '-'
}

export function stockMovementTypeText(type: any) {
  const key = String(type || '').toLowerCase()
  const map: Record<string, string> = {
    inbound_purchase: '采购入库',
    outbound_sale: '销售出库',
    outbound_purchase_return: '采购退货出库',
    inbound_sales_return: '销售退货入库',
    count_correction: '盘点修正',
    adjust_up: '调整增加',
    adjust_down: '调整减少',
    store_transfer_out: '门店调拨出库',
    store_transfer_in: '门店调拨入库',
    stock_damage: '库存报损',
  }
  return map[key] || type || '-'
}

function pad(n: number) {
  return String(n).padStart(2, '0')
}

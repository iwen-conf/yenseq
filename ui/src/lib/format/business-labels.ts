type Tone = 'neutral' | 'info' | 'success' | 'warning' | 'danger' | 'muted'

type PillMap = Record<string, { label: string; tone?: Tone }>

const DOCUMENT_TYPE_LABELS: Record<string, string> = {
  purchaseinbound: '采购入库',
  purchasereturn: '采购退货',
  salesoutbound: '销售出库',
  salesreturn: '销售退货',
  stockcount: '盘点单',
  stockadjust: '调整单',
}

const DOCUMENT_TYPE_VALUES: Record<string, string> = {
  purchaseinbound: 'PurchaseInbound',
  采购入库: 'PurchaseInbound',
  purchasereturn: 'PurchaseReturn',
  采购退货: 'PurchaseReturn',
  salesoutbound: 'SalesOutbound',
  销售出库: 'SalesOutbound',
  salesreturn: 'SalesReturn',
  销售退货: 'SalesReturn',
  stockcount: 'StockCount',
  盘点单: 'StockCount',
  盘点: 'StockCount',
  stockadjust: 'StockAdjust',
  调整单: 'StockAdjust',
  调整: 'StockAdjust',
}

const STOCK_MOVEMENT_TYPE_LABELS: Record<string, string> = {
  inboundpurchase: '采购入库',
  outboundsale: '销售出库',
  outboundpurchasereturn: '采购退货出库',
  inboundsalesreturn: '销售退货入库',
  countcorrection: '盘点修正',
  adjustup: '调整增加',
  adjustdown: '调整减少',
  storetransferout: '门店调拨出库',
  storetransferin: '门店调拨入库',
  stockdamage: '库存报损',
}

const BUSINESS_OBJECT_TYPE_LABELS: Record<string, string> = {
  ...DOCUMENT_TYPE_LABELS,
  orderrequest: '订货申请',
  storetransfer: '门店调拨',
  stockdamage: '库存报损',
  adhocpurchase: '临时采购',
  asset: '资产',
  assetrepair: '资产维修',
  assetscrap: '资产报废',
  assetclaim: '资产领用',
  product: '商品',
  warehouse: '仓库',
  supplier: '供应商',
  customer: '客户',
  user: '成员账号',
  settlementledger: '结算台账',
  settlementtransaction: '收付款流水',
  workflowtask: '审批任务',
  freightrecord: '运费记录',
}

const BUSINESS_OBJECT_TYPE_VALUES: Record<string, string> = {
  ...DOCUMENT_TYPE_VALUES,
  orderrequest: 'OrderRequest',
  订货申请: 'OrderRequest',
  订货单: 'OrderRequest',
  storetransfer: 'StoreTransfer',
  门店调拨: 'StoreTransfer',
  调拨单: 'StoreTransfer',
  stockdamage: 'StockDamage',
  库存报损: 'StockDamage',
  报损单: 'StockDamage',
  adhocpurchase: 'AdHocPurchase',
  临时采购: 'AdHocPurchase',
  asset: 'Asset',
  资产: 'Asset',
  product: 'Product',
  商品: 'Product',
  warehouse: 'Warehouse',
  仓库: 'Warehouse',
  supplier: 'Supplier',
  供应商: 'Supplier',
  customer: 'Customer',
  客户: 'Customer',
  user: 'User',
  成员账号: 'User',
  用户: 'User',
  settlementledger: 'SettlementLedger',
  结算台账: 'SettlementLedger',
  settlementtransaction: 'SettlementTransaction',
  收付款流水: 'SettlementTransaction',
  workflowtask: 'WorkflowTask',
  审批任务: 'WorkflowTask',
  freightrecord: 'FreightRecord',
  运费记录: 'FreightRecord',
}

export const STOCK_MOVEMENT_TYPE_PILL_MAP: PillMap = {
  inbound_purchase: { label: '采购入库', tone: 'success' },
  outbound_sale: { label: '销售出库', tone: 'danger' },
  outbound_purchase_return: { label: '采购退货出库', tone: 'danger' },
  inbound_sales_return: { label: '销售退货入库', tone: 'success' },
  count_correction: { label: '盘点修正', tone: 'warning' },
  adjust_up: { label: '调整增加', tone: 'success' },
  adjust_down: { label: '调整减少', tone: 'danger' },
  store_transfer_out: { label: '门店调拨出库', tone: 'danger' },
  store_transfer_in: { label: '门店调拨入库', tone: 'success' },
  stock_damage: { label: '库存报损', tone: 'danger' },
}

export function formatDocumentType(value: string | null | undefined): string {
  return formatBusinessLabel(value, DOCUMENT_TYPE_LABELS)
}

export function formatStockMovementType(value: string | null | undefined): string {
  return formatBusinessLabel(value, STOCK_MOVEMENT_TYPE_LABELS)
}

export function formatBusinessObjectType(value: string | null | undefined): string {
  return formatBusinessLabel(value, BUSINESS_OBJECT_TYPE_LABELS)
}

export function canonicalBusinessObjectType(value: string | null | undefined): string {
  const raw = (value ?? '').trim()
  if (!raw) return ''
  return BUSINESS_OBJECT_TYPE_VALUES[normalizeBusinessKey(raw)] ?? raw
}

function formatBusinessLabel(value: string | null | undefined, labels: Record<string, string>): string {
  const raw = (value ?? '').trim()
  if (!raw) return '—'
  return labels[normalizeBusinessKey(raw)] ?? raw
}

function normalizeBusinessKey(value: string): string {
  return value.replace(/[\s_-]+/g, '').toLowerCase()
}

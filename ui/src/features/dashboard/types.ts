export type BIDimension = 'store' | 'region' | 'time' | 'product' | 'category' | 'supplier' | 'customer'
export type BIBucket = 'day' | 'week' | 'month'

export interface BISeriesPoint {
  key: string
  label: string
  bucket?: string
  value_cents?: number
  qty?: number
  count?: number
}

export interface BISeriesResponse {
  group_by: BIDimension
  bucket?: BIBucket
  from: string
  to: string
  series: BISeriesPoint[]
  scope_mode: string
  store_ids?: string[]
  org_node_ids?: string[]
}

export interface UserScopeItem {
  id: string
  name: string
}

export interface UserScopeResponse {
  mode: string
  base_role: string
  store_ids: string[]
  org_node_ids: string[]
  stores: UserScopeItem[]
}

export interface DashboardMetrics {
  pending_review_count: number
  completed_document_count: number
  inventory_sku_count: number
  inventory_qty_total: number
  purchase_amount_30d_cents: number
  sales_amount_30d_cents: number
  gross_profit_30d_cents: number
  receivable_outstanding_cents: number
  payable_outstanding_cents: number
  low_stock_count: number
}

export interface DashboardHotProduct {
  product_id: string
  product_name: string
  sold_qty: number
  sales_amount_cents: number
  gross_profit_cents: number
}

export interface DashboardAlert {
  type: string
  severity: 'info' | 'warning' | 'error'
  title: string
  message: string
  entity_type: string
  entity_id: string
  occurred_at: string
}

export interface FreightSummaryRow {
  key: string
  biz_type: string
  biz_id: string
  count: number
  total_amount_cents: number
  unpaid_amount_cents: number
}

import type { ImportSummary } from '../api'

export type TabKey =
  | 'dashboard'
  | 'chat'
  | 'purchase'
  | 'purchaseReturns'
  | 'sales'
  | 'salesReturns'
  | 'counts'
  | 'adjusts'
  | 'inventory'
  | 'masterdata'
  | 'settlement'
  | 'console'
  | 'team'
  | 'audit'

export type MasterTabKey = 'products' | 'suppliers' | 'customers'
export type ImportTriggerSource = 'standard' | 'repair-input'
export type ImportFlowMode = 'initial' | 'repair'
export type LatestImportReport = {
  kind: MasterTabKey
  summary: ImportSummary
  mode: ImportFlowMode
  sourceFileName: string
  previousFailedCount: number
  repairRound: number
}

export type PricedLineDraft = { product_name: string; qty: string; unit_price: string }
export type CountLineDraft = { product_name: string; count_qty: string }
export type AdjustLineDraft = { product_name: string; qty_delta: string }
export type ReturnLineDraft = { source_line_id: string; product_name: string; max_qty: number; qty: string }

export type ProductForm = {
  id: string
  name: string
  sku_code: string
  barcode: string
  category_name: string
  unit_name: string
  default_purchase_price: string
  default_sale_price: string
  default_tax_rate: string
  low_stock_threshold: string
  status: string
}

export type PartyForm = {
  id: string
  name: string
  contact_name: string
  phone: string
  email: string
  address: string
  tax_no: string
  payment_term_days: string
  status: string
}

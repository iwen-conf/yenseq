/**
 * 后端 DTO 对齐（snake_case）。
 * 后端使用 `_cents` 表示金额、`_bps` 表示基点，时间为 RFC3339 UTC。
 */

export type UserRole =
  | 'owner'
  | 'admin'
  | 'buyer'
  | 'seller'
  | 'warehouse_clerk'
  | 'auditor'
  | 'store_clerk'
  | 'store_manager'
  | 'product_lead'
  | 'operations_lead'
  | 'supply_chain_lead'

export type UserStatus = 'active' | 'inactive'

export interface User {
  id: string
  status: UserStatus | string
  email: string
  nickname: string
  role: UserRole | string
  auth_provider?: string
  oidc_subject?: string
  created_at: string
}

export interface AuthOptions {
  oidc_enabled: boolean
}

export interface AuthTokens {
  access_token: string
  refresh_token: string
  access_token_expires: number
  refresh_token_expires: number
  user: User
}

export interface RefreshedAccess {
  access_token: string
  access_token_expires: number
}

export interface LoginPayload {
  email: string
  password: string
}

export interface RegisterPayload {
  email: string
  password: string
  nickname?: string
}

/**
 * 后端 /auth/oidc/callback 会把这些字段写入 fragment（#）。
 * 注意：这是 URL fragment 而非响应体，字段为 camelCase。
 */
export interface OIDCCallbackFragment {
  accessToken?: string
  refreshToken?: string
  expiresIn?: string
  next?: string
  errorMessage?: string
}

/**
 * 与后端 `AdminConsolePermissionProfile` 对齐。
 * 这里用 `Record<PermissionKey, boolean>` 呈现，避免大量单字段拷贝。
 */
export type PermissionKey =
  | 'review_documents'
  | 'create_documents'
  | 'submit_documents'
  | 'create_purchase_documents'
  | 'create_sales_documents'
  | 'create_inventory_documents'
  | 'submit_purchase_documents'
  | 'submit_sales_documents'
  | 'submit_inventory_documents'
  | 'create_purchase_inbound'
  | 'submit_purchase_inbound'
  | 'create_purchase_return'
  | 'submit_purchase_return'
  | 'create_sales_outbound'
  | 'submit_sales_outbound'
  | 'create_sales_return'
  | 'submit_sales_return'
  | 'create_stock_count'
  | 'submit_stock_count'
  | 'create_stock_adjust'
  | 'submit_stock_adjust'
  | 'edit_purchase_price'
  | 'edit_sales_price'
  | 'review_purchase_inbound'
  | 'cancel_purchase_inbound'
  | 'review_purchase_return'
  | 'cancel_purchase_return'
  | 'review_sales_outbound'
  | 'cancel_sales_outbound'
  | 'review_sales_return'
  | 'cancel_sales_return'
  | 'review_stock_count'
  | 'cancel_stock_count'
  | 'review_stock_adjust'
  | 'cancel_stock_adjust'
  | 'manage_master_data'
  | 'export_reports'
  | 'cancel_documents'
  | 'view_settlement'
  | 'manage_settlement'
  | 'view_audit'
  | 'manage_users'

export type PermissionProfile = Partial<Record<PermissionKey, boolean>>

export interface AdminConsoleAlerts {
  low_stock_enabled: boolean
  pending_review_enabled: boolean
  settlement_overdue_enabled: boolean
  settlement_overdue_grace_days: number
}

export interface AdminConsolePermissionMatrix {
  owner: PermissionProfile
  admin: PermissionProfile
  buyer: PermissionProfile
  seller: PermissionProfile
  warehouse_clerk: PermissionProfile
  auditor: PermissionProfile
  store_clerk?: PermissionProfile
  store_manager?: PermissionProfile
  product_lead?: PermissionProfile
  operations_lead?: PermissionProfile
  supply_chain_lead?: PermissionProfile
}

export interface AdminConsoleSettings {
  permissions: AdminConsolePermissionMatrix
  alerts: AdminConsoleAlerts
  updated_by: string
  updated_at: string
}

/** 通用主数据状态。后端实际取值 active/inactive，但保留 string 兼容历史值。 */
export type MasterDataStatus = 'active' | 'inactive' | string

export type ProductTaxMode = 'EXCLUSIVE' | 'INCLUSIVE'

export interface Product {
  id: string
  status: MasterDataStatus
  name: string
  sku_code: string
  barcode: string
  category_name: string
  unit_name: string
  default_purchase_price_cents: number
  default_sale_price_cents: number
  /** 税率以基点（万分之一）表示，0~10000。 */
  default_tax_rate_bps: number
  tax_mode: ProductTaxMode | string
  low_stock_threshold: number
  created_at: string
  updated_at: string
}

export interface ProductWritePayload {
  name: string
  sku_code: string
  barcode: string
  category_name: string
  unit_name: string
  default_purchase_price_cents: number
  default_sale_price_cents: number
  default_tax_rate_bps: number
  tax_mode: ProductTaxMode | string
  low_stock_threshold: number
  status: MasterDataStatus
}

interface PartyBase {
  id: string
  status: MasterDataStatus
  name: string
  contact_name: string
  phone: string
  email: string
  address: string
  tax_no: string
  payment_term_days: number
  created_at: string
  updated_at: string
}

export type Supplier = PartyBase
export type Customer = PartyBase

export interface PartyWritePayload {
  name: string
  contact_name: string
  phone: string
  email: string
  address: string
  tax_no: string
  payment_term_days: number
  status: MasterDataStatus
}

export interface Warehouse {
  id: string
  status: MasterDataStatus
  name: string
  remark: string
  created_at: string
  updated_at: string
}

export type ImportAction = 'CREATED' | 'UPDATED' | 'FAILED' | 'SKIPPED'

export interface ImportResultItem {
  row_no: number
  action: ImportAction | string
  name: string
  message: string
  cells?: Record<string, string>
}

export interface ImportSummary {
  created_count: number
  updated_count: number
  failed_count: number
  skipped_count: number
  total_rows: number
  items: ImportResultItem[]
}

export interface InventoryItem {
  warehouse_id: string
  product_id: string
  product_name: string
  on_hand_qty: number
}

export interface InventoryQuery {
  warehouse_id: string
  items: InventoryItem[]
}

export interface StockMovement {
  id: string
  movement_type: string
  warehouse_id: string
  product_id: string
  qty_delta: number
  unit_cost_cents: number
  doc_type: string
  doc_id: string
  doc_no: string
  occurred_at: string
  created_by: string
  created_at: string
}

/** 后端 list 接口统一使用 `{ items }` 包装。 */
export interface ListEnvelope<T> {
  items: T[]
}

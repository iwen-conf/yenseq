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
  wechat_bound?: boolean
  created_at: string
}

export interface UserCreatePayload {
  email: string
  nickname: string
  password: string
  role: UserRole | string
}

export interface UserRolePayload {
  role: UserRole | string
}

export interface UserStatusPayload {
  status: UserStatus | string
}

export interface UserPasswordPayload {
  password: string
}

export interface AuthOptions {
  oidc_enabled: boolean
  onepasskey_enabled?: boolean
  onepasskey_available?: boolean
  wechat_login_enabled?: boolean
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
  message?: string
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
  updated_by_name?: string
  updated_at: string
}

export type AIProtocol = 'response' | 'chat' | 'anthropic'

export interface AISettings {
  protocol: AIProtocol
  base_url: string
  api_key: string
  model: string
  updated_by: string
  updated_at: string
}

export interface AIModel {
  id: string
}

export interface AIModelList {
  models: AIModel[]
}

export interface OnePassKeyHeaderSettings {
  user_id: string
  user_role: string
  device_id: string
}

export interface OnePassKeyRoleMapping {
  admin: UserRole | string
  normal: UserRole | string
  first_user: UserRole | string
}

export interface OnePassKeySettings {
  enabled: boolean
  headers: OnePassKeyHeaderSettings
  role_mapping: OnePassKeyRoleMapping
  subject_prefix: string
  email_domain: string
  updated_by: string
  updated_at: string
}

export interface NexusActivationStatus {
  enabled: boolean
  configured: boolean
  activated: boolean
  verifiable: boolean
  server_url: string
  project_slug: string
  component_slug: string
  public_key_pem: string
  allow_system_trust: boolean
  pinned_spki_hashes: string[]
  license_key_suffix: string
  state: string
  expires_at: string
  last_checked_at: string
  error_code: string
  error_message: string
  updated_by: string
  updated_by_name?: string
  updated_at: string
}

export interface NexusActivationPayload {
  code: string
  organization: string
  email?: string
}

export interface NexusActivationSettings {
  enabled: boolean
  server_url: string
  public_key_pem: string
  project_slug: string
  component_slug: string
  allow_system_trust: boolean
  pinned_spki_hashes: string[]
}

export interface AuditLog {
  id: string
  action: string
  doc_type: string
  doc_id: string
  doc_no: string
  actor_id: string
  actor_name?: string
  detail?: unknown
  created_at: string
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

export interface SupplierProduct {
  id: string
  supplier_id: string
  supplier_name: string
  product_id: string
  product_name: string
  supplier_sku: string
  status: MasterDataStatus
  is_primary: boolean
  price_cents: number
  tax_rate_bps: number
  min_order_qty: number
  lead_days: number
  delivery_weekdays: string
  cutoff_time: string
  valid_from?: string
  valid_to?: string
  created_at: string
  updated_at: string
}

export interface SupplierProductWritePayload {
  id?: string
  product_id: string
  product_name?: string
  supplier_sku: string
  status: MasterDataStatus
  is_primary: boolean
  price_cents: number
  tax_rate_bps: number
  min_order_qty: number
  lead_days: number
  delivery_weekdays: string
  cutoff_time: string
  valid_from?: string
  valid_to?: string
}

export interface Warehouse {
  id: string
  status: MasterDataStatus
  name: string
  remark: string
  created_at: string
  updated_at: string
}

export interface WarehouseWritePayload {
  name: string
  remark?: string
  status: MasterDataStatus
}

export interface Store {
  id: string
  org_node_id: string
  parent_org_node_id?: string
  warehouse_id: string
  warehouse_name: string
  code: string
  name: string
  contact: string
  address: string
  timezone: string
  status: MasterDataStatus
  created_at: string
  updated_at: string
}

export interface StoreWritePayload {
  code: string
  name: string
  parent_org_node_id?: string
  warehouse_id: string
  contact?: string
  address?: string
  timezone?: string
  status: MasterDataStatus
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

export type BusinessDocumentStatus = 'DRAFT' | 'PENDING_REVIEW' | 'COMPLETED' | 'CANCELED' | string

export interface BusinessDocumentBase {
  id: string
  no: string
  status: BusinessDocumentStatus
  warehouse_id: string
  warehouse_name: string
  store_id?: string
  org_node_id?: string
  occurred_at: string
  remark: string
  evidence_attachments?: string[]
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
}

export interface AmountDocumentBase extends BusinessDocumentBase {
  amount_excl_tax_cents: number
  amount_tax_cents: number
  amount_total_cents: number
  due_at: string
  freight_summary?: Record<string, unknown>
}

export interface AmountDocumentLineBase {
  id: string
  product_id: string
  product_name: string
  qty: number
  unit_price_cents: number
  tax_mode: string
  tax_rate_bps: number
  line_subtotal_cents: number
  line_tax_cents: number
  line_total_cents: number
  created_at: string
}

export interface PurchaseInboundLine extends AmountDocumentLineBase {
  purchase_inbound_id: string
}

export interface PurchaseInbound extends AmountDocumentBase {
  supplier_id: string
  supplier_name: string
  lines?: PurchaseInboundLine[]
}

export interface PurchaseReturnLine extends AmountDocumentLineBase {
  purchase_return_id: string
  source_line_id: string
}

export interface PurchaseReturn extends AmountDocumentBase {
  source_doc_type: string
  source_doc_id: string
  source_doc_no: string
  supplier_id: string
  supplier_name: string
  lines?: PurchaseReturnLine[]
}

export interface SalesOutboundLine extends AmountDocumentLineBase {
  sales_outbound_id: string
  unit_cost_cents: number
  line_cost_cents: number
  line_gross_profit_cents: number
}

export interface SalesOutbound extends AmountDocumentBase {
  customer_id: string
  customer_name: string
  lines?: SalesOutboundLine[]
}

export interface SalesReturnLine extends AmountDocumentLineBase {
  sales_return_id: string
  source_line_id: string
  unit_cost_cents: number
  line_cost_cents: number
}

export interface SalesReturn extends AmountDocumentBase {
  source_doc_type: string
  source_doc_id: string
  source_doc_no: string
  customer_id: string
  customer_name: string
  lines?: SalesReturnLine[]
}

export interface StockCountLine {
  id: string
  stock_count_id: string
  product_id: string
  product_name: string
  count_qty: number
  snapshot_qty: number
  difference_qty: number
  created_at: string
}

export interface StockCount extends BusinessDocumentBase {
  lines?: StockCountLine[]
}

export interface StockAdjustLine {
  id: string
  stock_adjust_id: string
  product_id: string
  product_name: string
  qty_delta: number
  created_at: string
}

export interface StockAdjust extends BusinessDocumentBase {
  reason: string
  lines?: StockAdjustLine[]
}

export type BusinessDocument =
  | PurchaseInbound
  | PurchaseReturn
  | SalesOutbound
  | SalesReturn
  | StockCount
  | StockAdjust

export type BusinessDocumentLine =
  | PurchaseInboundLine
  | PurchaseReturnLine
  | SalesOutboundLine
  | SalesReturnLine
  | StockCountLine
  | StockAdjustLine

export interface PriceDocumentLinePayload {
  product_id?: string
  product_code?: string
  product_name: string
  qty: number
  unit_price_cents: number
}

export interface ReturnDocumentLinePayload {
  source_line_id: string
  qty: number
}

export interface PurchaseInboundCreatePayload {
  supplier_name: string
  remark: string
  occurred_at?: string
  evidence_attachments?: string[]
  lines: PriceDocumentLinePayload[]
}

export interface PurchaseReturnCreatePayload {
  source_doc_id: string
  remark: string
  occurred_at?: string
  lines: ReturnDocumentLinePayload[]
}

export interface SalesOutboundCreatePayload {
  customer_name: string
  remark: string
  occurred_at?: string
  lines: PriceDocumentLinePayload[]
}

export interface SalesReturnCreatePayload {
  source_doc_id: string
  remark: string
  occurred_at?: string
  lines: ReturnDocumentLinePayload[]
}

export interface StockCountLinePayload {
  product_id?: string
  product_code?: string
  product_name: string
  count_qty: number
}

export interface StockCountCreatePayload {
  remark: string
  occurred_at?: string
  evidence_attachments?: string[]
  lines: StockCountLinePayload[]
}

export interface StockAdjustLinePayload {
  product_id?: string
  product_code?: string
  product_name: string
  qty_delta: number
}

export interface StockAdjustCreatePayload {
  reason: string
  remark: string
  occurred_at?: string
  evidence_attachments?: string[]
  lines: StockAdjustLinePayload[]
}

export type BusinessDocumentCreatePayload =
  | PurchaseInboundCreatePayload
  | PurchaseReturnCreatePayload
  | SalesOutboundCreatePayload
  | SalesReturnCreatePayload
  | StockCountCreatePayload
  | StockAdjustCreatePayload

export interface SettlementLedger {
  id: string
  direction: 'RECEIVABLE' | 'PAYABLE' | string
  counterparty_type: 'CUSTOMER' | 'SUPPLIER' | string
  counterparty_id: string
  counterparty_name: string
  source_doc_type: string
  source_doc_id: string
  source_doc_no: string
  currency: string
  amount_due_cents: number
  amount_settled_cents: number
  amount_outstanding_cents: number
  status: string
  due_at: string
  occurred_at: string
  last_settled_at: string
  created_by: string
  created_at: string
  updated_at: string
}

export interface SettlementTransaction {
  id: string
  ledger_id: string
  direction: string
  amount_cents: number
  occurred_at: string
  remark: string
  attachments?: string[]
  created_by: string
  created_at: string
}

export interface SettlementCounterpartySummary {
  counterparty_id: string
  counterparty_name: string
  open_ledger_count: number
  receivable_open_ledger_count: number
  payable_open_ledger_count: number
  amount_due_cents: number
  amount_settled_cents: number
  amount_outstanding_cents: number
  receivable_due_cents: number
  receivable_settled_cents: number
  receivable_outstanding_cents: number
  payable_due_cents: number
  payable_settled_cents: number
  payable_outstanding_cents: number
  net_outstanding_cents: number
}

/** 后端 list 接口统一使用 `{ items }` 包装。 */
export interface ListEnvelope<T> {
  items: T[]
}

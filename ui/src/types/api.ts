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
}

export interface AdminConsoleSettings {
  permissions: AdminConsolePermissionMatrix
  alerts: AdminConsoleAlerts
  updated_by: string
  updated_at: string
}

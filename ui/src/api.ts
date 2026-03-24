import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

const ACCESS_TOKEN_KEY = 'cloudpsi_access_token'
const REFRESH_TOKEN_KEY = 'cloudpsi_refresh_token'

export type User = {
  id: string
  status: string
  email: string
  nickname: string
  role: string
  created_at: string
}

export type AdminConsolePermissionProfile = {
  review_documents: boolean
  create_documents: boolean
  submit_documents: boolean
  create_purchase_documents: boolean
  create_sales_documents: boolean
  create_inventory_documents: boolean
  submit_purchase_documents: boolean
  submit_sales_documents: boolean
  submit_inventory_documents: boolean
  create_purchase_inbound: boolean
  submit_purchase_inbound: boolean
  create_purchase_return: boolean
  submit_purchase_return: boolean
  create_sales_outbound: boolean
  submit_sales_outbound: boolean
  create_sales_return: boolean
  submit_sales_return: boolean
  create_stock_count: boolean
  submit_stock_count: boolean
  create_stock_adjust: boolean
  submit_stock_adjust: boolean
  edit_purchase_price: boolean
  edit_sales_price: boolean
  review_purchase_inbound: boolean
  cancel_purchase_inbound: boolean
  review_purchase_return: boolean
  cancel_purchase_return: boolean
  review_sales_outbound: boolean
  cancel_sales_outbound: boolean
  review_sales_return: boolean
  cancel_sales_return: boolean
  review_stock_count: boolean
  cancel_stock_count: boolean
  review_stock_adjust: boolean
  cancel_stock_adjust: boolean
  manage_master_data: boolean
  export_reports: boolean
  cancel_documents: boolean
  view_settlement: boolean
  manage_settlement: boolean
  view_audit: boolean
  manage_users: boolean
}

export type AdminConsolePermissionMatrix = {
  owner: AdminConsolePermissionProfile
  admin: AdminConsolePermissionProfile
  buyer: AdminConsolePermissionProfile
  seller: AdminConsolePermissionProfile
  warehouse_clerk: AdminConsolePermissionProfile
  auditor: AdminConsolePermissionProfile
}

export type AdminConsoleAlertPolicy = {
  low_stock_enabled: boolean
  pending_review_enabled: boolean
  settlement_overdue_enabled: boolean
  settlement_overdue_grace_days: number
}

export type AdminConsoleSettings = {
  permissions: AdminConsolePermissionMatrix
  alerts: AdminConsoleAlertPolicy
  updated_by: string
  updated_at: string
}

export type ProductRecord = {
  id: string
  status: string
  name: string
  sku_code: string
  barcode: string
  category_name: string
  unit_name: string
  default_purchase_price_cents: number
  default_sale_price_cents: number
  default_tax_rate_bps: number
  tax_mode: string
  low_stock_threshold: number
  created_at: string
  updated_at: string
}

export type PartyRecord = {
  id: string
  status: string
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

export type ImportResultItem = {
  row_no: number
  action: string
  name?: string
  message: string
  cells?: Record<string, string>
}

export type ImportSummary = {
  created_count: number
  updated_count: number
  failed_count: number
  skipped_count: number
  total_rows: number
  items: ImportResultItem[]
}

export type WarehouseRecord = {
  id: string
  status: string
  name: string
  remark: string
  created_at: string
  updated_at: string
}

export type DashboardMetrics = {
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

export type DashboardHotProduct = {
  product_id: string
  product_name: string
  sold_qty: number
  sales_amount_cents: number
  gross_profit_cents: number
}

export type DashboardRecentDocument = {
  doc_type: string
  doc_id: string
  doc_no: string
  status: string
  counterparty_name: string
  occurred_at: string
}

export type DashboardOverview = {
  metrics: DashboardMetrics
  hot_products: DashboardHotProduct[]
  recent_documents: DashboardRecentDocument[]
}

export type DashboardTrendPoint = {
  date: string
  purchase_amount_cents: number
  sales_amount_cents: number
  gross_profit_cents: number
  purchase_doc_count: number
  sales_doc_count: number
}

export type DashboardAlert = {
  type: string
  severity: string
  title: string
  message: string
  entity_type: string
  entity_id: string
  occurred_at: string
}

export type Reply = {
  type: string
  text: string
  options?: { id: string; label: string }[]
}

export type Draft = {
  intent: string
  slots: Record<string, unknown>
  lines: Record<string, unknown>[]
  meta?: Record<string, unknown>
}

export type ConversationCommitResult = {
  doc_type: string
  doc_id: string
  doc_no: string
  status: string
}

export type InventoryItem = {
  warehouse_id: string
  product_id: string
  product_name: string
  on_hand_qty: number
}

export type StockMovement = {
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

export type PurchaseInboundLine = {
  id: string
  purchase_inbound_id: string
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

export type PurchaseInbound = {
  id: string
  no: string
  status: string
  supplier_id: string
  supplier_name: string
  warehouse_id: string
  warehouse_name: string
  amount_excl_tax_cents: number
  amount_tax_cents: number
  amount_total_cents: number
  due_at: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: PurchaseInboundLine[]
}

export type SalesOutboundLine = {
  id: string
  sales_outbound_id: string
  product_id: string
  product_name: string
  qty: number
  unit_price_cents: number
  unit_cost_cents: number
  tax_mode: string
  tax_rate_bps: number
  line_subtotal_cents: number
  line_tax_cents: number
  line_total_cents: number
  line_cost_cents: number
  line_gross_profit_cents: number
  created_at: string
}

export type SalesOutbound = {
  id: string
  no: string
  status: string
  customer_id: string
  customer_name: string
  warehouse_id: string
  warehouse_name: string
  amount_excl_tax_cents: number
  amount_tax_cents: number
  amount_total_cents: number
  due_at: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: SalesOutboundLine[]
}

export type PurchaseReturnLine = {
  id: string
  purchase_return_id: string
  source_line_id: string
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

export type PurchaseReturn = {
  id: string
  no: string
  status: string
  source_doc_type: string
  source_doc_id: string
  source_doc_no: string
  supplier_id: string
  supplier_name: string
  warehouse_id: string
  warehouse_name: string
  amount_excl_tax_cents: number
  amount_tax_cents: number
  amount_total_cents: number
  due_at: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: PurchaseReturnLine[]
}

export type SalesReturnLine = {
  id: string
  sales_return_id: string
  source_line_id: string
  product_id: string
  product_name: string
  qty: number
  unit_price_cents: number
  unit_cost_cents: number
  tax_mode: string
  tax_rate_bps: number
  line_subtotal_cents: number
  line_tax_cents: number
  line_total_cents: number
  line_cost_cents: number
  created_at: string
}

export type SalesReturn = {
  id: string
  no: string
  status: string
  source_doc_type: string
  source_doc_id: string
  source_doc_no: string
  customer_id: string
  customer_name: string
  warehouse_id: string
  warehouse_name: string
  amount_excl_tax_cents: number
  amount_tax_cents: number
  amount_total_cents: number
  due_at: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: SalesReturnLine[]
}

export type StockCountLine = {
  id: string
  stock_count_id: string
  product_id: string
  product_name: string
  count_qty: number
  snapshot_qty: number
  difference_qty: number
  created_at: string
}

export type StockCount = {
  id: string
  no: string
  status: string
  warehouse_id: string
  warehouse_name: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: StockCountLine[]
}

export type StockAdjustLine = {
  id: string
  stock_adjust_id: string
  product_id: string
  product_name: string
  qty_delta: number
  created_at: string
}

export type StockAdjust = {
  id: string
  no: string
  status: string
  warehouse_id: string
  warehouse_name: string
  reason: string
  occurred_at: string
  remark: string
  created_by: string
  created_at: string
  submitted_by: string
  submitted_at: string
  approved_by: string
  approved_at: string
  canceled_by: string
  canceled_at: string
  completed_at: string
  lines?: StockAdjustLine[]
}

export type AuditLog = {
  id: string
  action: string
  doc_type: string
  doc_id: string
  doc_no: string
  actor_id: string
  detail_json: string
  created_at: string
}

export type SettlementLedger = {
  id: string
  direction: string
  counterparty_type: string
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

export type SettlementTransaction = {
  id: string
  ledger_id: string
  direction: string
  idempotency_key?: string | null
  amount_cents: number
  occurred_at: string
  remark: string
  attachments?: string[]
  created_by: string
  created_at: string
}

export type SettlementAttachmentUploadResult = {
  url: string
  name: string
  size: number
}

export type CounterpartySummary = {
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

type Envelope<T> = {
  success: boolean
  code: string
  message?: string
  data: T
  error?: {
    code: string
    message: string
  }
}

type AuthResponse = {
  access_token: string
  refresh_token: string
  access_token_expires: number
  refresh_token_expires: number
  user: User
}

type AuthOptions = {
  oidc_enabled: boolean
}

export const api = axios.create({
  baseURL: API_BASE,
  timeout: 15000,
})

let refreshPromise: Promise<string> | null = null

api.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const status = error?.response?.status
    const originalRequest = error?.config as (typeof error.config & { _retry?: boolean }) | undefined
    const url = String(originalRequest?.url || '')
    const skipRefresh =
      url.includes('/auth/login') ||
      url.includes('/auth/register') ||
      url.includes('/auth/refresh') ||
      url.includes('/auth/oidc')

    if (status !== 401 || !originalRequest || originalRequest._retry || skipRefresh || !getRefreshToken()) {
      return Promise.reject(error)
    }

    originalRequest._retry = true

    try {
      if (!refreshPromise) {
        refreshPromise = refreshAccessToken()
      }
      const accessToken = await refreshPromise
      originalRequest.headers = originalRequest.headers || {}
      originalRequest.headers.Authorization = `Bearer ${accessToken}`
      return api(originalRequest)
    } catch (refreshError) {
      clearTokens()
      return Promise.reject(refreshError)
    } finally {
      refreshPromise = null
    }
  },
)

function unwrap<T>(data: Envelope<T>) {
  return data.data
}

export function getErrorMessage(error: unknown, fallback = '请求失败') {
  const axiosError = error as {
    response?: { data?: { error?: { message?: string }; message?: string } }
    message?: string
  }
  const message =
    axiosError?.response?.data?.error?.message ||
    axiosError?.response?.data?.message ||
    axiosError?.message ||
    fallback

  if (/idempotency-key/i.test(message)) {
    return '请求缺少必要信息，请刷新后再试'
  }

  return message
}

export function getErrorCode(error: unknown) {
  const axiosError = error as {
    response?: { data?: { error?: { code?: string }; code?: string } }
  }
  return axiosError?.response?.data?.error?.code || axiosError?.response?.data?.code || ''
}

export function getAccessToken() {
  return localStorage.getItem(ACCESS_TOKEN_KEY) || ''
}

export function getRefreshToken() {
  return localStorage.getItem(REFRESH_TOKEN_KEY) || ''
}

export function setTokens(access: string, refresh: string) {
  localStorage.setItem(ACCESS_TOKEN_KEY, access)
  localStorage.setItem(REFRESH_TOKEN_KEY, refresh)
}

export function clearTokens() {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

export function buildApiURL(path: string, query?: Record<string, string | number | boolean | null | undefined>) {
  const origin = typeof window !== 'undefined' ? window.location.origin : 'http://localhost'
  const normalizedBase = API_BASE.replace(/\/$/, '')
  const base = normalizedBase.startsWith('http')
    ? normalizedBase
    : `${origin}${normalizedBase.startsWith('/') ? '' : '/'}${normalizedBase}`
  const url = new URL(path.replace(/^\//, ''), `${base}/`)

  if (query) {
    Object.entries(query).forEach(([key, value]) => {
      if (value === undefined || value === null || value === '') {
        return
      }
      url.searchParams.set(key, String(value))
    })
  }

  return url.toString()
}

export function startOIDCLogin(redirect = '/') {
  window.location.href = buildApiURL('/auth/oidc/start', { redirect })
}

export function consumeOIDCCallback(hashValue: string) {
  const hash = hashValue.startsWith('#') ? hashValue.slice(1) : hashValue
  const params = new URLSearchParams(hash)
  const errorMessage = params.get('errorMessage') || params.get('error_message') || ''
  if (errorMessage) {
    throw new Error(errorMessage)
  }

  const accessToken = params.get('accessToken') || params.get('access_token') || ''
  const refreshToken = params.get('refreshToken') || params.get('refresh_token') || ''
  const expiresIn = Number(params.get('expiresIn') || params.get('expires_in') || '0')

  if (!accessToken || !refreshToken || expiresIn <= 0) {
    throw new Error('这次统一登录没有完成，请回到登录页再试一次')
  }

  setTokens(accessToken, refreshToken)
  return params.get('next') || '/'
}

export async function refreshAccessToken() {
  const refreshToken = getRefreshToken()
  if (!refreshToken) {
    throw new Error('缺少刷新令牌，请重新登录')
  }

  const res = await api.post<Envelope<{ access_token: string; refresh_token?: string }>>('/auth/refresh', {
    refresh_token: refreshToken,
  })
  const data = unwrap(res.data)
  setTokens(data.access_token, data.refresh_token || refreshToken)
  return data.access_token
}

export async function register(email: string, password: string, nickname: string) {
  const res = await api.post<Envelope<AuthResponse>>('/auth/register', { email, password, nickname })
  return unwrap(res.data)
}

export async function login(email: string, password: string) {
  const res = await api.post<Envelope<AuthResponse>>('/auth/login', { email, password })
  return unwrap(res.data)
}

export async function getAuthOptions() {
  const res = await api.get<Envelope<AuthOptions>>('/auth/options')
  return unwrap(res.data)
}

export async function getMe() {
  const res = await api.get<Envelope<User>>('/me')
  return unwrap(res.data)
}

export async function getDashboardOverview() {
  const res = await api.get<Envelope<DashboardOverview>>('/dashboard/overview')
  return unwrap(res.data)
}

export async function getDashboardTrends(days = 14) {
  const res = await api.get<Envelope<{ items: DashboardTrendPoint[] }>>('/dashboard/trends', {
    params: { days },
  })
  return unwrap(res.data).items
}

export async function getDashboardAlerts(limit = 12) {
  const res = await api.get<Envelope<{ items: DashboardAlert[] }>>('/dashboard/alerts', {
    params: { limit },
  })
  return unwrap(res.data).items
}

export async function exportDashboardOperationsReport(days = 30) {
  await downloadWorkbookFile('/dashboard/reports/operations/export', {
    days,
  }, `cloudpsi-dashboard-operations-report-${days}d.xlsx`)
}

export async function listWarehouses(keyword = '') {
  const res = await api.get<Envelope<{ items: WarehouseRecord[] }>>('/warehouses', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function listProducts(keyword = '') {
  const res = await api.get<Envelope<{ items: ProductRecord[] }>>('/products', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function createProduct(payload: {
  name: string
  sku_code?: string
  barcode?: string
  category_name?: string
  unit_name?: string
  default_purchase_price_cents?: number
  default_sale_price_cents?: number
  default_tax_rate_bps?: number
  tax_mode?: string
  low_stock_threshold?: number
  status?: string
}) {
  const res = await api.post<Envelope<ProductRecord>>('/products', payload)
  return unwrap(res.data)
}

export async function importProducts(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  const res = await api.post<Envelope<ImportSummary>>('/products/import', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return unwrap(res.data)
}

export async function downloadProductImportTemplate() {
  await downloadWorkbookFile('/products/import-template', {}, 'cloudpsi-products-import-template.xlsx')
}

export async function updateProduct(id: string, payload: {
  name: string
  sku_code?: string
  barcode?: string
  category_name?: string
  unit_name?: string
  default_purchase_price_cents?: number
  default_sale_price_cents?: number
  default_tax_rate_bps?: number
  tax_mode?: string
  low_stock_threshold?: number
  status?: string
}) {
  const res = await api.patch<Envelope<ProductRecord>>(`/products/${id}`, payload)
  return unwrap(res.data)
}

export async function listSuppliers(keyword = '') {
  const res = await api.get<Envelope<{ items: PartyRecord[] }>>('/suppliers', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function createSupplier(payload: {
  name: string
  contact_name?: string
  phone?: string
  email?: string
  address?: string
  tax_no?: string
  payment_term_days?: number
  status?: string
}) {
  const res = await api.post<Envelope<PartyRecord>>('/suppliers', payload)
  return unwrap(res.data)
}

export async function importSuppliers(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  const res = await api.post<Envelope<ImportSummary>>('/suppliers/import', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return unwrap(res.data)
}

export async function downloadSupplierImportTemplate() {
  await downloadWorkbookFile('/suppliers/import-template', {}, 'cloudpsi-suppliers-import-template.xlsx')
}

export async function updateSupplier(id: string, payload: {
  name: string
  contact_name?: string
  phone?: string
  email?: string
  address?: string
  tax_no?: string
  payment_term_days?: number
  status?: string
}) {
  const res = await api.patch<Envelope<PartyRecord>>(`/suppliers/${id}`, payload)
  return unwrap(res.data)
}

export async function listCustomers(keyword = '') {
  const res = await api.get<Envelope<{ items: PartyRecord[] }>>('/customers', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function createCustomer(payload: {
  name: string
  contact_name?: string
  phone?: string
  email?: string
  address?: string
  tax_no?: string
  payment_term_days?: number
  status?: string
}) {
  const res = await api.post<Envelope<PartyRecord>>('/customers', payload)
  return unwrap(res.data)
}

export async function importCustomers(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  const res = await api.post<Envelope<ImportSummary>>('/customers/import', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return unwrap(res.data)
}

export async function downloadCustomerImportTemplate() {
  await downloadWorkbookFile('/customers/import-template', {}, 'cloudpsi-customers-import-template.xlsx')
}

export async function updateCustomer(id: string, payload: {
  name: string
  contact_name?: string
  phone?: string
  email?: string
  address?: string
  tax_no?: string
  payment_term_days?: number
  status?: string
}) {
  const res = await api.patch<Envelope<PartyRecord>>(`/customers/${id}`, payload)
  return unwrap(res.data)
}

export async function listUsers(keyword = '') {
  const res = await api.get<Envelope<{ items: User[] }>>('/users', { params: { keyword } })
  return unwrap(res.data).items
}

export async function createUser(payload: {
  email: string
  nickname?: string
  password: string
  role: string
}) {
  const res = await api.post<Envelope<User>>('/users', payload)
  return unwrap(res.data)
}

export async function updateUserRole(id: string, role: string) {
  const res = await api.patch<Envelope<User>>(`/users/${id}/role`, { role })
  return unwrap(res.data)
}

export async function updateUserStatus(id: string, status: string) {
  const res = await api.patch<Envelope<User>>(`/users/${id}/status`, { status })
  return unwrap(res.data)
}

export async function resetUserPassword(id: string, password: string) {
  const res = await api.patch<Envelope<User>>(`/users/${id}/password`, { password })
  return unwrap(res.data)
}

export async function createConversation() {
  const res = await api.post<Envelope<{ conversation_id: string }>>('/conversations', {})
  return unwrap(res.data)
}

export async function sendMessage(conversationId: string, text: string) {
  const res = await api.post<Envelope<{ reply: Reply; draft: Draft }>>(`/conversations/${conversationId}/messages`, { text })
  return unwrap(res.data)
}

export async function commitConversation(conversationId: string) {
  const res = await api.post<Envelope<{ result: ConversationCommitResult }>>(`/conversations/${conversationId}/actions/commit`, {})
  return unwrap(res.data).result
}

export async function cancelConversation(conversationId: string) {
  const res = await api.post<Envelope<Record<string, never>>>(`/conversations/${conversationId}/actions/cancel`, {})
  return unwrap(res.data)
}

export async function getInventory(keyword = '') {
  const res = await api.get<Envelope<{ warehouse_id: string; items: InventoryItem[] }>>('/inventory', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data)
}

export async function getStockMovements(limit = 100, productId = '') {
  const res = await api.get<Envelope<{ items: StockMovement[] }>>('/stock-movements', {
    params: { limit, product_id: productId || undefined },
  })
  return unwrap(res.data).items
}

export async function exportInventorySummary(keyword = '') {
  await downloadWorkbookFile('/inventory/export', {
    keyword: keyword || undefined,
  }, 'cloudpsi-inventory-summary.xlsx')
}

export async function exportStockMovementWorkbook(limit = 1000, productId = '') {
  await downloadWorkbookFile('/stock-movements/export', {
    limit,
    product_id: productId || undefined,
  }, 'cloudpsi-stock-movements.xlsx')
}

export async function listPurchaseInbounds(status = '') {
  const res = await api.get<Envelope<{ items: PurchaseInbound[] }>>('/purchase-inbounds', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getPurchaseInbound(id: string) {
  const res = await api.get<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportPurchaseInbound(id: string) {
  await downloadWorkbookFile(`/purchase-inbounds/${id}/export`, {}, `cloudpsi-purchase-inbound-${id}.xlsx`)
}

export async function listPurchaseReturns(status = '') {
  const res = await api.get<Envelope<{ items: PurchaseReturn[] }>>('/purchase-returns', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getPurchaseReturn(id: string) {
  const res = await api.get<Envelope<PurchaseReturn>>(`/purchase-returns/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportPurchaseReturn(id: string) {
  await downloadWorkbookFile(`/purchase-returns/${id}/export`, {}, `cloudpsi-purchase-return-${id}.xlsx`)
}

export async function createPurchaseReturn(payload: {
  source_doc_id: string
  remark?: string
  occurred_at?: string
  lines?: Array<{ source_line_id: string; qty: number }>
}) {
  const res = await api.post<Envelope<PurchaseReturn>>('/purchase-returns', payload)
  return unwrap(res.data)
}

export async function submitPurchaseReturn(id: string) {
  const res = await api.post<Envelope<PurchaseReturn>>(`/purchase-returns/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approvePurchaseReturn(id: string) {
  const res = await api.post<Envelope<PurchaseReturn>>(`/purchase-returns/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelPurchaseReturn(id: string) {
  const res = await api.post<Envelope<PurchaseReturn>>(`/purchase-returns/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function createPurchaseInbound(payload: {
  supplier_name: string
  remark?: string
  occurred_at?: string
  lines: Array<{ product_name: string; qty: number; unit_price_cents: number }>
}) {
  const res = await api.post<Envelope<PurchaseInbound>>('/purchase-inbounds', payload)
  return unwrap(res.data)
}

export async function submitPurchaseInbound(id: string) {
  const res = await api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approvePurchaseInbound(id: string) {
  const res = await api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelPurchaseInbound(id: string) {
  const res = await api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function listSalesOutbounds(status = '') {
  const res = await api.get<Envelope<{ items: SalesOutbound[] }>>('/sales-outbounds', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getSalesOutbound(id: string) {
  const res = await api.get<Envelope<SalesOutbound>>(`/sales-outbounds/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportSalesOutbound(id: string) {
  await downloadWorkbookFile(`/sales-outbounds/${id}/export`, {}, `cloudpsi-sales-outbound-${id}.xlsx`)
}

export async function listSalesReturns(status = '') {
  const res = await api.get<Envelope<{ items: SalesReturn[] }>>('/sales-returns', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getSalesReturn(id: string) {
  const res = await api.get<Envelope<SalesReturn>>(`/sales-returns/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportSalesReturn(id: string) {
  await downloadWorkbookFile(`/sales-returns/${id}/export`, {}, `cloudpsi-sales-return-${id}.xlsx`)
}

export async function createSalesReturn(payload: {
  source_doc_id: string
  remark?: string
  occurred_at?: string
  lines?: Array<{ source_line_id: string; qty: number }>
}) {
  const res = await api.post<Envelope<SalesReturn>>('/sales-returns', payload)
  return unwrap(res.data)
}

export async function submitSalesReturn(id: string) {
  const res = await api.post<Envelope<SalesReturn>>(`/sales-returns/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approveSalesReturn(id: string) {
  const res = await api.post<Envelope<SalesReturn>>(`/sales-returns/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelSalesReturn(id: string) {
  const res = await api.post<Envelope<SalesReturn>>(`/sales-returns/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function createSalesOutbound(payload: {
  customer_name: string
  remark?: string
  occurred_at?: string
  lines: Array<{ product_name: string; qty: number; unit_price_cents: number }>
}) {
  const res = await api.post<Envelope<SalesOutbound>>('/sales-outbounds', payload)
  return unwrap(res.data)
}

export async function submitSalesOutbound(id: string) {
  const res = await api.post<Envelope<SalesOutbound>>(`/sales-outbounds/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approveSalesOutbound(id: string) {
  const res = await api.post<Envelope<SalesOutbound>>(`/sales-outbounds/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelSalesOutbound(id: string) {
  const res = await api.post<Envelope<SalesOutbound>>(`/sales-outbounds/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function listStockCounts(status = '') {
  const res = await api.get<Envelope<{ items: StockCount[] }>>('/stock-counts', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getStockCount(id: string) {
  const res = await api.get<Envelope<StockCount>>(`/stock-counts/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportStockCount(id: string) {
  await downloadWorkbookFile(`/stock-counts/${id}/export`, {}, `cloudpsi-stock-count-${id}.xlsx`)
}

export async function createStockCount(payload: {
  remark?: string
  occurred_at?: string
  lines: Array<{ product_name: string; count_qty: number }>
}) {
  const res = await api.post<Envelope<StockCount>>('/stock-counts', payload)
  return unwrap(res.data)
}

export async function submitStockCount(id: string) {
  const res = await api.post<Envelope<StockCount>>(`/stock-counts/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approveStockCount(id: string) {
  const res = await api.post<Envelope<StockCount>>(`/stock-counts/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelStockCount(id: string) {
  const res = await api.post<Envelope<StockCount>>(`/stock-counts/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function listStockAdjusts(status = '') {
  const res = await api.get<Envelope<{ items: StockAdjust[] }>>('/stock-adjusts', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getStockAdjust(id: string) {
  const res = await api.get<Envelope<StockAdjust>>(`/stock-adjusts/${id}`, {
    params: { _ts: Date.now() },
  })
  return unwrap(res.data)
}

export async function exportStockAdjust(id: string) {
  await downloadWorkbookFile(`/stock-adjusts/${id}/export`, {}, `cloudpsi-stock-adjust-${id}.xlsx`)
}

export async function createStockAdjust(payload: {
  reason: string
  remark?: string
  occurred_at?: string
  lines: Array<{ product_name: string; qty_delta: number }>
}) {
  const res = await api.post<Envelope<StockAdjust>>('/stock-adjusts', payload)
  return unwrap(res.data)
}

export async function submitStockAdjust(id: string) {
  const res = await api.post<Envelope<StockAdjust>>(`/stock-adjusts/${id}/submit`, {})
  return unwrap(res.data)
}

export async function approveStockAdjust(id: string) {
  const res = await api.post<Envelope<StockAdjust>>(`/stock-adjusts/${id}/approve`, {})
  return unwrap(res.data)
}

export async function cancelStockAdjust(id: string) {
  const res = await api.post<Envelope<StockAdjust>>(`/stock-adjusts/${id}/cancel`, {})
  return unwrap(res.data)
}

export async function listAuditLogs(docType = '') {
  const res = await api.get<Envelope<{ items: AuditLog[] }>>('/audit-logs', {
    params: { doc_type: docType || undefined },
  })
  return unwrap(res.data).items
}

export async function listReceivables(status = '') {
  const res = await api.get<Envelope<{ items: SettlementLedger[] }>>('/settlements/receivables', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function listPayables(status = '') {
  const res = await api.get<Envelope<{ items: SettlementLedger[] }>>('/settlements/payables', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function listSettlementTransactions(ledgerId: string) {
  const res = await api.get<Envelope<{ items: SettlementTransaction[] }>>('/settlements/transactions', {
    params: { ledger_id: ledgerId },
  })
  return unwrap(res.data).items
}

export async function uploadSettlementAttachment(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  const res = await api.post<Envelope<SettlementAttachmentUploadResult>>('/settlements/attachments', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return unwrap(res.data)
}

export async function registerReceipt(ledgerId: string, amountCents: number, remark: string, attachments: string[] = []) {
  const res = await api.post<Envelope<{ ledger: SettlementLedger; transaction: SettlementTransaction }>>(
    `/settlements/receivables/${ledgerId}/receipts`,
    { amount_cents: amountCents, remark, attachments },
    { headers: { 'Idempotency-Key': crypto.randomUUID() } },
  )
  return unwrap(res.data)
}

export async function registerPayment(ledgerId: string, amountCents: number, remark: string, attachments: string[] = []) {
  const res = await api.post<Envelope<{ ledger: SettlementLedger; transaction: SettlementTransaction }>>(
    `/settlements/payables/${ledgerId}/payments`,
    { amount_cents: amountCents, remark, attachments },
    { headers: { 'Idempotency-Key': crypto.randomUUID() } },
  )
  return unwrap(res.data)
}

export async function listCustomerReconciliation(keyword = '') {
  const res = await api.get<Envelope<{ items: CounterpartySummary[] }>>('/settlements/reconciliations/customers', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function listSupplierReconciliation(keyword = '') {
  const res = await api.get<Envelope<{ items: CounterpartySummary[] }>>('/settlements/reconciliations/suppliers', {
    params: { keyword: keyword || undefined },
  })
  return unwrap(res.data).items
}

export async function getAdminConsoleSettings() {
  const res = await api.get<Envelope<AdminConsoleSettings>>('/admin-console')
  return unwrap(res.data)
}

export async function updateAdminConsoleSettings(settings: AdminConsoleSettings) {
  const res = await api.patch<Envelope<AdminConsoleSettings>>('/admin-console', settings)
  return unwrap(res.data)
}

function parseDownloadFilename(contentDisposition?: string) {
  if (!contentDisposition) return ''
  const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i)
  if (utf8Match?.[1]) {
    return decodeURIComponent(utf8Match[1])
  }
  const basicMatch = contentDisposition.match(/filename="?([^"]+)"?/i)
  return basicMatch?.[1] || ''
}

function triggerFileDownload(blob: Blob, filename: string) {
  const objectUrl = window.URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = objectUrl
  anchor.download = filename
  document.body.append(anchor)
  anchor.click()
  anchor.remove()
  window.URL.revokeObjectURL(objectUrl)
}

async function downloadWorkbookFile(
  url: string,
  params: Record<string, string | number | boolean | undefined>,
  fallbackName: string,
) {
  const response = await api.get<Blob>(url, {
    params,
    responseType: 'blob',
  })
  const filename = parseDownloadFilename(response.headers['content-disposition']) || fallbackName
  const blob = response.data instanceof Blob
    ? response.data
    : new Blob([response.data], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
  triggerFileDownload(blob, filename)
}

export async function openSettlementAttachment(attachment: string) {
  if (/^https?:\/\//i.test(attachment)) {
    window.open(attachment, '_blank', 'noopener,noreferrer')
    return
  }

  const response = await api.get<Blob>(attachment, {
    responseType: 'blob',
  })
  const filename = parseDownloadFilename(response.headers['content-disposition']) || parseAttachmentName(attachment) || 'voucher'
  const blob = response.data instanceof Blob
    ? response.data
    : new Blob([response.data], { type: response.headers['content-type'] || 'application/octet-stream' })
  const objectUrl = window.URL.createObjectURL(blob)
  const preview = window.open(objectUrl, '_blank', 'noopener,noreferrer')
  if (!preview) {
    triggerFileDownload(blob, filename)
    return
  }
  window.setTimeout(() => window.URL.revokeObjectURL(objectUrl), 60_000)
}

async function downloadReconciliationWorkbook(kind: 'customers' | 'suppliers', keyword = '') {
  await downloadWorkbookFile(`/settlements/reconciliations/${kind}/export`, {
    keyword: keyword || undefined,
  }, `cloudpsi-${kind}-reconciliation.xlsx`)
}

export async function exportCustomerReconciliation(keyword = '') {
  await downloadReconciliationWorkbook('customers', keyword)
}

export async function exportSupplierReconciliation(keyword = '') {
  await downloadReconciliationWorkbook('suppliers', keyword)
}

function parseAttachmentName(raw: string) {
  try {
    const target = raw.startsWith('http') ? raw : `http://cloudpsi.local${raw}`
    const parsed = new URL(target)
    return parsed.searchParams.get('name') || ''
  } catch {
    return ''
  }
}

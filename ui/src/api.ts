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
  created_by: string
  created_at: string
}

export type CounterpartySummary = {
  counterparty_id: string
  counterparty_name: string
  open_ledger_count: number
  amount_due_cents: number
  amount_settled_cents: number
  amount_outstanding_cents: number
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

export async function listUsers(keyword = '') {
  const res = await api.get<Envelope<{ items: User[] }>>('/users', { params: { keyword } })
  return unwrap(res.data).items
}

export async function updateUserRole(id: string, role: string) {
  const res = await api.patch<Envelope<User>>(`/users/${id}/role`, { role })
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

export async function listPurchaseInbounds(status = '') {
  const res = await api.get<Envelope<{ items: PurchaseInbound[] }>>('/purchase-inbounds', {
    params: { status: status || undefined },
  })
  return unwrap(res.data).items
}

export async function getPurchaseInbound(id: string) {
  const res = await api.get<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}`)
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
  const res = await api.get<Envelope<SalesOutbound>>(`/sales-outbounds/${id}`)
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
  const res = await api.get<Envelope<StockCount>>(`/stock-counts/${id}`)
  return unwrap(res.data)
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
  const res = await api.get<Envelope<StockAdjust>>(`/stock-adjusts/${id}`)
  return unwrap(res.data)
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

export async function registerReceipt(ledgerId: string, amountCents: number, remark: string) {
  const res = await api.post<Envelope<{ ledger: SettlementLedger; transaction: SettlementTransaction }>>(
    `/settlements/receivables/${ledgerId}/receipts`,
    { amount_cents: amountCents, remark },
    { headers: { 'Idempotency-Key': crypto.randomUUID() } },
  )
  return unwrap(res.data)
}

export async function registerPayment(ledgerId: string, amountCents: number, remark: string) {
  const res = await api.post<Envelope<{ ledger: SettlementLedger; transaction: SettlementTransaction }>>(
    `/settlements/payables/${ledgerId}/payments`,
    { amount_cents: amountCents, remark },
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

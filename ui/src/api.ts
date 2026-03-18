import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'
const USER_STORAGE_KEY = 'cloudpsi_user'

export type UserProfile = {
  id: string
  email: string
  nickname: string
  role: string
  status?: string
  created_at?: string
}

export type MemberUser = UserProfile

export type AuthResult = {
  access_token: string
  refresh_token: string
  user: UserProfile
}

export type ChatReply = {
  type: string
  text: string
  options?: { id: string; label: string }[]
}

export type ConversationMessageResult = {
  reply: ChatReply
  draft: Record<string, unknown> | null
}

export type ConversationCommitResult = {
  result: { doc_no: string }
}

export type DocumentKind = 'purchase' | 'sales' | 'count' | 'adjust'

export type DocumentStatus = 'DRAFT' | 'PENDING_REVIEW' | 'COMPLETED' | 'CANCELED' | string

export type DocumentLine = {
  id: string
  product_id: string
  product_name: string
  qty?: number
  count_qty?: number
  qty_delta?: number
  snapshot_qty?: number
  difference_qty?: number
  unit_price_cents?: number
}

export type BusinessDocument = {
  id: string
  no: string
  status: DocumentStatus
  created_by?: string
  created_at?: string
  occurred_at?: string
  remark?: string
  supplier_name?: string
  customer_name?: string
  warehouse_name?: string
  reason?: string
  submitted_by?: string
  submitted_at?: string
  approved_by?: string
  approved_at?: string
  canceled_by?: string
  canceled_at?: string
  completed_at?: string
  lines?: DocumentLine[]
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

export type SettlementEntry = {
  id: string
  direction: 'RECEIVABLE' | 'PAYABLE'
  counterparty_name: string
  document_id: string
  document_no: string
  total_cents: number
  settled_cents: number
  balance_cents: number
  occurred_at: string
  status: string
}

export type PaymentRecord = {
  id: string
  direction: 'IN' | 'OUT'
  counterparty_name: string
  amount_cents: number
  occurred_at: string
  status: string
  ledger_id?: string
  document_no?: string
  remark?: string
}

export type SettlementSummary = {
  receivable_cents: number
  payable_cents: number
  received_cents: number
  paid_cents: number
  net_cash_cents: number
}

export type SettlementSnapshot = {
  source: 'api' | 'derived'
  summary: SettlementSummary
  receivables: SettlementEntry[]
  payables: SettlementEntry[]
  payments: PaymentRecord[]
}

const documentPathMap: Record<DocumentKind, string> = {
  purchase: '/purchase-inbounds',
  sales: '/sales-outbounds',
  count: '/stock-counts',
  adjust: '/stock-adjusts',
}

export function getAccessToken() {
  return localStorage.getItem('cloudpsi_access_token') || ''
}

export function getRefreshToken() {
  return localStorage.getItem('cloudpsi_refresh_token') || ''
}

export function setTokens(access: string, refresh: string) {
  localStorage.setItem('cloudpsi_access_token', access)
  localStorage.setItem('cloudpsi_refresh_token', refresh)
}

export function clearTokens() {
  localStorage.removeItem('cloudpsi_access_token')
  localStorage.removeItem('cloudpsi_refresh_token')
}

export function getStoredUser() {
  const raw = localStorage.getItem(USER_STORAGE_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as UserProfile
  } catch {
    localStorage.removeItem(USER_STORAGE_KEY)
    return null
  }
}

export function setStoredUser(user: UserProfile) {
  localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(user))
}

export function clearStoredUser() {
  localStorage.removeItem(USER_STORAGE_KEY)
}

export const api = axios.create({
  baseURL: API_BASE,
  timeout: 10000,
})

api.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error: unknown) => Promise.reject(new Error(extractErrorMessage(error))),
)

function unwrapData<T>(value: unknown): T {
  const payload = value as { data?: T } | T
  if (
    payload &&
    typeof payload === 'object' &&
    'data' in payload &&
    (payload as { data?: T }).data !== undefined
  ) {
    return (payload as { data: T }).data
  }
  return payload as T
}

function extractErrorMessage(error: unknown) {
  if (error instanceof Error && !axios.isAxiosError(error)) {
    return error.message
  }
  if (axios.isAxiosError(error)) {
    const payload = error.response?.data as
      | { error?: { message?: string }; message?: string }
      | undefined
    return payload?.error?.message || payload?.message || error.message || '请求失败'
  }
  return '请求失败'
}

function isFallbackEligible(status: number | undefined) {
  return status === 403 || status === 404 || status === 405 || status === 501
}

async function tryGetFirst<T>(paths: string[]): Promise<T | null> {
  for (const path of paths) {
    try {
      const res = await api.get(path)
      return unwrapData<T>(res.data)
    } catch (error: unknown) {
      if (axios.isAxiosError(error) && isFallbackEligible(error.response?.status)) {
        continue
      }
      throw error
    }
  }
  return null
}

function sumDocumentAmount(lines: DocumentLine[] | undefined) {
  if (!lines || lines.length === 0) return 0
  return lines.reduce((acc, line) => {
    const qty = Number(line.qty ?? 0)
    const unit = Number(line.unit_price_cents ?? 0)
    return acc + qty * unit
  }, 0)
}

export async function register(email: string, password: string, nickname: string) {
  const res = await api.post('/auth/register', { email, password, nickname })
  return unwrapData<AuthResult>(res.data)
}

export async function login(email: string, password: string) {
  const res = await api.post('/auth/login', { email, password })
  return unwrapData<AuthResult>(res.data)
}

export async function getCurrentUser() {
  const res = await api.get('/me')
  return unwrapData<UserProfile>(res.data)
}

export async function createConversation() {
  const res = await api.post('/conversations', {})
  return unwrapData<{ conversation_id: string }>(res.data)
}

export async function sendMessage(conversationId: string, text: string) {
  const res = await api.post(`/conversations/${conversationId}/messages`, { text })
  return unwrapData<ConversationMessageResult>(res.data)
}

export async function commitConversation(conversationId: string) {
  const res = await api.post(`/conversations/${conversationId}/actions/commit`, {})
  return unwrapData<ConversationCommitResult>(res.data)
}

export async function cancelConversation(conversationId: string) {
  const res = await api.post(`/conversations/${conversationId}/actions/cancel`, {})
  return unwrapData<Record<string, never>>(res.data)
}

export async function getInventory(keyword?: string) {
  const res = await api.get('/inventory', { params: { keyword: keyword || '' } })
  return unwrapData<{ warehouse_id: string; items: InventoryItem[] }>(res.data)
}

export async function listDocuments(kind: DocumentKind, status = '') {
  const path = documentPathMap[kind]
  const res = await api.get(path, { params: { status } })
  return unwrapData<{ items: BusinessDocument[] }>(res.data)
}

export async function getDocument(kind: DocumentKind, id: string) {
  const path = documentPathMap[kind]
  const res = await api.get(`${path}/${id}`)
  return unwrapData<BusinessDocument>(res.data)
}

export async function runDocumentAction(kind: DocumentKind, id: string, action: 'submit' | 'approve' | 'cancel') {
  const path = documentPathMap[kind]
  const res = await api.post(`${path}/${id}/${action}`, {})
  return unwrapData<BusinessDocument>(res.data)
}

export async function getStockMovements(limit = 200, productID = '') {
  const res = await api.get('/stock-movements', { params: { limit, product_id: productID } })
  return unwrapData<{ items: StockMovement[] }>(res.data)
}

export async function listAuditLogs(params: { docType?: string; docID?: string; actorID?: string; limit?: number }) {
  const res = await api.get('/audit-logs', {
    params: {
      doc_type: params.docType || '',
      doc_id: params.docID || '',
      actor_id: params.actorID || '',
      limit: params.limit || 100,
    },
  })
  return unwrapData<{ items: AuditLog[] }>(res.data)
}

export async function listMembers(keyword = '', limit = 100) {
  const res = await api.get('/users', { params: { keyword, limit } })
  return unwrapData<{ items: MemberUser[] }>(res.data)
}

export async function updateMemberRole(id: string, role: string) {
  const res = await api.patch(`/users/${id}/role`, { role })
  return unwrapData<MemberUser>(res.data)
}

function asItemArray<T>(value: unknown): T[] {
  if (Array.isArray(value)) return value as T[]
  if (value && typeof value === 'object' && Array.isArray((value as { items?: T[] }).items)) {
    return (value as { items: T[] }).items
  }
  return []
}

function asSettlementEntries(
  value: unknown,
  direction: 'RECEIVABLE' | 'PAYABLE',
): SettlementEntry[] {
  return asItemArray<Record<string, unknown>>(value).map((item, idx) => {
    const row = (item || {}) as Record<string, unknown>
    const total = Number(row.total_cents ?? row.amount_due_cents ?? row.amount_cents ?? 0)
    const settled = Number(row.settled_cents ?? row.amount_settled_cents ?? row.paid_cents ?? 0)
    return {
      id: String(row.id ?? `${direction.toLowerCase()}-${idx}`),
      direction,
      counterparty_name: String(row.counterparty_name ?? row.name ?? '-'),
      document_id: String(row.document_id ?? row.doc_id ?? row.source_doc_id ?? ''),
      document_no: String(row.document_no ?? row.doc_no ?? row.source_doc_no ?? '-'),
      total_cents: total,
      settled_cents: settled,
      balance_cents: Number(row.balance_cents ?? row.amount_outstanding_cents ?? total - settled),
      occurred_at: String(row.occurred_at ?? row.created_at ?? ''),
      status: String(row.status ?? 'OPEN'),
    }
  })
}

function asPayments(value: unknown, ledgers: SettlementEntry[]): PaymentRecord[] {
  const ledgerIndex = new Map(ledgers.map((entry) => [entry.id, entry]))
  return asItemArray<Record<string, unknown>>(value).map((item, idx) => {
    const row = (item || {}) as Record<string, unknown>
    const rawDirection = String(row.direction ?? row.type ?? 'IN').toUpperCase()
    const direction: 'IN' | 'OUT' =
      rawDirection === 'PAYMENT' || rawDirection === 'OUT' ? 'OUT' : 'IN'
    const ledgerID = row.ledger_id ? String(row.ledger_id) : undefined
    const ledger = ledgerID ? ledgerIndex.get(ledgerID) : undefined
    return {
      id: String(row.id ?? `payment-${idx}`),
      direction,
      counterparty_name: String(row.counterparty_name ?? ledger?.counterparty_name ?? row.name ?? '-'),
      amount_cents: Number(row.amount_cents ?? 0),
      occurred_at: String(row.occurred_at ?? row.created_at ?? ''),
      status: String(row.status ?? 'POSTED'),
      ledger_id: ledgerID,
      document_no: row.document_no ? String(row.document_no) : ledger?.document_no,
      remark: row.remark ? String(row.remark) : undefined,
    }
  })
}

async function buildDerivedSettlementSnapshot(): Promise<SettlementSnapshot> {
  const [sales, purchase] = await Promise.all([
    listDocuments('sales').then((r) => r.items).catch(() => [] as BusinessDocument[]),
    listDocuments('purchase').then((r) => r.items).catch(() => [] as BusinessDocument[]),
  ])

  const receivables: SettlementEntry[] = sales
    .filter((doc) => doc.status === 'COMPLETED')
    .map((doc) => {
      const total = sumDocumentAmount(doc.lines)
      return {
        id: `recv-${doc.id}`,
        direction: 'RECEIVABLE',
        counterparty_name: doc.customer_name || '-',
        document_id: doc.id,
        document_no: doc.no,
        total_cents: total,
        settled_cents: 0,
        balance_cents: total,
        occurred_at: doc.occurred_at || doc.created_at || '',
        status: 'OPEN',
      }
    })

  const payables: SettlementEntry[] = purchase
    .filter((doc) => doc.status === 'COMPLETED')
    .map((doc) => {
      const total = sumDocumentAmount(doc.lines)
      return {
        id: `pay-${doc.id}`,
        direction: 'PAYABLE',
        counterparty_name: doc.supplier_name || '-',
        document_id: doc.id,
        document_no: doc.no,
        total_cents: total,
        settled_cents: 0,
        balance_cents: total,
        occurred_at: doc.occurred_at || doc.created_at || '',
        status: 'OPEN',
      }
    })

  const receivableTotal = receivables.reduce((acc, item) => acc + item.balance_cents, 0)
  const payableTotal = payables.reduce((acc, item) => acc + item.balance_cents, 0)

  return {
    source: 'derived',
    summary: {
      receivable_cents: receivableTotal,
      payable_cents: payableTotal,
      received_cents: 0,
      paid_cents: 0,
      net_cash_cents: 0,
    },
    receivables,
    payables,
    payments: [],
  }
}

export async function getSettlementSnapshot(): Promise<SettlementSnapshot> {
  const [receivableRaw, payableRaw, paymentRaw] = await Promise.all([
    tryGetFirst<unknown>(['/settlements/receivables']),
    tryGetFirst<unknown>(['/settlements/payables']),
    tryGetFirst<unknown>(['/settlements/transactions']),
  ])

  const receivables = asSettlementEntries(receivableRaw, 'RECEIVABLE')
  const payables = asSettlementEntries(payableRaw, 'PAYABLE')
  const payments = asPayments(paymentRaw, [...receivables, ...payables])

  if (receivableRaw !== null || payableRaw !== null || paymentRaw !== null) {
    const received = payments
      .filter((item) => item.direction === 'IN')
      .reduce((sum, item) => sum + item.amount_cents, 0)
    const paid = payments
      .filter((item) => item.direction === 'OUT')
      .reduce((sum, item) => sum + item.amount_cents, 0)
    return {
      source: 'api',
      summary: {
        receivable_cents: receivables.reduce((sum, item) => sum + item.balance_cents, 0),
        payable_cents: payables.reduce((sum, item) => sum + item.balance_cents, 0),
        received_cents: received,
        paid_cents: paid,
        net_cash_cents: received - paid,
      },
      receivables,
      payables,
      payments,
    }
  }

  return buildDerivedSettlementSnapshot()
}

function buildIdempotencyKey(prefix: string) {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return `${prefix}-${crypto.randomUUID()}`
  }
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}

export async function registerReceipt(ledgerID: string, payload: { amount_cents: number; occurred_at?: string; remark?: string }) {
  const res = await api.post(
    `/settlements/receivables/${ledgerID}/receipts`,
    payload,
    { headers: { 'Idempotency-Key': buildIdempotencyKey(`receipt-${ledgerID}`) } },
  )
  return unwrapData<{ ledger: SettlementEntry; transaction: PaymentRecord }>(res.data)
}

export async function registerPayment(ledgerID: string, payload: { amount_cents: number; occurred_at?: string; remark?: string }) {
  const res = await api.post(
    `/settlements/payables/${ledgerID}/payments`,
    payload,
    { headers: { 'Idempotency-Key': buildIdempotencyKey(`payment-${ledgerID}`) } },
  )
  return unwrapData<{ ledger: SettlementEntry; transaction: PaymentRecord }>(res.data)
}

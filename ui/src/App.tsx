import { For, Show, createMemo, createSignal, onMount } from 'solid-js'
import {
  type AuditLog,
  type BusinessDocument,
  type DocumentKind,
  type InventoryItem,
  type MemberUser,
  type PaymentRecord,
  type SettlementEntry,
  type SettlementSnapshot,
  type StockMovement,
  type UserProfile,
  clearStoredUser,
  clearTokens,
  commitConversation,
  createConversation,
  getAccessToken,
  getCurrentUser,
  getDocument,
  getInventory,
  getStoredUser,
  listMembers,
  getSettlementSnapshot,
  getStockMovements,
  listAuditLogs,
  listDocuments,
  login,
  registerPayment,
  registerReceipt,
  register,
  runDocumentAction,
  sendMessage,
  setStoredUser,
  setTokens,
  updateMemberRole,
} from './api'

type PanelID = 'dashboard' | 'documents' | 'inventory' | 'settlement' | 'team' | 'assistant'
type ChatItem = { role: 'user' | 'assistant'; text: string }

type DocumentStore = Record<DocumentKind, BusinessDocument[]>

const panelItems: { id: PanelID; label: string; hint: string }[] = [
  { id: 'dashboard', label: '经营工作台', hint: '经营概览与待办' },
  { id: 'documents', label: '单据中心', hint: '采购/销售/盘点/调整' },
  { id: 'inventory', label: '库存与流水', hint: '库存与追溯链路' },
  { id: 'settlement', label: '结算视图', hint: '应收应付与收付款' },
  { id: 'team', label: '成员与角色', hint: '账号与权限分工' },
  { id: 'assistant', label: '对话录单', hint: '自然语言录单入口' },
]

const memberRoles = ['owner', 'admin', 'buyer', 'seller', 'warehouse_clerk', 'auditor'] as const

function allowsRole(role: string | undefined, roles: string[]) {
  if (!role) return true
  return roles.includes(role)
}

function canViewSettlementRole(role: string | undefined) {
  return allowsRole(role, ['owner', 'admin', 'auditor'])
}

function canManageMembersRole(role: string | undefined) {
  return allowsRole(role, ['owner', 'admin'])
}

function canPostSettlementRole(role: string | undefined) {
  return allowsRole(role, ['owner', 'admin'])
}

const documentTabs: { key: DocumentKind; label: string }[] = [
  { key: 'purchase', label: '采购入库' },
  { key: 'sales', label: '销售出库' },
  { key: 'count', label: '盘点单' },
  { key: 'adjust', label: '调整单' },
]

const emptySettlement: SettlementSnapshot = {
  source: 'derived',
  summary: {
    receivable_cents: 0,
    payable_cents: 0,
    received_cents: 0,
    paid_cents: 0,
    net_cash_cents: 0,
  },
  receivables: [],
  payables: [],
  payments: [],
}

function emptyDocuments(): DocumentStore {
  return {
    purchase: [],
    sales: [],
    count: [],
    adjust: [],
  }
}

function formatDateTime(input?: string) {
  if (!input) return '-'
  const ts = Date.parse(input)
  if (Number.isNaN(ts)) return input
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(ts))
}

function formatCurrency(cents: number) {
  return new Intl.NumberFormat('zh-CN', {
    style: 'currency',
    currency: 'CNY',
    minimumFractionDigits: 2,
  }).format((Number.isFinite(cents) ? cents : 0) / 100)
}

function documentCounterparty(doc: BusinessDocument) {
  return doc.supplier_name || doc.customer_name || '-'
}

function documentTypeLabel(kind: DocumentKind) {
  switch (kind) {
    case 'purchase':
      return '采购入库'
    case 'sales':
      return '销售出库'
    case 'count':
      return '盘点单'
    case 'adjust':
      return '调整单'
    default:
      return '单据'
  }
}

function amountFromLines(lines: BusinessDocument['lines']) {
  if (!lines || lines.length === 0) return 0
  return lines.reduce((acc, line) => {
    const qty = Number(line.qty ?? 0)
    const unit = Number(line.unit_price_cents ?? 0)
    return acc + qty * unit
  }, 0)
}

function statusText(status?: string) {
  if (status === 'DRAFT') return '草稿'
  if (status === 'PENDING_REVIEW') return '待审核'
  if (status === 'COMPLETED') return '已完成'
  if (status === 'CANCELED') return '已作废'
  return status || '-'
}

function statusClass(status?: string) {
  if (status === 'DRAFT') return 'bg-slate-500/20 text-slate-200 border-slate-400/30'
  if (status === 'PENDING_REVIEW') return 'bg-amber-500/20 text-amber-200 border-amber-400/30'
  if (status === 'COMPLETED') return 'bg-emerald-500/20 text-emerald-200 border-emerald-400/30'
  if (status === 'CANCELED') return 'bg-rose-500/20 text-rose-200 border-rose-400/30'
  return 'bg-white/10 text-white/80 border-white/20'
}

function lineQty(line: NonNullable<BusinessDocument['lines']>[number]) {
  const value = line.qty ?? line.count_qty ?? line.qty_delta ?? 0
  return Number(value)
}

function movementDirectionClass(qtyDelta: number) {
  return qtyDelta >= 0 ? 'text-emerald-200' : 'text-rose-200'
}

function readDraftString(value: unknown) {
  return typeof value === 'string' ? value : ''
}

function readDraftLines(value: unknown) {
  if (!Array.isArray(value)) return [] as Record<string, unknown>[]
  return value.filter((item): item is Record<string, unknown> => Boolean(item && typeof item === 'object'))
}

function readDraftSlots(value: unknown) {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {} as Record<string, unknown>
  return value as Record<string, unknown>
}

function defaultDatetimeLocalValue() {
  const now = new Date()
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
  return local.toISOString().slice(0, 16)
}

function parseMoneyInputToCents(value: string) {
  const normalized = value.trim()
  if (!normalized) return 0
  const amount = Number.parseFloat(normalized)
  if (!Number.isFinite(amount) || amount <= 0) return 0
  return Math.round(amount * 100)
}

function roleLabel(role?: string) {
  switch (role) {
    case 'owner':
      return '所有者'
    case 'admin':
      return '管理员'
    case 'buyer':
      return '采购'
    case 'seller':
      return '销售'
    case 'warehouse_clerk':
      return '仓库'
    case 'auditor':
      return '审计'
    default:
      return role || '-'
  }
}

export default function App() {
  const [panel, setPanel] = createSignal<PanelID>('dashboard')

  const [email, setEmail] = createSignal('demo@example.com')
  const [password, setPassword] = createSignal('password123')
  const [nickname, setNickname] = createSignal('demo')

  const [user, setUser] = createSignal<UserProfile | null>(null)
  const [tokenReady, setTokenReady] = createSignal(false)
  const [authBusy, setAuthBusy] = createSignal(false)
  const [authError, setAuthError] = createSignal('')

  const [globalBusy, setGlobalBusy] = createSignal(false)
  const [globalError, setGlobalError] = createSignal('')

  const [documents, setDocuments] = createSignal<DocumentStore>(emptyDocuments())
  const [docKind, setDocKind] = createSignal<DocumentKind>('purchase')
  const [selectedDocID, setSelectedDocID] = createSignal('')
  const [selectedDoc, setSelectedDoc] = createSignal<BusinessDocument | null>(null)
  const [selectedDocLogs, setSelectedDocLogs] = createSignal<AuditLog[]>([])
  const [docBusy, setDocBusy] = createSignal(false)

  const [inventoryKeyword, setInventoryKeyword] = createSignal('')
  const [inventoryItems, setInventoryItems] = createSignal<InventoryItem[]>([])
  const [stockMovements, setStockMovements] = createSignal<StockMovement[]>([])
  const [inventoryBusy, setInventoryBusy] = createSignal(false)

  const [settlement, setSettlement] = createSignal<SettlementSnapshot>(emptySettlement)
  const [settlementBusy, setSettlementBusy] = createSignal(false)
  const [settlementActionBusy, setSettlementActionBusy] = createSignal(false)
  const [selectedReceiptLedgerID, setSelectedReceiptLedgerID] = createSignal('')
  const [selectedPayableLedgerID, setSelectedPayableLedgerID] = createSignal('')
  const [receiptAmount, setReceiptAmount] = createSignal('')
  const [paymentAmount, setPaymentAmount] = createSignal('')
  const [receiptRemark, setReceiptRemark] = createSignal('')
  const [paymentRemark, setPaymentRemark] = createSignal('')
  const [receiptOccurredAt, setReceiptOccurredAt] = createSignal(defaultDatetimeLocalValue())
  const [paymentOccurredAt, setPaymentOccurredAt] = createSignal(defaultDatetimeLocalValue())

  const [members, setMembers] = createSignal<MemberUser[]>([])
  const [teamBusy, setTeamBusy] = createSignal(false)
  const [memberKeyword, setMemberKeyword] = createSignal('')
  const [memberRoleDrafts, setMemberRoleDrafts] = createSignal<Record<string, string>>({})

  const [conversationID, setConversationID] = createSignal('')
  const [assistantBusy, setAssistantBusy] = createSignal(false)
  const [assistantInput, setAssistantInput] = createSignal('入库')
  const [assistantDraft, setAssistantDraft] = createSignal<Record<string, unknown> | null>(null)
  const [assistantChat, setAssistantChat] = createSignal<ChatItem[]>([])

  const allDocuments = createMemo(() => {
    const store = documents()
    return [...store.purchase, ...store.sales, ...store.count, ...store.adjust]
  })

  const pendingCount = createMemo(() => allDocuments().filter((doc) => doc.status === 'PENDING_REVIEW').length)

  const totalDocumentCount = createMemo(() => allDocuments().length)

  const lowStockCount = createMemo(
    () => inventoryItems().filter((item) => Number(item.on_hand_qty) > 0 && Number(item.on_hand_qty) <= 5).length,
  )

  const activeDocList = createMemo(() => documents()[docKind()])

  const filteredInventory = createMemo(() => {
    const keyword = inventoryKeyword().trim().toLowerCase()
    if (!keyword) return inventoryItems()
    return inventoryItems().filter((item) => item.product_name.toLowerCase().includes(keyword))
  })

  const canUseAssistant = createMemo(() => tokenReady() && conversationID() && !assistantBusy())
  const visiblePanelItems = createMemo(() =>
    panelItems.filter((item) => {
      if (item.id === 'settlement') return canViewSettlementRole(user()?.role)
      if (item.id === 'team') return canManageMembersRole(user()?.role)
      return true
    }),
  )
  const canPostSettlement = createMemo(() => canPostSettlementRole(user()?.role))
  const canSubmitCurrentDoc = createMemo(() => {
    if (selectedDoc()?.status !== 'DRAFT') return false
    const role = user()?.role
    switch (docKind()) {
      case 'purchase':
        return allowsRole(role, ['owner', 'admin', 'buyer', 'warehouse_clerk'])
      case 'sales':
        return allowsRole(role, ['owner', 'admin', 'seller'])
      case 'count':
      case 'adjust':
        return allowsRole(role, ['owner', 'admin', 'warehouse_clerk'])
      default:
        return false
    }
  })
  const canApproveCurrentDoc = createMemo(
    () => selectedDoc()?.status === 'PENDING_REVIEW' && allowsRole(user()?.role, ['owner', 'admin']),
  )
  const canCancelCurrentDoc = createMemo(
    () =>
      Boolean(selectedDoc()) &&
      selectedDoc()?.status !== 'COMPLETED' &&
      selectedDoc()?.status !== 'CANCELED' &&
      allowsRole(user()?.role, ['owner', 'admin']),
  )
  const selectedReceiptLedger = createMemo(
    () => settlement().receivables.find((entry) => entry.id === selectedReceiptLedgerID()) || settlement().receivables[0] || null,
  )
  const selectedPayableLedger = createMemo(
    () => settlement().payables.find((entry) => entry.id === selectedPayableLedgerID()) || settlement().payables[0] || null,
  )
  const filteredMembers = createMemo(() => {
    const keyword = memberKeyword().trim().toLowerCase()
    if (!keyword) return members()
    return members().filter((member) =>
      [member.email, member.nickname, member.role].some((value) => value?.toLowerCase().includes(keyword)),
    )
  })

  onMount(() => {
    if (getAccessToken()) {
      setTokenReady(true)
      setUser(getStoredUser())
      void reloadAllData()
    }
  })

  async function onRegister() {
    setAuthBusy(true)
    setAuthError('')
    try {
      const data = await register(email(), password(), nickname())
      setTokens(data.access_token, data.refresh_token)
      setStoredUser(data.user)
      setUser(data.user)
      setTokenReady(true)
      await reloadAllData()
    } catch (error: unknown) {
      if (error instanceof Error) {
        setAuthError(error.message)
      } else {
        setAuthError('注册失败，请稍后重试')
      }
    } finally {
      setAuthBusy(false)
    }
  }

  async function onLogin() {
    setAuthBusy(true)
    setAuthError('')
    try {
      const data = await login(email(), password())
      setTokens(data.access_token, data.refresh_token)
      setStoredUser(data.user)
      setUser(data.user)
      setTokenReady(true)
      await reloadAllData()
    } catch (error: unknown) {
      if (error instanceof Error) {
        setAuthError(error.message)
      } else {
        setAuthError('登录失败，请稍后重试')
      }
    } finally {
      setAuthBusy(false)
    }
  }

  function onLogout() {
    clearTokens()
    clearStoredUser()
    setTokenReady(false)
    setUser(null)
    setGlobalError('')
    setDocuments(emptyDocuments())
    setSelectedDocID('')
    setSelectedDoc(null)
    setSelectedDocLogs([])
    setInventoryItems([])
    setStockMovements([])
    setSettlement(emptySettlement)
    setSelectedReceiptLedgerID('')
    setSelectedPayableLedgerID('')
    setReceiptAmount('')
    setPaymentAmount('')
    setReceiptRemark('')
    setPaymentRemark('')
    setReceiptOccurredAt(defaultDatetimeLocalValue())
    setPaymentOccurredAt(defaultDatetimeLocalValue())
    setMembers([])
    setMemberRoleDrafts({})
    setAssistantChat([])
    setAssistantDraft(null)
    setConversationID('')
    setPanel('dashboard')
  }

  async function reloadAllData() {
    if (!tokenReady()) return
    setGlobalBusy(true)
    setGlobalError('')
    try {
      const current = await reloadCurrentUser()
      await Promise.all([
        reloadDocuments(),
        reloadInventory(),
        canViewSettlementRole(current?.role)
          ? reloadSettlement()
          : Promise.resolve().then(() => {
              setSettlement(emptySettlement)
              setSelectedReceiptLedgerID('')
              setSelectedPayableLedgerID('')
            }),
        canManageMembersRole(current?.role)
          ? reloadMembers()
          : Promise.resolve().then(() => {
              setMembers([])
              setMemberRoleDrafts({})
            }),
      ])
      if ((panel() === 'settlement' && !canViewSettlementRole(current?.role)) || (panel() === 'team' && !canManageMembersRole(current?.role))) {
        setPanel('dashboard')
      }
    } catch (error: unknown) {
      if (error instanceof Error) {
        setGlobalError(error.message)
      } else {
        setGlobalError('数据刷新失败，请重试')
      }
    } finally {
      setGlobalBusy(false)
    }
  }

  async function reloadCurrentUser() {
    const profile = await getCurrentUser()
    setStoredUser(profile)
    setUser(profile)
    return profile
  }

  async function reloadDocuments() {
    const [purchase, sales, count, adjust] = await Promise.all([
      listDocuments('purchase'),
      listDocuments('sales'),
      listDocuments('count'),
      listDocuments('adjust'),
    ])
    const nextStore: DocumentStore = {
      purchase: purchase.items || [],
      sales: sales.items || [],
      count: count.items || [],
      adjust: adjust.items || [],
    }
    setDocuments(nextStore)

    let nextKind = docKind()
    if (nextStore[nextKind].length === 0) {
      const fallback = documentTabs.find((tab) => nextStore[tab.key].length > 0)
      if (fallback) nextKind = fallback.key
      setDocKind(nextKind)
    }

    let nextID = selectedDocID()
    if (!nextID || !nextStore[nextKind].some((doc) => doc.id === nextID)) {
      nextID = nextStore[nextKind][0]?.id || ''
      setSelectedDocID(nextID)
    }

    if (nextID) {
      await loadDocumentDetail(nextKind, nextID)
    } else {
      setSelectedDoc(null)
      setSelectedDocLogs([])
    }
  }

  async function reloadInventory() {
    setInventoryBusy(true)
    try {
      const [inventoryData, movementData] = await Promise.all([getInventory(''), getStockMovements(200, '')])
      setInventoryItems(inventoryData.items || [])
      setStockMovements(movementData.items || [])
    } finally {
      setInventoryBusy(false)
    }
  }

  async function reloadSettlement() {
    setSettlementBusy(true)
    try {
      const snapshot = await getSettlementSnapshot()
      setSettlement(snapshot)
      if (!snapshot.receivables.some((entry) => entry.id === selectedReceiptLedgerID())) {
        setSelectedReceiptLedgerID(snapshot.receivables[0]?.id || '')
      }
      if (!snapshot.payables.some((entry) => entry.id === selectedPayableLedgerID())) {
        setSelectedPayableLedgerID(snapshot.payables[0]?.id || '')
      }
    } finally {
      setSettlementBusy(false)
    }
  }

  async function reloadMembers() {
    setTeamBusy(true)
    try {
      const data = await listMembers('', 200)
      setMembers(data.items || [])
      setMemberRoleDrafts(Object.fromEntries((data.items || []).map((member) => [member.id, member.role])))
    } finally {
      setTeamBusy(false)
    }
  }

  async function loadDocumentDetail(kind: DocumentKind, id: string) {
    setDocBusy(true)
    try {
      const [doc, logs] = await Promise.all([
        getDocument(kind, id),
        listAuditLogs({ docID: id, limit: 80 }).catch(() => ({ items: [] })),
      ])
      setSelectedDoc(doc)
      setSelectedDocLogs(logs.items || [])
    } finally {
      setDocBusy(false)
    }
  }

  async function onSwitchDocumentKind(kind: DocumentKind) {
    setDocKind(kind)
    const list = documents()[kind]
    const id = list[0]?.id || ''
    setSelectedDocID(id)
    if (id) {
      await loadDocumentDetail(kind, id)
    } else {
      setSelectedDoc(null)
      setSelectedDocLogs([])
    }
  }

  async function onPickDocument(kind: DocumentKind, id: string) {
    setDocKind(kind)
    setSelectedDocID(id)
    await loadDocumentDetail(kind, id)
  }

  async function onRunDocumentAction(action: 'submit' | 'approve' | 'cancel') {
    const id = selectedDocID()
    if (!id) return
    setDocBusy(true)
    setGlobalError('')
    try {
      await runDocumentAction(docKind(), id, action)
      await Promise.all([reloadDocuments(), reloadInventory(), reloadSettlement()])
    } catch (error: unknown) {
      if (error instanceof Error) setGlobalError(error.message)
      else setGlobalError('单据操作失败，请重试')
    } finally {
      setDocBusy(false)
    }
  }

  async function onCreateConversation() {
    setAssistantBusy(true)
    try {
      const data = await createConversation()
      setConversationID(data.conversation_id)
      setAssistantChat([])
      setAssistantDraft(null)
    } finally {
      setAssistantBusy(false)
    }
  }

  async function onSendAssistantMessage() {
    const text = assistantInput().trim()
    if (!text || !conversationID()) return
    setAssistantBusy(true)
    setAssistantChat((items) => [...items, { role: 'user', text }])
    setAssistantInput('')
    try {
      const data = await sendMessage(conversationID(), text)
      setAssistantDraft(data.draft || null)
      setAssistantChat((items) => [...items, { role: 'assistant', text: data.reply.text }])
    } finally {
      setAssistantBusy(false)
    }
  }

  async function onCommitAssistant() {
    if (!conversationID()) return
    setAssistantBusy(true)
    try {
      const result = await commitConversation(conversationID())
      setAssistantChat((items) => [
        ...items,
        { role: 'assistant', text: `单据已提交，单号：${result.result.doc_no}` },
      ])
      await Promise.all([reloadDocuments(), reloadInventory(), reloadSettlement()])
      setPanel('documents')
    } catch (error: unknown) {
      if (error instanceof Error) setGlobalError(error.message)
      else setGlobalError('提交对话录单失败，请重试')
    } finally {
      setAssistantBusy(false)
    }
  }

  function resetAssistantFlow() {
    setConversationID('')
    setAssistantDraft(null)
    setAssistantChat([])
    setAssistantInput('入库')
  }

  const draftIntent = createMemo(() => readDraftString(assistantDraft()?.intent))
  const draftLines = createMemo(() => readDraftLines(assistantDraft()?.lines))
  const draftSlots = createMemo(() => readDraftSlots(assistantDraft()?.slots))

  const settlementSummary = createMemo(() => settlement().summary)

  async function onRegisterReceipt() {
    const ledger = selectedReceiptLedger()
    if (!ledger) return
    const amountCents = parseMoneyInputToCents(receiptAmount())
    if (amountCents <= 0) {
      setGlobalError('收款金额必须大于 0')
      return
    }
    setSettlementActionBusy(true)
    setGlobalError('')
    try {
      await registerReceipt(ledger.id, {
        amount_cents: amountCents,
        occurred_at: receiptOccurredAt() ? new Date(receiptOccurredAt()).toISOString() : undefined,
        remark: receiptRemark(),
      })
      setReceiptAmount('')
      setReceiptRemark('')
      setReceiptOccurredAt(defaultDatetimeLocalValue())
      await reloadSettlement()
    } catch (error: unknown) {
      if (error instanceof Error) setGlobalError(error.message)
      else setGlobalError('登记收款失败，请重试')
    } finally {
      setSettlementActionBusy(false)
    }
  }

  async function onRegisterPayment() {
    const ledger = selectedPayableLedger()
    if (!ledger) return
    const amountCents = parseMoneyInputToCents(paymentAmount())
    if (amountCents <= 0) {
      setGlobalError('付款金额必须大于 0')
      return
    }
    setSettlementActionBusy(true)
    setGlobalError('')
    try {
      await registerPayment(ledger.id, {
        amount_cents: amountCents,
        occurred_at: paymentOccurredAt() ? new Date(paymentOccurredAt()).toISOString() : undefined,
        remark: paymentRemark(),
      })
      setPaymentAmount('')
      setPaymentRemark('')
      setPaymentOccurredAt(defaultDatetimeLocalValue())
      await reloadSettlement()
    } catch (error: unknown) {
      if (error instanceof Error) setGlobalError(error.message)
      else setGlobalError('登记付款失败，请重试')
    } finally {
      setSettlementActionBusy(false)
    }
  }

  async function onUpdateMemberRole(memberID: string) {
    const nextRole = memberRoleDrafts()[memberID]
    if (!nextRole) return
    setTeamBusy(true)
    setGlobalError('')
    try {
      await updateMemberRole(memberID, nextRole)
      await Promise.all([reloadMembers(), reloadCurrentUser()])
    } catch (error: unknown) {
      if (error instanceof Error) setGlobalError(error.message)
      else setGlobalError('更新角色失败，请重试')
    } finally {
      setTeamBusy(false)
    }
  }

  if (!tokenReady()) {
    return (
      <div class="min-h-full app-surface px-4 py-8">
        <div class="mx-auto w-full max-w-5xl rounded-3xl border border-white/20 bg-slate-900/70 shadow-2xl backdrop-blur">
          <div class="grid grid-cols-1 lg:grid-cols-2">
            <section class="p-8 lg:p-10">
              <div class="animate-fade-rise">
                <p class="text-xs uppercase tracking-[0.2em] text-sky-200/80">CloudPSI</p>
                <h1 class="mt-2 text-3xl font-semibold text-white">懒猫进销存管理后台</h1>
                <p class="mt-3 text-sm leading-6 text-slate-300">
                  把采购、销售、库存、结算和对话录单集中到同一套工作台。先登录或注册，再进入后台总览。
                </p>
              </div>
              <div class="mt-8 grid grid-cols-2 gap-3">
                <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                  <div class="text-xs text-slate-300">业务链路</div>
                  <div class="mt-1 text-sm font-medium text-white">单据 + 库存 + 结算</div>
                </div>
                <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                  <div class="text-xs text-slate-300">审核轨迹</div>
                  <div class="mt-1 text-sm font-medium text-white">状态流 + 审计日志</div>
                </div>
                <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                  <div class="text-xs text-slate-300">库存口径</div>
                  <div class="mt-1 text-sm font-medium text-white">库存流水驱动</div>
                </div>
                <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                  <div class="text-xs text-slate-300">录单入口</div>
                  <div class="mt-1 text-sm font-medium text-white">对话 + 结构化草稿</div>
                </div>
              </div>
            </section>
            <section class="border-t border-white/10 p-8 lg:border-l lg:border-t-0 lg:p-10">
              <div class="space-y-4">
                <h2 class="text-lg font-semibold text-white">登录 / 注册</h2>
                <label class="block text-xs text-slate-300">
                  邮箱
                  <input
                    class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm outline-none ring-0 focus:border-sky-400/70"
                    value={email()}
                    onInput={(event) => setEmail(event.currentTarget.value)}
                  />
                </label>
                <label class="block text-xs text-slate-300">
                  密码（至少 8 位）
                  <input
                    type="password"
                    class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm outline-none ring-0 focus:border-sky-400/70"
                    value={password()}
                    onInput={(event) => setPassword(event.currentTarget.value)}
                  />
                </label>
                <label class="block text-xs text-slate-300">
                  昵称（注册时使用）
                  <input
                    class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm outline-none ring-0 focus:border-sky-400/70"
                    value={nickname()}
                    onInput={(event) => setNickname(event.currentTarget.value)}
                  />
                </label>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    class="rounded-xl bg-emerald-500/90 px-4 py-2 text-sm font-medium text-white transition hover:bg-emerald-500 disabled:cursor-not-allowed disabled:opacity-50"
                    disabled={authBusy()}
                    onClick={onRegister}
                  >
                    注册
                  </button>
                  <button
                    class="rounded-xl bg-sky-500/90 px-4 py-2 text-sm font-medium text-white transition hover:bg-sky-500 disabled:cursor-not-allowed disabled:opacity-50"
                    disabled={authBusy()}
                    onClick={onLogin}
                  >
                    登录
                  </button>
                </div>
                <Show when={authError()}>
                  <div class="rounded-xl border border-rose-300/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-100">
                    {authError()}
                  </div>
                </Show>
              </div>
            </section>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div class="min-h-full app-surface">
      <div class="relative mx-auto w-full max-w-[1500px] px-4 py-4 lg:px-6 lg:py-6">
        <header class="rounded-2xl border border-white/15 bg-slate-900/70 p-4 shadow-xl backdrop-blur">
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center">
            <div>
              <p class="text-xs uppercase tracking-[0.16em] text-sky-200/80">CloudPSI Admin</p>
              <h1 class="text-xl font-semibold text-white">懒猫进销存运营后台</h1>
              <p class="text-xs text-slate-300">单据、库存、结算、审核与对话录单统一工作区</p>
            </div>
            <div class="ml-auto flex flex-wrap items-center gap-2">
              <div class="rounded-lg border border-white/10 bg-white/5 px-3 py-1 text-xs text-slate-200">
                操作人：{user()?.nickname || user()?.email || '已登录用户'}
                <Show when={user()?.role}>
                  <span class="ml-2 rounded-full border border-white/15 px-2 py-0.5 text-[11px] text-slate-300">
                    {user()?.role}
                  </span>
                </Show>
              </div>
              <button
                class="rounded-lg border border-white/20 bg-white/10 px-3 py-1 text-xs text-white transition hover:bg-white/15"
                disabled={globalBusy()}
                onClick={reloadAllData}
              >
                {globalBusy() ? '刷新中…' : '刷新数据'}
              </button>
              <button
                class="rounded-lg border border-white/20 bg-white/10 px-3 py-1 text-xs text-white transition hover:bg-white/15"
                onClick={onLogout}
              >
                退出登录
              </button>
            </div>
          </div>
        </header>

        <Show when={globalError()}>
          <div class="mt-3 rounded-xl border border-rose-300/30 bg-rose-500/10 px-3 py-2 text-sm text-rose-100">
            {globalError()}
          </div>
        </Show>

        <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-[240px_minmax(0,1fr)]">
          <aside class="rounded-2xl border border-white/10 bg-slate-900/65 p-3 backdrop-blur">
            <div class="space-y-2">
              <For each={visiblePanelItems()}>
                {(item) => (
                  <button
                    class={
                      'w-full rounded-xl border px-3 py-3 text-left transition ' +
                      (panel() === item.id
                        ? 'border-sky-300/40 bg-sky-500/20 text-white shadow-lg shadow-sky-500/20'
                        : 'border-white/10 bg-white/5 text-slate-200 hover:bg-white/10')
                    }
                    onClick={() => setPanel(item.id)}
                  >
                    <div class="text-sm font-medium">{item.label}</div>
                    <div class="mt-1 text-xs text-slate-300">{item.hint}</div>
                  </button>
                )}
              </For>
            </div>
          </aside>

          <main class="space-y-4">
            <Show when={panel() === 'dashboard'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="mb-4 flex items-center justify-between">
                  <h2 class="text-lg font-semibold text-white">经营工作台</h2>
                  <div class="text-xs text-slate-300">更新时间：{formatDateTime(new Date().toISOString())}</div>
                </div>

                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
                  <div class="rounded-xl border border-white/10 bg-gradient-to-br from-sky-500/20 to-slate-900/30 p-4">
                    <div class="text-xs text-slate-300">单据总量</div>
                    <div class="mt-2 text-2xl font-semibold text-white">{totalDocumentCount()}</div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-gradient-to-br from-amber-500/20 to-slate-900/30 p-4">
                    <div class="text-xs text-slate-300">待审核单据</div>
                    <div class="mt-2 text-2xl font-semibold text-white">{pendingCount()}</div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-gradient-to-br from-rose-500/20 to-slate-900/30 p-4">
                    <div class="text-xs text-slate-300">低库存商品</div>
                    <div class="mt-2 text-2xl font-semibold text-white">{lowStockCount()}</div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-gradient-to-br from-emerald-500/20 to-slate-900/30 p-4">
                    <div class="text-xs text-slate-300">净现金流</div>
                    <div class="mt-2 text-2xl font-semibold text-white">
                      {formatCurrency(settlementSummary().net_cash_cents)}
                    </div>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-2">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">待审核队列</div>
                    <div class="space-y-2">
                      <For each={allDocuments().filter((doc) => doc.status === 'PENDING_REVIEW').slice(0, 6)}>
                        {(doc) => (
                          <button
                            class="w-full rounded-lg border border-white/10 bg-slate-950/40 px-3 py-2 text-left transition hover:bg-slate-900/50"
                            onClick={() => {
                              const targetKind =
                                documents().purchase.find((item) => item.id === doc.id)
                                  ? 'purchase'
                                  : documents().sales.find((item) => item.id === doc.id)
                                    ? 'sales'
                                    : documents().count.find((item) => item.id === doc.id)
                                      ? 'count'
                                      : 'adjust'
                              setPanel('documents')
                              void onPickDocument(targetKind, doc.id)
                            }}
                          >
                            <div class="flex items-center justify-between text-xs text-slate-300">
                              <span>{doc.no}</span>
                              <span>{formatDateTime(doc.occurred_at || doc.created_at)}</span>
                            </div>
                            <div class="mt-1 text-sm text-white">
                              {documentCounterparty(doc)} · {statusText(doc.status)}
                            </div>
                          </button>
                        )}
                      </For>
                      <Show when={pendingCount() === 0}>
                        <div class="rounded-lg border border-dashed border-white/20 px-3 py-6 text-center text-xs text-slate-400">
                          当前没有待审核单据
                        </div>
                      </Show>
                    </div>
                  </div>

                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">结算概览</div>
                    <div class="grid grid-cols-2 gap-2 text-sm">
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">应收余额</div>
                        <div class="mt-1 font-semibold text-emerald-200">
                          {formatCurrency(settlementSummary().receivable_cents)}
                        </div>
                      </div>
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">应付余额</div>
                        <div class="mt-1 font-semibold text-rose-200">
                          {formatCurrency(settlementSummary().payable_cents)}
                        </div>
                      </div>
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">累计收款</div>
                        <div class="mt-1 font-semibold text-emerald-100">
                          {formatCurrency(settlementSummary().received_cents)}
                        </div>
                      </div>
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">累计付款</div>
                        <div class="mt-1 font-semibold text-rose-100">
                          {formatCurrency(settlementSummary().paid_cents)}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </section>
            </Show>

            <Show when={panel() === 'documents'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="flex flex-col gap-3 lg:flex-row lg:items-center">
                  <h2 class="text-lg font-semibold text-white">单据中心</h2>
                  <div class="flex flex-wrap gap-2 lg:ml-auto">
                    <For each={documentTabs}>
                      {(tab) => (
                        <button
                          class={
                            'rounded-lg border px-3 py-1 text-xs transition ' +
                            (docKind() === tab.key
                              ? 'border-sky-300/40 bg-sky-500/25 text-white'
                              : 'border-white/15 bg-white/5 text-slate-200 hover:bg-white/10')
                          }
                          onClick={() => void onSwitchDocumentKind(tab.key)}
                        >
                          {tab.label} ({documents()[tab.key].length})
                        </button>
                      )}
                    </For>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 flex items-center justify-between">
                      <div class="text-sm font-medium text-white">{documentTypeLabel(docKind())}列表</div>
                      <div class="text-xs text-slate-300">{docBusy() ? '载入中…' : `${activeDocList().length} 条`}</div>
                    </div>
                    <div class="max-h-[560px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
                      <table class="w-full text-sm">
                        <thead class="text-xs text-slate-300">
                          <tr>
                            <th class="px-3 py-2 text-left">单号</th>
                            <th class="px-3 py-2 text-left">对象</th>
                            <th class="px-3 py-2 text-left">状态</th>
                            <th class="px-3 py-2 text-right">时间</th>
                          </tr>
                        </thead>
                        <tbody>
                          <For each={activeDocList()}>
                            {(doc) => (
                              <tr
                                class={
                                  'cursor-pointer border-t border-white/10 transition hover:bg-white/5 ' +
                                  (selectedDocID() === doc.id ? 'bg-sky-500/10' : '')
                                }
                                onClick={() => void onPickDocument(docKind(), doc.id)}
                              >
                                <td class="px-3 py-2 text-white">{doc.no}</td>
                                <td class="px-3 py-2 text-slate-200">{documentCounterparty(doc)}</td>
                                <td class="px-3 py-2">
                                  <span
                                    class={
                                      'rounded-full border px-2 py-0.5 text-[11px] font-medium ' + statusClass(doc.status)
                                    }
                                  >
                                    {statusText(doc.status)}
                                  </span>
                                </td>
                                <td class="px-3 py-2 text-right text-slate-300">
                                  {formatDateTime(doc.occurred_at || doc.created_at)}
                                </td>
                              </tr>
                            )}
                          </For>
                          <Show when={activeDocList().length === 0}>
                            <tr class="border-t border-white/10">
                              <td class="px-3 py-10 text-center text-xs text-slate-400" colSpan={4}>
                                当前分类暂无单据
                              </td>
                            </tr>
                          </Show>
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 flex items-center gap-2">
                      <div class="text-sm font-medium text-white">单据详情</div>
                      <Show when={selectedDoc()}>
                        <span
                          class={
                            'rounded-full border px-2 py-0.5 text-[11px] font-medium ' +
                            statusClass(selectedDoc()?.status)
                          }
                        >
                          {statusText(selectedDoc()?.status)}
                        </span>
                      </Show>
                      <div class="ml-auto flex gap-1">
                        <Show when={canSubmitCurrentDoc()}>
                          <button
                            class="rounded-lg border border-amber-300/30 bg-amber-500/20 px-2 py-1 text-xs text-amber-100 transition hover:bg-amber-500/30"
                            disabled={docBusy()}
                            onClick={() => void onRunDocumentAction('submit')}
                          >
                            提交审核
                          </button>
                        </Show>
                        <Show when={canApproveCurrentDoc()}>
                          <button
                            class="rounded-lg border border-emerald-300/30 bg-emerald-500/20 px-2 py-1 text-xs text-emerald-100 transition hover:bg-emerald-500/30"
                            disabled={docBusy()}
                            onClick={() => void onRunDocumentAction('approve')}
                          >
                            审核通过
                          </button>
                        </Show>
                        <Show when={canCancelCurrentDoc()}>
                          <button
                            class="rounded-lg border border-rose-300/30 bg-rose-500/20 px-2 py-1 text-xs text-rose-100 transition hover:bg-rose-500/30"
                            disabled={docBusy()}
                            onClick={() => void onRunDocumentAction('cancel')}
                          >
                            作废
                          </button>
                        </Show>
                      </div>
                    </div>

                    <Show
                      when={selectedDoc()}
                      fallback={
                        <div class="rounded-lg border border-dashed border-white/20 px-3 py-10 text-center text-xs text-slate-400">
                          请选择一条单据查看详情
                        </div>
                      }
                    >
                      <div class="space-y-3">
                        <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                          <div class="text-sm font-medium text-white">{selectedDoc()?.no}</div>
                          <div class="mt-2 grid grid-cols-2 gap-2 text-xs text-slate-300">
                            <div>类型：{documentTypeLabel(docKind())}</div>
                            <div>对象：{documentCounterparty(selectedDoc() as BusinessDocument)}</div>
                            <div>仓库：{selectedDoc()?.warehouse_name || '-'}</div>
                            <div>时间：{formatDateTime(selectedDoc()?.occurred_at || selectedDoc()?.created_at)}</div>
                            <div class="col-span-2">备注：{selectedDoc()?.remark || '-'}</div>
                          </div>
                        </div>

                        <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                          <div class="mb-2 flex items-center justify-between">
                            <div class="text-xs text-slate-300">明细行</div>
                            <div class="text-xs font-medium text-white">
                              合计金额：{formatCurrency(amountFromLines(selectedDoc()?.lines))}
                            </div>
                          </div>
                          <div class="max-h-44 overflow-auto rounded border border-white/10">
                            <table class="w-full text-xs">
                              <thead class="text-slate-300">
                                <tr>
                                  <th class="px-2 py-1 text-left">商品</th>
                                  <th class="px-2 py-1 text-right">数量</th>
                                  <th class="px-2 py-1 text-right">单价</th>
                                </tr>
                              </thead>
                              <tbody>
                                <For each={selectedDoc()?.lines || []}>
                                  {(line) => (
                                    <tr class="border-t border-white/10">
                                      <td class="px-2 py-1 text-slate-100">{line.product_name || '-'}</td>
                                      <td class="px-2 py-1 text-right text-slate-200">{lineQty(line)}</td>
                                      <td class="px-2 py-1 text-right text-slate-200">
                                        {formatCurrency(Number(line.unit_price_cents || 0))}
                                      </td>
                                    </tr>
                                  )}
                                </For>
                                <Show when={(selectedDoc()?.lines || []).length === 0}>
                                  <tr class="border-t border-white/10">
                                    <td class="px-2 py-4 text-center text-slate-400" colSpan={3}>
                                      无明细数据
                                    </td>
                                  </tr>
                                </Show>
                              </tbody>
                            </table>
                          </div>
                        </div>

                        <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                          <div class="mb-2 text-xs text-slate-300">审计日志</div>
                          <div class="max-h-36 overflow-auto space-y-2">
                            <For each={selectedDocLogs()}>
                              {(log) => (
                                <div class="rounded border border-white/10 bg-white/5 px-2 py-1 text-xs">
                                  <div class="flex items-center justify-between text-slate-200">
                                    <span>{log.action}</span>
                                    <span>{formatDateTime(log.created_at)}</span>
                                  </div>
                                  <div class="mt-1 text-[11px] text-slate-400">
                                    actor: {log.actor_id || '-'} · doc: {log.doc_no || '-'}
                                  </div>
                                </div>
                              )}
                            </For>
                            <Show when={selectedDocLogs().length === 0}>
                              <div class="rounded border border-dashed border-white/15 px-2 py-4 text-center text-xs text-slate-400">
                                暂无审计日志
                              </div>
                            </Show>
                          </div>
                        </div>
                      </div>
                    </Show>
                  </div>
                </div>
              </section>
            </Show>

            <Show when={panel() === 'inventory'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="flex flex-col gap-2 lg:flex-row lg:items-center">
                  <h2 class="text-lg font-semibold text-white">库存与流水</h2>
                  <div class="ml-auto flex items-center gap-2">
                    <input
                      class="rounded-lg border border-white/15 bg-slate-950/50 px-3 py-1.5 text-xs text-white outline-none focus:border-sky-400/70"
                      placeholder="按商品名筛选库存"
                      value={inventoryKeyword()}
                      onInput={(event) => setInventoryKeyword(event.currentTarget.value)}
                    />
                    <button
                      class="rounded-lg border border-white/20 bg-white/10 px-3 py-1.5 text-xs text-white transition hover:bg-white/15"
                      disabled={inventoryBusy()}
                      onClick={reloadInventory}
                    >
                      {inventoryBusy() ? '刷新中…' : '刷新'}
                    </button>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-2">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">库存视图</div>
                    <div class="max-h-[540px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
                      <table class="w-full text-sm">
                        <thead class="text-xs text-slate-300">
                          <tr>
                            <th class="px-3 py-2 text-left">商品</th>
                            <th class="px-3 py-2 text-left">商品ID</th>
                            <th class="px-3 py-2 text-right">在库数量</th>
                          </tr>
                        </thead>
                        <tbody>
                          <For each={filteredInventory()}>
                            {(item) => (
                              <tr class="border-t border-white/10">
                                <td class="px-3 py-2 text-white">{item.product_name}</td>
                                <td class="px-3 py-2 text-xs text-slate-300">{item.product_id}</td>
                                <td
                                  class={
                                    'px-3 py-2 text-right font-medium ' +
                                    (Number(item.on_hand_qty) <= 5 ? 'text-amber-200' : 'text-emerald-200')
                                  }
                                >
                                  {item.on_hand_qty}
                                </td>
                              </tr>
                            )}
                          </For>
                          <Show when={filteredInventory().length === 0}>
                            <tr class="border-t border-white/10">
                              <td class="px-3 py-8 text-center text-xs text-slate-400" colSpan={3}>
                                暂无库存数据
                              </td>
                            </tr>
                          </Show>
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">库存流水视图</div>
                    <div class="max-h-[540px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
                      <table class="w-full text-sm">
                        <thead class="text-xs text-slate-300">
                          <tr>
                            <th class="px-3 py-2 text-left">流水类型</th>
                            <th class="px-3 py-2 text-left">单号</th>
                            <th class="px-3 py-2 text-right">数量变化</th>
                            <th class="px-3 py-2 text-right">发生时间</th>
                          </tr>
                        </thead>
                        <tbody>
                          <For each={stockMovements()}>
                            {(movement) => (
                              <tr class="border-t border-white/10">
                                <td class="px-3 py-2 text-slate-200">{movement.movement_type}</td>
                                <td class="px-3 py-2 text-slate-100">{movement.doc_no || '-'}</td>
                                <td
                                  class={
                                    'px-3 py-2 text-right font-medium ' +
                                    movementDirectionClass(Number(movement.qty_delta))
                                  }
                                >
                                  {movement.qty_delta > 0 ? '+' : ''}
                                  {movement.qty_delta}
                                </td>
                                <td class="px-3 py-2 text-right text-xs text-slate-300">
                                  {formatDateTime(movement.occurred_at || movement.created_at)}
                                </td>
                              </tr>
                            )}
                          </For>
                          <Show when={stockMovements().length === 0}>
                            <tr class="border-t border-white/10">
                              <td class="px-3 py-8 text-center text-xs text-slate-400" colSpan={4}>
                                暂无库存流水
                              </td>
                            </tr>
                          </Show>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>
              </section>
            </Show>

            <Show when={panel() === 'settlement'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="flex flex-col gap-2 lg:flex-row lg:items-center">
                  <h2 class="text-lg font-semibold text-white">结算视图</h2>
                  <div class="ml-auto flex items-center gap-2">
                    <Show when={settlement().source === 'derived'}>
                      <span class="rounded-lg border border-amber-300/30 bg-amber-500/10 px-2 py-1 text-[11px] text-amber-100">
                        当前为派生台账（后端未返回收付款接口）
                      </span>
                    </Show>
                    <button
                      class="rounded-lg border border-white/20 bg-white/10 px-3 py-1.5 text-xs text-white transition hover:bg-white/15"
                      disabled={settlementBusy()}
                      onClick={reloadSettlement}
                    >
                      {settlementBusy() ? '刷新中…' : '刷新'}
                    </button>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-5">
                  <div class="rounded-xl border border-white/10 bg-emerald-500/15 p-3">
                    <div class="text-xs text-slate-200">应收余额</div>
                    <div class="mt-1 text-lg font-semibold text-white">
                      {formatCurrency(settlementSummary().receivable_cents)}
                    </div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-rose-500/15 p-3">
                    <div class="text-xs text-slate-200">应付余额</div>
                    <div class="mt-1 text-lg font-semibold text-white">
                      {formatCurrency(settlementSummary().payable_cents)}
                    </div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-emerald-500/10 p-3">
                    <div class="text-xs text-slate-200">累计收款</div>
                    <div class="mt-1 text-lg font-semibold text-white">
                      {formatCurrency(settlementSummary().received_cents)}
                    </div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-rose-500/10 p-3">
                    <div class="text-xs text-slate-200">累计付款</div>
                    <div class="mt-1 text-lg font-semibold text-white">
                      {formatCurrency(settlementSummary().paid_cents)}
                    </div>
                  </div>
                  <div class="rounded-xl border border-white/10 bg-sky-500/15 p-3">
                    <div class="text-xs text-slate-200">净现金流</div>
                    <div class="mt-1 text-lg font-semibold text-white">
                      {formatCurrency(settlementSummary().net_cash_cents)}
                    </div>
                  </div>
                </div>

                <Show when={canPostSettlement()}>
                  <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-2">
                    <div class="rounded-xl border border-emerald-300/20 bg-emerald-500/10 p-4">
                      <div class="flex items-center justify-between">
                        <div>
                          <div class="text-sm font-medium text-white">登记收款</div>
                          <div class="mt-1 text-xs text-slate-300">
                            当前台账：{selectedReceiptLedger()?.document_no || '-'} · {selectedReceiptLedger()?.counterparty_name || '未选择'}
                          </div>
                        </div>
                        <span class="rounded-full border border-emerald-300/30 bg-emerald-500/20 px-2 py-1 text-[11px] text-emerald-100">
                          应收
                        </span>
                      </div>
                      <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
                        <label class="text-xs text-slate-300">
                          金额（元）
                          <input
                            class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-emerald-400/70"
                            value={receiptAmount()}
                            onInput={(event) => setReceiptAmount(event.currentTarget.value)}
                            placeholder="例如 1280.50"
                          />
                        </label>
                        <label class="text-xs text-slate-300">
                          发生时间
                          <input
                            type="datetime-local"
                            class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-emerald-400/70"
                            value={receiptOccurredAt()}
                            onInput={(event) => setReceiptOccurredAt(event.currentTarget.value)}
                          />
                        </label>
                      </div>
                      <label class="mt-3 block text-xs text-slate-300">
                        备注
                        <input
                          class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-emerald-400/70"
                          value={receiptRemark()}
                          onInput={(event) => setReceiptRemark(event.currentTarget.value)}
                          placeholder="例如：现金到账、转账凭证号"
                        />
                      </label>
                      <div class="mt-3 flex items-center justify-between">
                        <div class="text-xs text-slate-300">
                          未收余额：{formatCurrency(selectedReceiptLedger()?.balance_cents || 0)}
                        </div>
                        <button
                          class="rounded-xl bg-emerald-500/90 px-4 py-2 text-sm font-medium text-white transition hover:bg-emerald-500 disabled:cursor-not-allowed disabled:opacity-40"
                          disabled={!selectedReceiptLedger() || settlementActionBusy()}
                          onClick={() => void onRegisterReceipt()}
                        >
                          登记收款
                        </button>
                      </div>
                    </div>

                    <div class="rounded-xl border border-rose-300/20 bg-rose-500/10 p-4">
                      <div class="flex items-center justify-between">
                        <div>
                          <div class="text-sm font-medium text-white">登记付款</div>
                          <div class="mt-1 text-xs text-slate-300">
                            当前台账：{selectedPayableLedger()?.document_no || '-'} · {selectedPayableLedger()?.counterparty_name || '未选择'}
                          </div>
                        </div>
                        <span class="rounded-full border border-rose-300/30 bg-rose-500/20 px-2 py-1 text-[11px] text-rose-100">
                          应付
                        </span>
                      </div>
                      <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
                        <label class="text-xs text-slate-300">
                          金额（元）
                          <input
                            class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-rose-400/70"
                            value={paymentAmount()}
                            onInput={(event) => setPaymentAmount(event.currentTarget.value)}
                            placeholder="例如 860.00"
                          />
                        </label>
                        <label class="text-xs text-slate-300">
                          发生时间
                          <input
                            type="datetime-local"
                            class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-rose-400/70"
                            value={paymentOccurredAt()}
                            onInput={(event) => setPaymentOccurredAt(event.currentTarget.value)}
                          />
                        </label>
                      </div>
                      <label class="mt-3 block text-xs text-slate-300">
                        备注
                        <input
                          class="mt-1 w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-rose-400/70"
                          value={paymentRemark()}
                          onInput={(event) => setPaymentRemark(event.currentTarget.value)}
                          placeholder="例如：对公转账、付款批次"
                        />
                      </label>
                      <div class="mt-3 flex items-center justify-between">
                        <div class="text-xs text-slate-300">
                          未付余额：{formatCurrency(selectedPayableLedger()?.balance_cents || 0)}
                        </div>
                        <button
                          class="rounded-xl bg-rose-500/90 px-4 py-2 text-sm font-medium text-white transition hover:bg-rose-500 disabled:cursor-not-allowed disabled:opacity-40"
                          disabled={!selectedPayableLedger() || settlementActionBusy()}
                          onClick={() => void onRegisterPayment()}
                        >
                          登记付款
                        </button>
                      </div>
                    </div>
                  </div>
                </Show>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
                  <SettlementTable
                    title="应收台账"
                    entries={settlement().receivables}
                    emptyText="暂无应收记录"
                    tone="emerald"
                    selectedId={selectedReceiptLedgerID()}
                    onSelect={setSelectedReceiptLedgerID}
                  />
                  <SettlementTable
                    title="应付台账"
                    entries={settlement().payables}
                    emptyText="暂无应付记录"
                    tone="rose"
                    selectedId={selectedPayableLedgerID()}
                    onSelect={setSelectedPayableLedgerID}
                  />
                  <PaymentTable
                    title="收付款记录"
                    records={settlement().payments}
                    emptyText="暂无收付款记录"
                  />
                </div>
              </section>
            </Show>

            <Show when={panel() === 'team'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="flex flex-col gap-2 lg:flex-row lg:items-center">
                  <div>
                    <h2 class="text-lg font-semibold text-white">成员与角色</h2>
                    <p class="text-xs text-slate-300">演示 owner/admin/buyer/seller/warehouse_clerk/auditor 的最小分工</p>
                  </div>
                  <div class="ml-auto flex items-center gap-2">
                    <input
                      class="rounded-lg border border-white/15 bg-slate-950/50 px-3 py-1.5 text-xs text-white outline-none focus:border-sky-400/70"
                      placeholder="按邮箱、昵称、角色筛选"
                      value={memberKeyword()}
                      onInput={(event) => setMemberKeyword(event.currentTarget.value)}
                    />
                    <button
                      class="rounded-lg border border-white/20 bg-white/10 px-3 py-1.5 text-xs text-white transition hover:bg-white/15"
                      disabled={teamBusy()}
                      onClick={reloadMembers}
                    >
                      {teamBusy() ? '刷新中…' : '刷新'}
                    </button>
                  </div>
                </div>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)]">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">成员列表</div>
                    <div class="max-h-[520px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
                      <table class="w-full text-sm">
                        <thead class="text-xs text-slate-300">
                          <tr>
                            <th class="px-3 py-2 text-left">成员</th>
                            <th class="px-3 py-2 text-left">状态</th>
                            <th class="px-3 py-2 text-left">角色</th>
                            <th class="px-3 py-2 text-right">操作</th>
                          </tr>
                        </thead>
                        <tbody>
                          <For each={filteredMembers()}>
                            {(member) => (
                              <tr class="border-t border-white/10">
                                <td class="px-3 py-2 text-white">
                                  <div class="font-medium">{member.nickname || '-'}</div>
                                  <div class="text-xs text-slate-300">{member.email}</div>
                                </td>
                                <td class="px-3 py-2 text-slate-200">{member.status || 'active'}</td>
                                <td class="px-3 py-2">
                                  <select
                                    class="w-full rounded-lg border border-white/15 bg-slate-950/50 px-2 py-1 text-xs text-white outline-none focus:border-sky-400/70"
                                    value={memberRoleDrafts()[member.id] || member.role}
                                    onChange={(event) =>
                                      setMemberRoleDrafts((drafts) => ({
                                        ...drafts,
                                        [member.id]: event.currentTarget.value,
                                      }))
                                    }
                                  >
                                    <For each={memberRoles}>
                                      {(role) => <option value={role}>{roleLabel(role)}</option>}
                                    </For>
                                  </select>
                                </td>
                                <td class="px-3 py-2 text-right">
                                  <button
                                    class="rounded-lg border border-sky-300/30 bg-sky-500/20 px-3 py-1 text-xs text-sky-100 transition hover:bg-sky-500/30 disabled:cursor-not-allowed disabled:opacity-40"
                                    disabled={teamBusy() || (memberRoleDrafts()[member.id] || member.role) === member.role}
                                    onClick={() => void onUpdateMemberRole(member.id)}
                                  >
                                    保存
                                  </button>
                                </td>
                              </tr>
                            )}
                          </For>
                          <Show when={filteredMembers().length === 0}>
                            <tr class="border-t border-white/10">
                              <td class="px-3 py-8 text-center text-xs text-slate-400" colSpan={4}>
                                暂无成员数据
                              </td>
                            </tr>
                          </Show>
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div class="space-y-4">
                    <div class="rounded-xl border border-white/10 bg-white/5 p-4">
                      <div class="text-sm font-medium text-white">角色说明</div>
                      <div class="mt-3 space-y-2 text-xs text-slate-300">
                        <div><span class="text-white">所有者：</span>保留最高权限，建议只保留极少账号。</div>
                        <div><span class="text-white">管理员：</span>负责审核、作废、结算和成员管理。</div>
                        <div><span class="text-white">采购 / 销售：</span>只做各自链路的录单和提交。</div>
                        <div><span class="text-white">仓库：</span>处理库存、盘点、调整和基础采购提交。</div>
                        <div><span class="text-white">审计：</span>只读查看结算和审计日志。</div>
                      </div>
                    </div>

                    <div class="rounded-xl border border-white/10 bg-white/5 p-4">
                      <div class="text-sm font-medium text-white">当前账号</div>
                      <div class="mt-3 rounded-lg border border-white/10 bg-slate-950/40 p-3 text-sm text-slate-200">
                        <div>{user()?.nickname || '-'}</div>
                        <div class="mt-1 text-xs text-slate-300">{user()?.email || '-'}</div>
                        <div class="mt-2 inline-flex rounded-full border border-white/15 px-2 py-1 text-[11px] text-white">
                          {roleLabel(user()?.role)}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </section>
            </Show>

            <Show when={panel() === 'assistant'}>
              <section class="rounded-2xl border border-white/10 bg-slate-900/65 p-4 backdrop-blur">
                <div class="flex flex-col gap-2 lg:flex-row lg:items-center">
                  <h2 class="text-lg font-semibold text-white">对话录单</h2>
                  <div class="ml-auto flex items-center gap-2">
                    <button
                      class="rounded-lg border border-white/20 bg-white/10 px-3 py-1.5 text-xs text-white transition hover:bg-white/15"
                      disabled={assistantBusy()}
                      onClick={onCreateConversation}
                    >
                      新建会话
                    </button>
                    <button
                      class="rounded-lg border border-white/20 bg-white/10 px-3 py-1.5 text-xs text-white transition hover:bg-white/15"
                      disabled={assistantBusy()}
                      onClick={resetAssistantFlow}
                    >
                      清空会话
                    </button>
                  </div>
                </div>

                <div class="mt-2 text-xs text-slate-300">会话ID：{conversationID() || '-'}</div>

                <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)]">
                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 flex items-center gap-2">
                      <div class="text-sm font-medium text-white">对话记录</div>
                      <button
                        class="ml-auto rounded-lg border border-emerald-300/30 bg-emerald-500/20 px-2 py-1 text-xs text-emerald-100 transition hover:bg-emerald-500/30 disabled:cursor-not-allowed disabled:opacity-40"
                        disabled={!canUseAssistant()}
                        onClick={onCommitAssistant}
                      >
                        提交为单据
                      </button>
                    </div>
                    <div class="h-[360px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40 p-3">
                      <For each={assistantChat()}>
                        {(item) => (
                          <div class={'mb-2 ' + (item.role === 'user' ? 'text-right' : 'text-left')}>
                            <div
                              class={
                                'inline-block max-w-[90%] rounded-xl border px-3 py-2 text-sm ' +
                                (item.role === 'user'
                                  ? 'border-sky-300/30 bg-sky-500/20 text-sky-50'
                                  : 'border-white/10 bg-white/10 text-slate-100')
                              }
                            >
                              {item.text}
                            </div>
                          </div>
                        )}
                      </For>
                      <Show when={assistantChat().length === 0}>
                        <div class="text-xs text-slate-400">
                          新建会话后输入示例：`入库` → `可乐 24 3.2` → `老王` → `确认`。
                        </div>
                      </Show>
                    </div>
                    <div class="mt-2 flex gap-2">
                      <input
                        class="w-full rounded-xl border border-white/15 bg-slate-950/50 px-3 py-2 text-sm text-white outline-none focus:border-sky-400/70"
                        value={assistantInput()}
                        disabled={!conversationID() || assistantBusy()}
                        placeholder="输入自然语言或结构化指令"
                        onInput={(event) => setAssistantInput(event.currentTarget.value)}
                        onKeyDown={(event) => {
                          if (event.key === 'Enter') void onSendAssistantMessage()
                        }}
                      />
                      <button
                        class="rounded-xl border border-white/20 bg-white/10 px-4 py-2 text-sm text-white transition hover:bg-white/15 disabled:cursor-not-allowed disabled:opacity-40"
                        disabled={!conversationID() || assistantBusy()}
                        onClick={() => void onSendAssistantMessage()}
                      >
                        发送
                      </button>
                    </div>
                  </div>

                  <div class="rounded-xl border border-white/10 bg-white/5 p-3">
                    <div class="mb-2 text-sm font-medium text-white">结构化草稿预览</div>
                    <div class="space-y-3">
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">意图</div>
                        <div class="mt-1 text-sm text-white">{draftIntent() || '-'}</div>
                      </div>
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">关键槽位</div>
                        <div class="mt-2 space-y-1 text-xs text-slate-200">
                          <div>供应商：{readDraftString(draftSlots().supplier_name) || '-'}</div>
                          <div>客户：{readDraftString(draftSlots().customer_name) || '-'}</div>
                          <div>仓库：{readDraftString(draftSlots().warehouse_name) || '-'}</div>
                        </div>
                      </div>
                      <div class="rounded-lg border border-white/10 bg-slate-950/40 p-3">
                        <div class="text-xs text-slate-300">明细行</div>
                        <div class="mt-2 max-h-48 overflow-auto space-y-2">
                          <For each={draftLines()}>
                            {(line) => (
                              <div class="rounded border border-white/10 bg-white/5 px-2 py-1 text-xs text-slate-100">
                                <div>商品：{readDraftString(line.product_name) || '-'}</div>
                                <div class="text-slate-300">
                                  数量：{String(line.qty ?? '-')} · 单价：{String(line.unit_price_cents ?? '-')} cents
                                </div>
                              </div>
                            )}
                          </For>
                          <Show when={draftLines().length === 0}>
                            <div class="rounded border border-dashed border-white/15 px-2 py-4 text-center text-xs text-slate-400">
                              暂无草稿明细
                            </div>
                          </Show>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </section>
            </Show>
          </main>
        </div>
      </div>
    </div>
  )
}

function SettlementTable(props: {
  title: string
  entries: SettlementEntry[]
  emptyText: string
  tone: 'emerald' | 'rose'
  selectedId?: string
  onSelect?: (id: string) => void
}) {
  return (
    <div class="rounded-xl border border-white/10 bg-white/5 p-3">
      <div class="mb-2 text-sm font-medium text-white">{props.title}</div>
      <div class="max-h-[460px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
        <table class="w-full text-xs">
          <thead class="text-slate-300">
            <tr>
              <th class="px-2 py-1 text-left">对象</th>
              <th class="px-2 py-1 text-left">单号</th>
              <th class="px-2 py-1 text-right">余额</th>
            </tr>
          </thead>
          <tbody>
            <For each={props.entries}>
              {(entry) => (
                <tr
                  class={
                    'border-t border-white/10 transition ' +
                    (props.onSelect ? 'cursor-pointer hover:bg-white/5 ' : '') +
                    (props.selectedId === entry.id ? 'bg-white/10' : '')
                  }
                  onClick={() => props.onSelect?.(entry.id)}
                >
                  <td class="px-2 py-1 text-slate-100">{entry.counterparty_name || '-'}</td>
                  <td class="px-2 py-1 text-slate-200">{entry.document_no || '-'}</td>
                  <td
                    class={
                      'px-2 py-1 text-right font-medium ' +
                      (props.tone === 'emerald' ? 'text-emerald-200' : 'text-rose-200')
                    }
                  >
                    {formatCurrency(entry.balance_cents)}
                  </td>
                </tr>
              )}
            </For>
            <Show when={props.entries.length === 0}>
              <tr class="border-t border-white/10">
                <td class="px-2 py-6 text-center text-slate-400" colSpan={3}>
                  {props.emptyText}
                </td>
              </tr>
            </Show>
          </tbody>
        </table>
      </div>
    </div>
  )
}

function PaymentTable(props: { title: string; records: PaymentRecord[]; emptyText: string }) {
  return (
    <div class="rounded-xl border border-white/10 bg-white/5 p-3">
      <div class="mb-2 text-sm font-medium text-white">{props.title}</div>
      <div class="max-h-[460px] overflow-auto rounded-lg border border-white/10 bg-slate-950/40">
        <table class="w-full text-xs">
          <thead class="text-slate-300">
            <tr>
              <th class="px-2 py-1 text-left">方向</th>
              <th class="px-2 py-1 text-left">对象</th>
              <th class="px-2 py-1 text-right">金额</th>
            </tr>
          </thead>
          <tbody>
            <For each={props.records}>
              {(record) => (
                <tr class="border-t border-white/10">
                  <td class="px-2 py-1">
                    <span
                      class={
                        'rounded-full px-2 py-0.5 ' +
                        (record.direction === 'IN'
                          ? 'bg-emerald-500/20 text-emerald-200'
                          : 'bg-rose-500/20 text-rose-200')
                      }
                    >
                      {record.direction === 'IN' ? '收款' : '付款'}
                    </span>
                  </td>
                  <td class="px-2 py-1 text-slate-100">{record.counterparty_name || '-'}</td>
                  <td class="px-2 py-1 text-right font-medium text-white">{formatCurrency(record.amount_cents)}</td>
                </tr>
              )}
            </For>
            <Show when={props.records.length === 0}>
              <tr class="border-t border-white/10">
                <td class="px-2 py-6 text-center text-slate-400" colSpan={3}>
                  {props.emptyText}
                </td>
              </tr>
            </Show>
          </tbody>
        </table>
      </div>
    </div>
  )
}

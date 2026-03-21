import { For, Match, Show, Switch, createEffect, createMemo, createSignal, onMount } from 'solid-js'
import {
  type AuditLog,
  type CounterpartySummary,
  type Draft,
  type InventoryItem,
  type PurchaseInbound,
  type SalesOutbound,
  type SettlementLedger,
  type SettlementTransaction,
  type StockAdjust,
  type StockAdjustLine,
  type StockCount,
  type StockCountLine,
  type StockMovement,
  type User,
  approvePurchaseInbound,
  approveSalesOutbound,
  approveStockAdjust,
  approveStockCount,
  cancelConversation,
  cancelPurchaseInbound,
  cancelSalesOutbound,
  cancelStockAdjust,
  cancelStockCount,
  clearTokens,
  commitConversation,
  createConversation,
  createPurchaseInbound,
  createSalesOutbound,
  createStockAdjust,
  createStockCount,
  consumeOIDCCallback,
  getAuthOptions,
  getErrorCode,
  getErrorMessage,
  getInventory,
  getMe,
  getPurchaseInbound,
  getSalesOutbound,
  getStockAdjust,
  getStockCount,
  getStockMovements,
  listAuditLogs,
  listCustomerReconciliation,
  listPayables,
  listPurchaseInbounds,
  listReceivables,
  listSalesOutbounds,
  listSettlementTransactions,
  listStockAdjusts,
  listStockCounts,
  listSupplierReconciliation,
  listUsers,
  login,
  register,
  registerPayment,
  registerReceipt,
  refreshAccessToken,
  sendMessage,
  startOIDCLogin,
  setTokens,
  submitPurchaseInbound,
  submitSalesOutbound,
  submitStockAdjust,
  submitStockCount,
  updateUserRole,
} from './api'

type ChatItem = { role: 'user' | 'assistant'; text: string }
type TabKey =
  | 'dashboard'
  | 'chat'
  | 'purchase'
  | 'sales'
  | 'counts'
  | 'adjusts'
  | 'inventory'
  | 'settlement'
  | 'team'
  | 'audit'

type PricedLineDraft = { product_name: string; qty: string; unit_price: string }
type CountLineDraft = { product_name: string; count_qty: string }
type AdjustLineDraft = { product_name: string; qty_delta: string }

const tabs: Array<{ key: TabKey; label: string }> = [
  { key: 'dashboard', label: '总览' },
  { key: 'chat', label: '问答录单' },
  { key: 'purchase', label: '采购入库' },
  { key: 'sales', label: '销售出库' },
  { key: 'counts', label: '盘点' },
  { key: 'adjusts', label: '调整' },
  { key: 'inventory', label: '库存' },
  { key: 'settlement', label: '结算' },
  { key: 'team', label: '成员' },
  { key: 'audit', label: '记录' },
]

const roleOptions = [
  { label: '所有者', value: 'owner' },
  { label: '管理员', value: 'admin' },
  { label: '采购', value: 'buyer' },
  { label: '销售', value: 'seller' },
  { label: '仓库', value: 'warehouse_clerk' },
  { label: '审计', value: 'auditor' },
]

function moneyToCents(value: string) {
  const normalized = value.trim()
  if (!normalized) return 0
  const parsed = Number(normalized)
  return Number.isFinite(parsed) ? Math.round(parsed * 100) : 0
}

function formatMoney(cents: number) {
  return `¥${(cents / 100).toFixed(2)}`
}

function formatDate(value?: string) {
  if (!value) return '未记录'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

function roleLabel(role?: string) {
  return (
    roleOptions.find((item) => item.value === role)?.label || role || '未设置'
  )
}

function statusLabel(status?: string) {
  switch (status) {
    case 'DRAFT':
      return '草稿'
    case 'PENDING_REVIEW':
      return '待审核'
    case 'COMPLETED':
      return '已完成'
    case 'CANCELED':
      return '已作废'
    default:
      return status || '未知'
  }
}

function badgeColor(status?: string) {
  switch (status) {
    case 'COMPLETED':
      return 'bg-emerald-500/15 text-emerald-200 border-emerald-400/20'
    case 'PENDING_REVIEW':
      return 'bg-amber-500/15 text-amber-200 border-amber-400/20'
    case 'CANCELED':
      return 'bg-rose-500/15 text-rose-200 border-rose-400/20'
    default:
      return 'bg-white/10 text-white/70 border-white/10'
  }
}

function movementLabel(type: string) {
  switch (type) {
    case 'INBOUND_PURCHASE':
      return '采购入库'
    case 'OUTBOUND_SALE':
      return '销售出库'
    case 'COUNT_CORRECTION':
      return '盘点修正'
    case 'ADJUST_UP':
      return '调整增加'
    case 'ADJUST_DOWN':
      return '调整减少'
    default:
      return type
  }
}

function emptyPricedLine(): PricedLineDraft {
  return { product_name: '', qty: '', unit_price: '' }
}

function emptyCountLine(): CountLineDraft {
  return { product_name: '', count_qty: '' }
}

function emptyAdjustLine(): AdjustLineDraft {
  return { product_name: '', qty_delta: '' }
}

function currentPathname() {
  if (typeof window === 'undefined') {
    return '/'
  }
  return window.location.pathname || '/'
}

function normalizeClientPath(raw: string) {
  if (typeof window === 'undefined') {
    return '/'
  }
  try {
    const url = new URL(raw || '/', window.location.origin)
    return `${url.pathname}${url.search}${url.hash}`
  } catch {
    return raw.startsWith('/') ? raw : '/'
  }
}

export default function App() {
  const [email, setEmail] = createSignal('demo@example.com')
  const [password, setPassword] = createSignal('password123')
  const [nickname, setNickname] = createSignal('演示账号')
  const [authMode, setAuthMode] = createSignal<'login' | 'register'>('login')
  const [authError, setAuthError] = createSignal('')
  const [authBusy, setAuthBusy] = createSignal(false)
  const [oidcEnabled, setOIDCEnabled] = createSignal(false)
  const [oidcBusy, setOIDCBusy] = createSignal(false)
  const [oidcCallbackBusy, setOIDCCallbackBusy] = createSignal(false)
  const [oidcCallbackError, setOIDCCallbackError] = createSignal('')
  const [locationPath, setLocationPath] = createSignal(currentPathname())
  const [currentUser, setCurrentUser] = createSignal<User | null>(null)

  const [activeTab, setActiveTab] = createSignal<TabKey>('dashboard')
  const [pageError, setPageError] = createSignal('')
  const [pageBusy, setPageBusy] = createSignal(false)

  const [conversationId, setConversationId] = createSignal('')
  const [chat, setChat] = createSignal<ChatItem[]>([])
  const [draft, setDraft] = createSignal<Draft | null>(null)
  const [chatInput, setChatInput] = createSignal('入库')

  const [purchaseDocs, setPurchaseDocs] = createSignal<PurchaseInbound[]>([])
  const [salesDocs, setSalesDocs] = createSignal<SalesOutbound[]>([])
  const [countDocs, setCountDocs] = createSignal<StockCount[]>([])
  const [adjustDocs, setAdjustDocs] = createSignal<StockAdjust[]>([])
  const [selectedPurchaseId, setSelectedPurchaseId] = createSignal('')
  const [selectedSalesId, setSelectedSalesId] = createSignal('')
  const [selectedCountId, setSelectedCountId] = createSignal('')
  const [selectedAdjustId, setSelectedAdjustId] = createSignal('')
  const [selectedPurchase, setSelectedPurchase] = createSignal<PurchaseInbound | null>(null)
  const [selectedSales, setSelectedSales] = createSignal<SalesOutbound | null>(null)
  const [selectedCount, setSelectedCount] = createSignal<StockCount | null>(null)
  const [selectedAdjust, setSelectedAdjust] = createSignal<StockAdjust | null>(null)

  const [inventory, setInventory] = createSignal<InventoryItem[]>([])
  const [movements, setMovements] = createSignal<StockMovement[]>([])

  const [receivables, setReceivables] = createSignal<SettlementLedger[]>([])
  const [payables, setPayables] = createSignal<SettlementLedger[]>([])
  const [customerSummary, setCustomerSummary] = createSignal<CounterpartySummary[]>([])
  const [supplierSummary, setSupplierSummary] = createSignal<CounterpartySummary[]>([])
  const [selectedLedgerId, setSelectedLedgerId] = createSignal('')
  const [ledgerTransactions, setLedgerTransactions] = createSignal<SettlementTransaction[]>([])
  const [settlementAmount, setSettlementAmount] = createSignal('')
  const [settlementRemark, setSettlementRemark] = createSignal('')

  const [users, setUsers] = createSignal<User[]>([])
  const [auditLogs, setAuditLogs] = createSignal<AuditLog[]>([])

  const [purchaseSupplier, setPurchaseSupplier] = createSignal('')
  const [purchaseRemark, setPurchaseRemark] = createSignal('')
  const [purchaseLines, setPurchaseLines] = createSignal<PricedLineDraft[]>([emptyPricedLine()])

  const [salesCustomer, setSalesCustomer] = createSignal('')
  const [salesRemark, setSalesRemark] = createSignal('')
  const [salesLines, setSalesLines] = createSignal<PricedLineDraft[]>([emptyPricedLine()])

  const [countRemark, setCountRemark] = createSignal('')
  const [countLines, setCountLines] = createSignal<CountLineDraft[]>([emptyCountLine()])

  const [adjustReason, setAdjustReason] = createSignal('')
  const [adjustRemark, setAdjustRemark] = createSignal('')
  const [adjustLines, setAdjustLines] = createSignal<AdjustLineDraft[]>([emptyAdjustLine()])

  const tokenReady = createMemo(() => Boolean(currentUser()))
  const isOIDCCallback = createMemo(() => locationPath() === '/auth/oidc/callback')
  const currentRole = createMemo(() => currentUser()?.role || '')
  const canReview = createMemo(() => ['owner', 'admin'].includes(currentRole()))
  const canViewSettlement = createMemo(() => ['owner', 'admin', 'auditor'].includes(currentRole()))
  const canManageSettlement = createMemo(() => ['owner', 'admin'].includes(currentRole()))
  const canManageUsers = createMemo(() => ['owner', 'admin'].includes(currentRole()))
  const canViewAudit = createMemo(() => ['owner', 'admin', 'auditor'].includes(currentRole()))

  const visibleTabs = createMemo(() =>
    tabs.filter((tab) => {
      if (tab.key === 'settlement') return canViewSettlement()
      if (tab.key === 'team') return canManageUsers()
      if (tab.key === 'audit') return canViewAudit()
      return true
    }),
  )

  const dashboardStats = createMemo(() => [
    { label: '采购单', value: purchaseDocs().length, copy: '已创建的采购入库单数量' },
    { label: '销售单', value: salesDocs().length, copy: '已创建的销售出库单数量' },
    { label: '盘点单', value: countDocs().length + adjustDocs().length, copy: '盘点与调整单据总数' },
    { label: '库存商品', value: inventory().length, copy: '当前有库存记录的商品数' },
  ])

  const selectedLedger = createMemo(() => {
    const id = selectedLedgerId()
    return receivables().find((item) => item.id === id) || payables().find((item) => item.id === id) || null
  })

  async function restoreSession() {
    const token = localStorage.getItem('cloudpsi_access_token')
    if (!token) return
    try {
      const user = await getMe()
      setCurrentUser(user)
    } catch (error) {
      const status = (error as { response?: { status?: number } })?.response?.status
      if (status === 401 && localStorage.getItem('cloudpsi_refresh_token')) {
        try {
          await refreshAccessToken()
          const user = await getMe()
          setCurrentUser(user)
          return
        } catch {
          // fall through to clear stale session
        }
      }
      clearTokens()
      setCurrentUser(null)
      setAuthMode('login')
    }
  }

  async function loadAuthOptions() {
    try {
      const options = await getAuthOptions()
      setOIDCEnabled(Boolean(options.oidc_enabled))
    } catch {
      setOIDCEnabled(false)
    }
  }

  async function handleOIDCCallback() {
    setOIDCCallbackBusy(true)
    setOIDCCallbackError('')
    setAuthError('')

    try {
      const next = normalizeClientPath(consumeOIDCCallback(window.location.hash))
      const user = await getMe()
      setCurrentUser(user)
      setActiveTab('dashboard')
      window.history.replaceState({}, '', next)
      setLocationPath(currentPathname())
      await loadForTab('dashboard')
    } catch (error) {
      clearTokens()
      setCurrentUser(null)
      setAuthMode('login')
      setOIDCCallbackError(getErrorMessage(error, '这次统一登录没有完成，请回到登录页再试一次'))
    } finally {
      setOIDCCallbackBusy(false)
    }
  }

  async function initializeAuth() {
    await loadAuthOptions()
    if (isOIDCCallback()) {
      await handleOIDCCallback()
      return
    }
    await restoreSession()
  }

  onMount(() => {
    void initializeAuth()
  })

  createEffect(() => {
    if (!tokenReady()) return
    void loadForTab(activeTab())
  })

  async function loadForTab(tab: TabKey) {
    setPageBusy(true)
    setPageError('')
    try {
      switch (tab) {
        case 'dashboard':
          await Promise.all([
            loadPurchaseDocs(),
            loadSalesDocs(),
            loadCountDocs(),
            loadAdjustDocs(),
            loadInventoryView(),
            ...(canViewSettlement() ? [loadReceivablesView(), loadPayablesView()] : []),
          ])
          break
        case 'purchase':
          await loadPurchaseDocs()
          break
        case 'sales':
          await loadSalesDocs()
          break
        case 'counts':
          await Promise.all([loadCountDocs(), loadAdjustDocs()])
          break
        case 'adjusts':
          await loadAdjustDocs()
          break
        case 'inventory':
          await loadInventoryView()
          break
        case 'settlement':
          await Promise.all([loadReceivablesView(), loadPayablesView(), loadReconciliation()])
          if (selectedLedgerId()) {
            await loadLedgerTransactions(selectedLedgerId())
          }
          break
        case 'team':
          await loadUsers()
          break
        case 'audit':
          await loadAuditLogs()
          break
        default:
          break
      }
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法读取当前页面数据'))
    } finally {
      setPageBusy(false)
    }
  }

  async function handleAuth() {
    setAuthBusy(true)
    setAuthError('')
    try {
      const result =
        authMode() === 'register'
          ? await register(email(), password(), nickname())
          : await login(email(), password())
      setTokens(result.access_token, result.refresh_token)
      setCurrentUser(result.user)
      setActiveTab('dashboard')
      await loadForTab('dashboard')
    } catch (error) {
      if (authMode() === 'register' && getErrorCode(error) === 'EMAIL_EXISTS') {
        setAuthMode('login')
        setAuthError('这个邮箱已经注册过，已切换到登录，请直接输入密码登录')
        return
      }
      setAuthError(
        getErrorMessage(
          error,
          authMode() === 'register' ? '暂时无法完成注册' : '暂时无法登录',
        ),
      )
    } finally {
      setAuthBusy(false)
    }
  }

  function handleOIDCLogin() {
    if (oidcBusy() || !oidcEnabled()) return
    setOIDCBusy(true)
    setAuthError('')
    try {
      startOIDCLogin('/')
    } catch (error) {
      setOIDCBusy(false)
      setAuthError(getErrorMessage(error, '暂时无法发起统一登录'))
    }
  }

  function returnToLogin() {
    window.history.replaceState({}, '', '/')
    setLocationPath(currentPathname())
    setOIDCCallbackError('')
    setAuthError('')
    setAuthMode('login')
  }

  function handleLogout() {
    const nextEmail = currentUser()?.email || email()
    clearTokens()
    setCurrentUser(null)
    setConversationId('')
    setChat([])
    setDraft(null)
    setPageError('')
    setAuthError('')
    setAuthMode('login')
    setActiveTab('dashboard')
    setEmail(nextEmail)
    setPassword('')
    setNickname('演示账号')
  }

  async function ensureConversation() {
    if (conversationId()) return conversationId()
    const data = await createConversation()
    setConversationId(data.conversation_id)
    setChat([])
    setDraft(null)
    return data.conversation_id
  }

  async function sendChatMessage() {
    const text = chatInput().trim()
    if (!text) return
    const id = await ensureConversation()
    setPageBusy(true)
    setChat((items) => [...items, { role: 'user', text }])
    setChatInput('')
    try {
      const data = await sendMessage(id, text)
      setDraft(data.draft)
      setChat((items) => [...items, { role: 'assistant', text: data.reply.text }])
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法发送消息'))
    } finally {
      setPageBusy(false)
    }
  }

  async function commitChat() {
    if (!conversationId()) return
    setPageBusy(true)
    try {
      const result = await commitConversation(conversationId())
      setChat((items) => [
        ...items,
        { role: 'assistant', text: `已提交：${result.doc_no}（${statusLabel(result.status)}）` },
      ])
      if (result.doc_type === 'purchase_inbound') {
        await loadPurchaseDocs()
        setActiveTab('purchase')
      } else if (result.doc_type === 'sales_outbound') {
        await loadSalesDocs()
        setActiveTab('sales')
      } else if (result.doc_type === 'stock_count') {
        await loadCountDocs()
        setActiveTab('counts')
      } else if (result.doc_type === 'stock_adjust') {
        await loadAdjustDocs()
        setActiveTab('adjusts')
      }
      await loadInventoryView()
      await loadAuditLogs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法提交当前会话'))
    } finally {
      setPageBusy(false)
    }
  }

  async function cancelChatConversation() {
    if (!conversationId()) return
    await cancelConversation(conversationId())
    setConversationId('')
    setChat([])
    setDraft(null)
  }

  async function loadPurchaseDocs() {
    const items = await listPurchaseInbounds()
    setPurchaseDocs(items)
    const currentId = selectedPurchaseId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedPurchaseId(nextId)
    setSelectedPurchase(nextId ? await getPurchaseInbound(nextId) : null)
  }

  async function loadSalesDocs() {
    const items = await listSalesOutbounds()
    setSalesDocs(items)
    const currentId = selectedSalesId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedSalesId(nextId)
    setSelectedSales(nextId ? await getSalesOutbound(nextId) : null)
  }

  async function loadCountDocs() {
    const items = await listStockCounts()
    setCountDocs(items)
    const currentId = selectedCountId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedCountId(nextId)
    setSelectedCount(nextId ? await getStockCount(nextId) : null)
  }

  async function loadAdjustDocs() {
    const items = await listStockAdjusts()
    setAdjustDocs(items)
    const currentId = selectedAdjustId()
    const nextId = items.find((item) => item.id === currentId)?.id || items[0]?.id || ''
    setSelectedAdjustId(nextId)
    setSelectedAdjust(nextId ? await getStockAdjust(nextId) : null)
  }

  async function loadInventoryView() {
    const data = await getInventory()
    setInventory(data.items)
    setMovements(await getStockMovements())
  }

  async function loadReceivablesView() {
    setReceivables(await listReceivables())
  }

  async function loadPayablesView() {
    setPayables(await listPayables())
  }

  async function loadReconciliation() {
    setCustomerSummary(await listCustomerReconciliation())
    setSupplierSummary(await listSupplierReconciliation())
  }

  async function loadLedgerTransactions(ledgerId: string) {
    setSelectedLedgerId(ledgerId)
    setLedgerTransactions(await listSettlementTransactions(ledgerId))
  }

  async function loadUsers() {
    setUsers(await listUsers())
  }

  async function loadAuditLogs() {
    setAuditLogs(await listAuditLogs())
  }

  async function createPurchaseDraft() {
    setPageBusy(true)
    try {
      const lines = purchaseLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: moneyToCents(line.unit_price),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createPurchaseInbound({
        supplier_name: purchaseSupplier().trim(),
        remark: purchaseRemark().trim(),
        lines,
      })
      setPurchaseSupplier('')
      setPurchaseRemark('')
      setPurchaseLines([emptyPricedLine()])
      await loadPurchaseDocs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法创建采购入库单'))
    } finally {
      setPageBusy(false)
    }
  }

  async function createSalesDraft() {
    setPageBusy(true)
    try {
      const lines = salesLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty: Number(line.qty),
          unit_price_cents: moneyToCents(line.unit_price),
        }))
        .filter((line) => line.product_name && line.qty > 0)
      await createSalesOutbound({
        customer_name: salesCustomer().trim(),
        remark: salesRemark().trim(),
        lines,
      })
      setSalesCustomer('')
      setSalesRemark('')
      setSalesLines([emptyPricedLine()])
      await loadSalesDocs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法创建销售出库单'))
    } finally {
      setPageBusy(false)
    }
  }

  async function createCountDraft() {
    setPageBusy(true)
    try {
      const lines = countLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          count_qty: Number(line.count_qty),
        }))
        .filter((line) => line.product_name && line.count_qty >= 0)
      await createStockCount({ remark: countRemark().trim(), lines })
      setCountRemark('')
      setCountLines([emptyCountLine()])
      await loadCountDocs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法创建盘点单'))
    } finally {
      setPageBusy(false)
    }
  }

  async function createAdjustDraft() {
    setPageBusy(true)
    try {
      const lines = adjustLines()
        .map((line) => ({
          product_name: line.product_name.trim(),
          qty_delta: Number(line.qty_delta),
        }))
        .filter((line) => line.product_name && line.qty_delta !== 0)
      await createStockAdjust({
        reason: adjustReason().trim(),
        remark: adjustRemark().trim(),
        lines,
      })
      setAdjustReason('')
      setAdjustRemark('')
      setAdjustLines([emptyAdjustLine()])
      await loadAdjustDocs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法创建调整单'))
    } finally {
      setPageBusy(false)
    }
  }

  async function takeDocumentAction(kind: 'purchase' | 'sales' | 'count' | 'adjust', action: 'submit' | 'approve' | 'cancel', id: string) {
    setPageBusy(true)
    try {
      if (kind === 'purchase') {
        if (action === 'submit') await submitPurchaseInbound(id)
        if (action === 'approve') await approvePurchaseInbound(id)
        if (action === 'cancel') await cancelPurchaseInbound(id)
        await loadPurchaseDocs()
      }
      if (kind === 'sales') {
        if (action === 'submit') await submitSalesOutbound(id)
        if (action === 'approve') await approveSalesOutbound(id)
        if (action === 'cancel') await cancelSalesOutbound(id)
        await loadSalesDocs()
      }
      if (kind === 'count') {
        if (action === 'submit') await submitStockCount(id)
        if (action === 'approve') await approveStockCount(id)
        if (action === 'cancel') await cancelStockCount(id)
        await loadCountDocs()
      }
      if (kind === 'adjust') {
        if (action === 'submit') await submitStockAdjust(id)
        if (action === 'approve') await approveStockAdjust(id)
        if (action === 'cancel') await cancelStockAdjust(id)
        await loadAdjustDocs()
      }
      await loadInventoryView()
      await loadAuditLogs()
      await Promise.all([loadReceivablesView(), loadPayablesView()])
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法更新单据状态'))
    } finally {
      setPageBusy(false)
    }
  }

  async function saveSettlement(kind: 'receipt' | 'payment') {
    const ledger = selectedLedger()
    if (!ledger) return
    const amount = moneyToCents(settlementAmount())
    if (amount <= 0) {
      setPageError('请填写有效金额')
      return
    }
    setPageBusy(true)
    try {
      if (kind === 'receipt') {
        await registerReceipt(ledger.id, amount, settlementRemark().trim())
      } else {
        await registerPayment(ledger.id, amount, settlementRemark().trim())
      }
      setSettlementAmount('')
      setSettlementRemark('')
      await Promise.all([loadReceivablesView(), loadPayablesView(), loadLedgerTransactions(ledger.id)])
      await loadAuditLogs()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法登记结算'))
    } finally {
      setPageBusy(false)
    }
  }

  async function saveUserRole(userId: string, role: string) {
    setPageBusy(true)
    try {
      await updateUserRole(userId, role)
      await loadUsers()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法更新角色'))
    } finally {
      setPageBusy(false)
    }
  }

  function updatePricedLine(setter: (value: PricedLineDraft[]) => void, items: PricedLineDraft[], index: number, key: keyof PricedLineDraft, value: string) {
    setter(items.map((item, idx) => (idx === index ? { ...item, [key]: value } : item)))
  }

  function updateCountLine(setter: (value: CountLineDraft[]) => void, items: CountLineDraft[], index: number, value: CountLineDraft) {
    setter(items.map((item, idx) => (idx === index ? value : item)))
  }

  function updateAdjustLine(setter: (value: AdjustLineDraft[]) => void, items: AdjustLineDraft[], index: number, value: AdjustLineDraft) {
    setter(items.map((item, idx) => (idx === index ? value : item)))
  }

  function draftSummary() {
    const current = draft()
    if (!current) return null
    return {
      intent: current.intent,
      slots: Object.entries(current.slots || {}),
      lines: current.lines || [],
    }
  }

  return (
    <div class="min-h-full bg-[#0b1220] text-slate-100">
      <header class="border-b border-white/10 bg-white/5 px-5 py-4 backdrop-blur">
        <div class="flex items-center gap-3">
          <div>
            <div class="text-lg font-semibold">CloudPSI</div>
            <div class="text-xs text-white/50">进销存业务台 v0.2</div>
          </div>
          <Show when={tokenReady()}>
            <div class="ml-auto flex items-center gap-3">
              <div class="rounded-full border border-white/10 bg-white/5 px-3 py-1 text-sm">
                {currentUser()?.nickname} · {roleLabel(currentRole())}
              </div>
              <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={handleLogout}>
                退出
              </button>
            </div>
          </Show>
        </div>
      </header>

      <main class="mx-auto flex max-w-[1600px] flex-col gap-4 p-4">
        <Show
          when={tokenReady()}
          fallback={
            <Show
              when={!isOIDCCallback()}
              fallback={
                <section class="mx-auto grid w-full max-w-[760px] gap-4">
                  <div class="rounded-2xl border border-white/10 bg-white/5 p-6">
                    <div class="text-sm uppercase tracking-[0.22em] text-cyan-200/80">OIDC Callback</div>
                    <h1 class="mt-4 text-3xl font-semibold leading-tight">
                      {oidcCallbackBusy() ? '正在接收懒猫统一登录凭证' : '统一登录没有完成'}
                    </h1>
                    <p class="mt-4 text-base leading-7 text-white/70">
                      {oidcCallbackBusy()
                        ? 'CloudPSI 正在把微服账号换成本地会话，并恢复当前库存工作台。'
                        : oidcCallbackError() || '请回到登录页重新发起统一登录。'}
                    </p>
                    <div class="mt-6 flex flex-wrap gap-3">
                      <Show when={!oidcCallbackBusy()}>
                        <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" onClick={returnToLogin}>
                          返回登录页
                        </button>
                        <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={() => void handleOIDCCallback()}>
                          重新解析回调
                        </button>
                      </Show>
                    </div>
                  </div>
                </section>
              }
            >
              <section class="grid gap-4 lg:grid-cols-[360px_minmax(0,1fr)]">
                <div class="rounded-2xl border border-white/10 bg-white/5 p-5">
                  <div class="mb-4 text-lg font-semibold">{authMode() === 'login' ? '登录账号' : '创建账号'}</div>
                  <div class="space-y-3">
                    <Show when={oidcEnabled()}>
                      <button class="w-full rounded-xl bg-sky-400 px-4 py-3 font-medium text-slate-950 disabled:opacity-60" disabled={oidcBusy()} onClick={handleOIDCLogin}>
                        {oidcBusy() ? '正在跳转统一登录...' : '使用懒猫账号登录'}
                      </button>
                      <div class="rounded-xl border border-sky-400/20 bg-sky-500/10 px-3 py-2 text-sm leading-6 text-sky-100">
                        统一登录会直接关联当前微服身份。本地账号登录和注册仍然可用。
                      </div>
                      <div class="flex items-center gap-3 py-1 text-xs uppercase tracking-[0.22em] text-white/35">
                        <span class="h-px flex-1 bg-white/10" />
                        <span>本地账号</span>
                        <span class="h-px flex-1 bg-white/10" />
                      </div>
                    </Show>
                    <label class="block text-sm text-white/70">
                      邮箱
                      <input class="mt-1 w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 outline-none" value={email()} onInput={(e) => setEmail(e.currentTarget.value)} />
                    </label>
                    <label class="block text-sm text-white/70">
                      密码
                      <input class="mt-1 w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 outline-none" type="password" value={password()} onInput={(e) => setPassword(e.currentTarget.value)} />
                    </label>
                    <Show when={authMode() === 'register'}>
                      <label class="block text-sm text-white/70">
                        昵称
                        <input class="mt-1 w-full rounded-xl border border-white/10 bg-black/20 px-3 py-2 outline-none" value={nickname()} onInput={(e) => setNickname(e.currentTarget.value)} />
                      </label>
                    </Show>
                    <button class="w-full rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-60" disabled={authBusy()} onClick={handleAuth}>
                      {authMode() === 'login' ? '登录' : '注册并进入'}
                    </button>
                    <button class="w-full rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={() => setAuthMode(authMode() === 'login' ? 'register' : 'login')}>
                      {authMode() === 'login' ? '没有账号？去注册' : '已有账号？去登录'}
                    </button>
                    <Show when={authError()}>
                      <div class="rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-sm text-rose-200">{authError()}</div>
                    </Show>
                  </div>
                </div>
                <div class="rounded-2xl border border-white/10 bg-gradient-to-br from-cyan-500/15 via-transparent to-emerald-500/10 p-6">
                  <div class="text-sm uppercase tracking-[0.22em] text-cyan-200/80">Business Console</div>
                  <h1 class="mt-4 max-w-3xl text-4xl font-semibold leading-tight">把采购、销售、盘点、调整和结算都放进同一套库存台账。</h1>
                  <p class="mt-4 max-w-3xl text-base leading-7 text-white/70">
                    这版先把真实业务闭环接出来：采购入库、销售出库、盘点调整、库存流水、应收应付、成员权限和操作记录都会在同一个页面里联动。
                  </p>
                </div>
              </section>
            </Show>
          }
        >
          <Show when={pageError()}>
            <div class="rounded-xl border border-amber-400/20 bg-amber-500/10 px-4 py-3 text-sm text-amber-100">{pageError()}</div>
          </Show>

          <nav class="flex flex-wrap gap-2">
            <For each={visibleTabs()}>
              {(tab) => (
                <button
                  class={`rounded-xl px-4 py-2 text-sm font-medium transition ${
                    activeTab() === tab.key
                      ? 'bg-white text-slate-950'
                      : 'border border-white/10 bg-white/5 text-white/80 hover:bg-white/10'
                  }`}
                  onClick={() => setActiveTab(tab.key)}
                >
                  {tab.label}
                </button>
              )}
            </For>
          </nav>

          <Show when={pageBusy()}>
            <div class="text-sm text-white/60">正在更新数据...</div>
          </Show>

          <Switch>
            <Match when={activeTab() === 'dashboard'}>
              <section class="grid gap-4 xl:grid-cols-4">
                <For each={dashboardStats()}>
                  {(item) => (
                    <article class="rounded-2xl border border-white/10 bg-white/5 p-5">
                      <div class="text-sm text-white/60">{item.label}</div>
                      <div class="mt-3 text-3xl font-semibold">{item.value}</div>
                      <p class="mt-3 text-sm leading-6 text-white/60">{item.copy}</p>
                    </article>
                  )}
                </For>
              </section>
            </Match>

            <Match when={activeTab() === 'chat'}>
              <section class="grid gap-4 xl:grid-cols-[minmax(0,1.4fr)_420px]">
                <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                  <div class="mb-3 flex items-center justify-between">
                    <div>
                      <div class="text-lg font-semibold">问答录单</div>
                      <div class="text-sm text-white/60">支持采购入库、销售出库、盘点和调整。</div>
                    </div>
                    <div class="flex gap-2">
                      <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => void ensureConversation()}>
                        新建会话
                      </button>
                      <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!conversationId()} onClick={() => void cancelChatConversation()}>
                        结束会话
                      </button>
                    </div>
                  </div>

                  <div class="min-h-[320px] space-y-3 rounded-2xl border border-white/10 bg-black/20 p-4">
                    <For each={chat()}>
                      {(item) => (
                        <div class={item.role === 'user' ? 'text-right' : 'text-left'}>
                          <div class={`inline-block max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-6 ${
                            item.role === 'user'
                              ? 'bg-sky-500/20 text-sky-50'
                              : 'border border-white/10 bg-white/5 text-white'
                          }`}>
                            {item.text}
                          </div>
                        </div>
                      )}
                    </For>
                    <Show when={chat().length === 0}>
                      <div class="text-sm text-white/50">先输入“入库 / 出库 / 盘点 / 调整”开始一笔录单。</div>
                    </Show>
                  </div>

                  <div class="mt-3 flex gap-2">
                    <input
                      class="flex-1 rounded-xl border border-white/10 bg-black/20 px-3 py-3 outline-none"
                      value={chatInput()}
                      onInput={(e) => setChatInput(e.currentTarget.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') void sendChatMessage()
                      }}
                      placeholder="例如：入库、出库、盘点、调整"
                    />
                    <button class="rounded-xl bg-sky-500 px-4 py-3 font-medium text-slate-950" onClick={() => void sendChatMessage()}>
                      发送
                    </button>
                    <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm disabled:opacity-50" disabled={!draft()} onClick={() => void commitChat()}>
                      确认提交
                    </button>
                  </div>
                </article>

                <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                  <div class="text-lg font-semibold">当前草稿</div>
                  <Show
                    when={draftSummary()}
                    fallback={<div class="mt-3 text-sm text-white/50">这里会显示当前会话已经补齐的单据信息。</div>}
                  >
                    {(summary) => (
                      <div class="mt-4 space-y-4">
                        <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                          <div class="text-white/50">意图</div>
                          <div class="mt-1 font-medium">{summary().intent || '未识别'}</div>
                        </div>
                        <Show when={summary().slots.length}>
                          <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                            <div class="mb-2 text-white/50">已补齐字段</div>
                            <For each={summary().slots}>
                              {(item) => (
                                <div class="flex items-center justify-between border-t border-white/10 py-2 first:border-0 first:pt-0">
                                  <span class="text-white/60">{item[0]}</span>
                                  <span>{String(item[1])}</span>
                                </div>
                              )}
                            </For>
                          </div>
                        </Show>
                        <Show when={summary().lines.length}>
                          <div class="rounded-xl border border-white/10 bg-black/20 p-4 text-sm">
                            <div class="mb-2 text-white/50">明细行</div>
                            <For each={summary().lines}>
                              {(line) => (
                                <div class="mb-2 rounded-lg border border-white/10 bg-white/5 p-3 last:mb-0">
                                  <div>{String(line.product_name || '-')}</div>
                                  <div class="mt-1 text-xs text-white/60">
                                    数量：{String(line.qty ?? line.count_qty ?? line.qty_delta ?? '-')}
                                    <Show when={line.unit_price_cents != null}>
                                      <> · 单价：{formatMoney(Number(line.unit_price_cents || 0))}</>
                                    </Show>
                                  </div>
                                </div>
                              )}
                            </For>
                          </div>
                        </Show>
                      </div>
                    )}
                  </Show>
                </article>
              </section>
            </Match>

            <Match when={activeTab() === 'purchase'}>
              <DocumentSection
                title="采购入库"
                subtitle="先录入采购草稿，再提交审核或直接完成。"
                createLabel="新建采购单"
                lines={purchaseLines()}
                onAddLine={() => setPurchaseLines((items) => [...items, emptyPricedLine()])}
                onRemoveLine={(index) => setPurchaseLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
                lineEditor={(line, index) => (
                  <PricedLineEditor
                    line={line}
                    onChange={(key, value) => updatePricedLine(setPurchaseLines, purchaseLines(), index, key, value)}
                  />
                )}
                form={
                  <>
                    <LabeledField label="供应商">
                      <input class="input" value={purchaseSupplier()} onInput={(e) => setPurchaseSupplier(e.currentTarget.value)} />
                    </LabeledField>
                    <LabeledField label="备注">
                      <input class="input" value={purchaseRemark()} onInput={(e) => setPurchaseRemark(e.currentTarget.value)} />
                    </LabeledField>
                  </>
                }
                onCreate={() => void createPurchaseDraft()}
                documents={purchaseDocs()}
                selectedId={selectedPurchaseId()}
                selectedDoc={selectedPurchase()}
                onSelect={(id) => {
                  setSelectedPurchaseId(id)
                  void getPurchaseInbound(id).then(setSelectedPurchase)
                }}
                renderDoc={(doc) => (
                  <DocumentDetail
                    title={doc.no}
                    status={doc.status}
                    summary={`${doc.supplier_name} · ${formatDate(doc.occurred_at)}`}
                    lines={doc.lines || []}
                    onSubmit={() => void takeDocumentAction('purchase', 'submit', doc.id)}
                    onApprove={() => void takeDocumentAction('purchase', 'approve', doc.id)}
                    onCancel={() => void takeDocumentAction('purchase', 'cancel', doc.id)}
                    canReview={canReview()}
                  />
                )}
              />
            </Match>

            <Match when={activeTab() === 'sales'}>
              <DocumentSection
                title="销售出库"
                subtitle="销售单审核完成后会真实扣减库存。"
                createLabel="新建销售单"
                lines={salesLines()}
                onAddLine={() => setSalesLines((items) => [...items, emptyPricedLine()])}
                onRemoveLine={(index) => setSalesLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
                lineEditor={(line, index) => (
                  <PricedLineEditor
                    line={line}
                    onChange={(key, value) => updatePricedLine(setSalesLines, salesLines(), index, key, value)}
                  />
                )}
                form={
                  <>
                    <LabeledField label="客户">
                      <input class="input" value={salesCustomer()} onInput={(e) => setSalesCustomer(e.currentTarget.value)} />
                    </LabeledField>
                    <LabeledField label="备注">
                      <input class="input" value={salesRemark()} onInput={(e) => setSalesRemark(e.currentTarget.value)} />
                    </LabeledField>
                  </>
                }
                onCreate={() => void createSalesDraft()}
                documents={salesDocs()}
                selectedId={selectedSalesId()}
                selectedDoc={selectedSales()}
                onSelect={(id) => {
                  setSelectedSalesId(id)
                  void getSalesOutbound(id).then(setSelectedSales)
                }}
                renderDoc={(doc) => (
                  <DocumentDetail
                    title={doc.no}
                    status={doc.status}
                    summary={`${doc.customer_name} · ${formatDate(doc.occurred_at)}`}
                    lines={doc.lines || []}
                    onSubmit={() => void takeDocumentAction('sales', 'submit', doc.id)}
                    onApprove={() => void takeDocumentAction('sales', 'approve', doc.id)}
                    onCancel={() => void takeDocumentAction('sales', 'cancel', doc.id)}
                    canReview={canReview()}
                  />
                )}
              />
            </Match>

            <Match when={activeTab() === 'counts'}>
              <DocumentSection
                title="盘点"
                subtitle="盘点单会把账面库存修正到实际数量。"
                createLabel="新建盘点单"
                lines={countLines()}
                onAddLine={() => setCountLines((items) => [...items, emptyCountLine()])}
                onRemoveLine={(index) => setCountLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
                lineEditor={(line, index) => (
                  <CountLineEditor
                    line={line}
                    onChange={(value) => updateCountLine(setCountLines, countLines(), index, value)}
                  />
                )}
                form={
                  <LabeledField label="备注">
                    <input class="input" value={countRemark()} onInput={(e) => setCountRemark(e.currentTarget.value)} />
                  </LabeledField>
                }
                onCreate={() => void createCountDraft()}
                documents={countDocs()}
                selectedId={selectedCountId()}
                selectedDoc={selectedCount()}
                onSelect={(id) => {
                  setSelectedCountId(id)
                  void getStockCount(id).then(setSelectedCount)
                }}
                renderDoc={(doc) => (
                  <DocumentDetail
                    title={doc.no}
                    status={doc.status}
                    summary={`盘点日期 · ${formatDate(doc.occurred_at)}`}
                    lines={(doc.lines || []).map((line: StockCountLine) => ({
                      product_name: line.product_name,
                      qty: line.count_qty,
                      note: `账面 ${line.snapshot_qty ?? 0}，差异 ${line.difference_qty ?? 0}`,
                    }))}
                    onSubmit={() => void takeDocumentAction('count', 'submit', doc.id)}
                    onApprove={() => void takeDocumentAction('count', 'approve', doc.id)}
                    onCancel={() => void takeDocumentAction('count', 'cancel', doc.id)}
                    canReview={canReview()}
                  />
                )}
              />
            </Match>

            <Match when={activeTab() === 'adjusts'}>
              <DocumentSection
                title="调整"
                subtitle="用于处理报损、报溢和其他库存修正。"
                createLabel="新建调整单"
                lines={adjustLines()}
                onAddLine={() => setAdjustLines((items) => [...items, emptyAdjustLine()])}
                onRemoveLine={(index) => setAdjustLines((items) => items.filter((_, idx) => idx !== index || items.length === 1))}
                lineEditor={(line, index) => (
                  <AdjustLineEditor
                    line={line}
                    onChange={(value) => updateAdjustLine(setAdjustLines, adjustLines(), index, value)}
                  />
                )}
                form={
                  <>
                    <LabeledField label="调整原因">
                      <input class="input" value={adjustReason()} onInput={(e) => setAdjustReason(e.currentTarget.value)} />
                    </LabeledField>
                    <LabeledField label="备注">
                      <input class="input" value={adjustRemark()} onInput={(e) => setAdjustRemark(e.currentTarget.value)} />
                    </LabeledField>
                  </>
                }
                onCreate={() => void createAdjustDraft()}
                documents={adjustDocs()}
                selectedId={selectedAdjustId()}
                selectedDoc={selectedAdjust()}
                onSelect={(id) => {
                  setSelectedAdjustId(id)
                  void getStockAdjust(id).then(setSelectedAdjust)
                }}
                renderDoc={(doc) => (
                  <DocumentDetail
                    title={doc.no}
                    status={doc.status}
                    summary={`${doc.reason} · ${formatDate(doc.occurred_at)}`}
                    lines={(doc.lines || []).map((line: StockAdjustLine) => ({
                      product_name: line.product_name,
                      qty: line.qty_delta,
                    }))}
                    onSubmit={() => void takeDocumentAction('adjust', 'submit', doc.id)}
                    onApprove={() => void takeDocumentAction('adjust', 'approve', doc.id)}
                    onCancel={() => void takeDocumentAction('adjust', 'cancel', doc.id)}
                    canReview={canReview()}
                  />
                )}
              />
            </Match>

            <Match when={activeTab() === 'inventory'}>
              <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
                <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                  <div class="mb-3 flex items-center justify-between">
                    <div>
                      <div class="text-lg font-semibold">库存汇总</div>
                      <div class="text-sm text-white/60">按商品查看当前账面库存。</div>
                    </div>
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => void loadInventoryView()}>
                      刷新
                    </button>
                  </div>
                  <div class="space-y-2">
                    <For each={inventory()}>
                      {(item) => (
                        <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                          <div class="font-medium">{item.product_name}</div>
                          <div class="mt-1 text-sm text-white/60">库存数量：{item.on_hand_qty}</div>
                        </div>
                      )}
                    </For>
                    <Show when={inventory().length === 0}>
                      <div class="text-sm text-white/50">还没有库存记录。</div>
                    </Show>
                  </div>
                </article>
                <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                  <div class="mb-3 flex items-center justify-between">
                    <div>
                      <div class="text-lg font-semibold">库存流水</div>
                      <div class="text-sm text-white/60">所有库存变化都以流水为准。</div>
                    </div>
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => void loadInventoryView()}>
                      刷新
                    </button>
                  </div>
                  <div class="space-y-2">
                    <For each={movements()}>
                      {(item) => (
                        <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                          <div class="flex items-center justify-between gap-2">
                            <div class="font-medium">{movementLabel(item.movement_type)}</div>
                            <div class="text-sm">{item.qty_delta > 0 ? `+${item.qty_delta}` : item.qty_delta}</div>
                          </div>
                          <div class="mt-1 text-xs text-white/60">
                            单据 {item.doc_no} · {item.product_id} · {formatDate(item.occurred_at)}
                          </div>
                        </div>
                      )}
                    </For>
                    <Show when={movements().length === 0}>
                      <div class="text-sm text-white/50">还没有库存流水。</div>
                    </Show>
                  </div>
                </article>
              </section>
            </Match>

            <Match when={activeTab() === 'settlement'}>
              <section class="grid gap-4 xl:grid-cols-[minmax(0,1.2fr)_420px]">
                <div class="space-y-4">
                  <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div class="mb-3 text-lg font-semibold">应收账款</div>
                    <div class="space-y-2">
                      <For each={receivables()}>
                        {(item) => (
                          <button
                            class={`w-full rounded-xl border px-3 py-3 text-left ${
                              selectedLedgerId() === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                            }`}
                            onClick={() => void loadLedgerTransactions(item.id)}
                          >
                            <div class="flex items-center justify-between">
                              <div class="font-medium">{item.counterparty_name}</div>
                              <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(item.status)}`}>{statusLabel(item.status)}</span>
                            </div>
                            <div class="mt-1 text-sm text-white/60">
                              {item.source_doc_no} · 未结 {formatMoney(item.amount_outstanding_cents)}
                            </div>
                          </button>
                        )}
                      </For>
                    </div>
                  </article>

                  <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div class="mb-3 text-lg font-semibold">应付账款</div>
                    <div class="space-y-2">
                      <For each={payables()}>
                        {(item) => (
                          <button
                            class={`w-full rounded-xl border px-3 py-3 text-left ${
                              selectedLedgerId() === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                            }`}
                            onClick={() => void loadLedgerTransactions(item.id)}
                          >
                            <div class="flex items-center justify-between">
                              <div class="font-medium">{item.counterparty_name}</div>
                              <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(item.status)}`}>{statusLabel(item.status)}</span>
                            </div>
                            <div class="mt-1 text-sm text-white/60">
                              {item.source_doc_no} · 未结 {formatMoney(item.amount_outstanding_cents)}
                            </div>
                          </button>
                        )}
                      </For>
                    </div>
                  </article>
                </div>

                <div class="space-y-4">
                  <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div class="text-lg font-semibold">账款操作</div>
                    <Show
                      when={selectedLedger()}
                      fallback={<div class="mt-3 text-sm text-white/50">左侧选择一条应收或应付后，可以查看流水并登记收付款。</div>}
                    >
                      {(ledger) => (
                        <div class="mt-4 space-y-3">
                          <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                            <div class="font-medium">{ledger().counterparty_name}</div>
                            <div class="mt-1 text-sm text-white/60">
                              {ledger().source_doc_no} · 未结 {formatMoney(ledger().amount_outstanding_cents)}
                            </div>
                          </div>
                          <LabeledField label="金额（元）">
                            <input class="input" value={settlementAmount()} onInput={(e) => setSettlementAmount(e.currentTarget.value)} />
                          </LabeledField>
                          <LabeledField label="备注">
                            <input class="input" value={settlementRemark()} onInput={(e) => setSettlementRemark(e.currentTarget.value)} />
                          </LabeledField>
                          <div class="flex gap-2">
                            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!canManageSettlement() || ledger().direction !== 'RECEIVABLE'} onClick={() => void saveSettlement('receipt')}>
                              登记收款
                            </button>
                            <button class="rounded-xl bg-amber-400 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!canManageSettlement() || ledger().direction !== 'PAYABLE'} onClick={() => void saveSettlement('payment')}>
                              登记付款
                            </button>
                          </div>
                          <div class="space-y-2">
                            <div class="text-sm font-medium">流水记录</div>
                            <For each={ledgerTransactions()}>
                              {(item) => (
                                <div class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
                                  <div>{item.direction === 'RECEIPT' ? '收款' : '付款'} · {formatMoney(item.amount_cents)}</div>
                                  <div class="mt-1 text-white/60">{formatDate(item.occurred_at)} · {item.remark || '无备注'}</div>
                                </div>
                              )}
                            </For>
                          </div>
                        </div>
                      )}
                    </Show>
                  </article>

                  <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div class="text-lg font-semibold">对账摘要</div>
                    <div class="mt-3 grid gap-4">
                      <SummaryList title="客户" items={customerSummary()} />
                      <SummaryList title="供应商" items={supplierSummary()} />
                    </div>
                  </article>
                </div>
              </section>
            </Match>

            <Match when={activeTab() === 'team'}>
              <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
                <div class="mb-3 flex items-center justify-between">
                  <div>
                    <div class="text-lg font-semibold">成员与权限</div>
                    <div class="text-sm text-white/60">当前版本先支持查看成员和调整角色。</div>
                  </div>
                  <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => void loadUsers()}>
                    刷新
                  </button>
                </div>
                <div class="space-y-2">
                  <For each={users()}>
                    {(user) => (
                      <div class="flex flex-col gap-3 rounded-xl border border-white/10 bg-black/20 p-4 xl:flex-row xl:items-center">
                        <div class="min-w-0 flex-1">
                          <div class="font-medium">{user.nickname}</div>
                          <div class="text-sm text-white/60">{user.email}</div>
                        </div>
                        <div class="text-sm text-white/60">{formatDate(user.created_at)}</div>
                        <select
                          class="rounded-xl border border-white/10 bg-[#0b1220] px-3 py-2"
                          value={user.role}
                          disabled={!canManageUsers()}
                          onChange={(e) => void saveUserRole(user.id, e.currentTarget.value)}
                        >
                          <For each={roleOptions}>
                            {(option) => <option value={option.value}>{option.label}</option>}
                          </For>
                        </select>
                      </div>
                    )}
                  </For>
                </div>
              </section>
            </Match>

            <Match when={activeTab() === 'audit'}>
              <section class="rounded-2xl border border-white/10 bg-white/5 p-4">
                <div class="mb-3 flex items-center justify-between">
                  <div>
                    <div class="text-lg font-semibold">操作记录</div>
                    <div class="text-sm text-white/60">查看创建、提交、审核、作废和收付款等关键动作。</div>
                  </div>
                  <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10" onClick={() => void loadAuditLogs()}>
                    刷新
                  </button>
                </div>
                <div class="space-y-2">
                  <For each={auditLogs()}>
                    {(log) => (
                      <div class="rounded-xl border border-white/10 bg-black/20 p-4">
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <div class="font-medium">{log.action}</div>
                          <div class="text-sm text-white/60">{formatDate(log.created_at)}</div>
                        </div>
                        <div class="mt-1 text-sm text-white/60">
                          {log.doc_type} · {log.doc_no || log.doc_id}
                        </div>
                      </div>
                    )}
                  </For>
                </div>
              </section>
            </Match>
          </Switch>
        </Show>
      </main>
    </div>
  )
}

function LabeledField(props: { label: string; children: any }) {
  return (
    <label class="block text-sm text-white/70">
      <div class="mb-1">{props.label}</div>
      {props.children}
    </label>
  )
}

function PricedLineEditor(props: { line: PricedLineDraft; onChange: (key: keyof PricedLineDraft, value: string) => void }) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-3">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange('product_name', e.currentTarget.value)} />
      <input class="input" placeholder="数量" value={props.line.qty} onInput={(e) => props.onChange('qty', e.currentTarget.value)} />
      <input class="input" placeholder="单价（元）" value={props.line.unit_price} onInput={(e) => props.onChange('unit_price', e.currentTarget.value)} />
    </div>
  )
}

function CountLineEditor(props: { line: CountLineDraft; onChange: (value: CountLineDraft) => void }) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange({ ...props.line, product_name: e.currentTarget.value })} />
      <input class="input" placeholder="实盘数量" value={props.line.count_qty} onInput={(e) => props.onChange({ ...props.line, count_qty: e.currentTarget.value })} />
    </div>
  )
}

function AdjustLineEditor(props: { line: AdjustLineDraft; onChange: (value: AdjustLineDraft) => void }) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange({ ...props.line, product_name: e.currentTarget.value })} />
      <input class="input" placeholder="调整数量（可正可负）" value={props.line.qty_delta} onInput={(e) => props.onChange({ ...props.line, qty_delta: e.currentTarget.value })} />
    </div>
  )
}

function DocumentSection(props: {
  title: string
  subtitle: string
  createLabel: string
  lines: any[]
  onAddLine: () => void
  onRemoveLine: (index: number) => void
  lineEditor: (line: any, index: number) => any
  form: any
  onCreate: () => void
  documents: Array<{ id: string; no: string; status: string }>
  selectedId: string
  selectedDoc: any
  onSelect: (id: string) => void
  renderDoc: (doc: any) => any
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">{props.title}</div>
          <div class="text-sm text-white/60">{props.subtitle}</div>
        </div>
        <div class="space-y-3">
          {props.form}
          <div class="space-y-2">
            <For each={props.lines}>
              {(line, index) => (
                <div class="space-y-2">
                  {props.lineEditor(line, index())}
                  <Show when={props.lines.length > 1}>
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-xs hover:bg-white/10" onClick={() => props.onRemoveLine(index())}>
                      删除这一行
                    </button>
                  </Show>
                </div>
              )}
            </For>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onAddLine}>
              再加一行
            </button>
            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" onClick={props.onCreate}>
              {props.createLabel}
            </button>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{props.documents.length} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <For each={props.documents}>
              {(item) => (
                <button
                  class={`w-full rounded-xl border px-3 py-3 text-left ${
                    props.selectedId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                  }`}
                  onClick={() => props.onSelect(item.id)}
                >
                  <div class="font-medium">{item.no}</div>
                  <div class="mt-1 text-sm text-white/60">{statusLabel(item.status)}</div>
                </button>
              )}
            </For>
            <Show when={props.documents.length === 0}>
              <div class="text-sm text-white/50">还没有单据。</div>
            </Show>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <Show when={props.selectedDoc} fallback={<div class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>}>
              {(item) => props.renderDoc(item())}
            </Show>
          </div>
        </div>
      </article>
    </section>
  )
}

function DocumentDetail(props: {
  title: string
  status: string
  summary: string
  lines: Array<{ product_name: string; qty: number; unit_price_cents?: number; note?: string }>
  onSubmit: () => void
  onApprove: () => void
  onCancel: () => void
  canReview: boolean
}) {
  return (
    <div class="space-y-4">
      <div>
        <div class="text-lg font-semibold">{props.title}</div>
        <div class="mt-1 flex items-center gap-2 text-sm text-white/60">
          <span class={`rounded-full border px-2 py-1 text-xs ${badgeColor(props.status)}`}>{statusLabel(props.status)}</span>
          <span>{props.summary}</span>
        </div>
      </div>
      <div class="space-y-2">
        <For each={props.lines}>
          {(line) => (
            <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
              <div class="font-medium">{line.product_name}</div>
              <div class="mt-1 text-white/60">
                数量：{line.qty}
                <Show when={line.unit_price_cents != null}>
                  <> · 单价：{formatMoney(Number(line.unit_price_cents || 0))}</>
                </Show>
                <Show when={line.note}>
                  <> · {line.note}</>
                </Show>
              </div>
            </div>
          )}
        </For>
      </div>
      <div class="flex flex-wrap gap-2">
        <Show when={props.status === 'DRAFT'}>
          <button class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" onClick={props.onSubmit}>
            提交审核
          </button>
        </Show>
        <Show when={props.status === 'PENDING_REVIEW'}>
          <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canReview} onClick={props.onApprove}>
            审核通过
          </button>
        </Show>
        <Show when={props.status !== 'COMPLETED' && props.status !== 'CANCELED'}>
          <button class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" onClick={props.onCancel}>
            作废
          </button>
        </Show>
      </div>
    </div>
  )
}

function SummaryList(props: { title: string; items: CounterpartySummary[] }) {
  return (
    <div>
      <div class="mb-2 text-sm font-medium text-white/70">{props.title}</div>
      <div class="space-y-2">
        <For each={props.items}>
          {(item) => (
            <div class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
              <div class="font-medium">{item.counterparty_name}</div>
              <div class="mt-1 text-white/60">
                未结 {formatMoney(item.amount_outstanding_cents)} · 已结 {formatMoney(item.amount_settled_cents)}
              </div>
            </div>
          )}
        </For>
        <Show when={props.items.length === 0}>
          <div class="text-sm text-white/50">暂无摘要数据。</div>
        </Show>
      </div>
    </div>
  )
}

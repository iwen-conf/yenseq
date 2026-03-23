import { useLocation, useNavigate } from '@solidjs/router'
import { For, Match, Show, Switch, createEffect, createMemo, createSignal } from 'solid-js'
import {
  type AuditLog,
  type DashboardAlert,
  type DashboardOverview,
  type DashboardTrendPoint,
  type InventoryItem,
  type StockMovement,
  type User,
  type AdminConsoleSettings,
  createUser,
  downloadCustomerImportTemplate,
  downloadProductImportTemplate,
  downloadSupplierImportTemplate,
  exportDashboardOperationsReport,
  exportInventorySummary,
  exportPurchaseInbound,
  exportPurchaseReturn,
  exportSalesOutbound,
  exportSalesReturn,
  exportStockAdjust,
  exportStockCount,
  exportStockMovementWorkbook,
  getDashboardAlerts,
  getDashboardOverview,
  getDashboardTrends,
  getErrorMessage,
  getInventory,
  getPurchaseInbound,
  getPurchaseReturn,
  getSalesOutbound,
  getSalesReturn,
  getStockAdjust,
  getStockCount,
  getStockMovements,
  listAuditLogs,
  listUsers,
  resetUserPassword,
  updateUserRole,
  updateUserStatus,
} from './api'
import {
  emptyPartyForm,
  emptyProductForm,
  formatMoney,
  movementLabel,
  roleLabel,
  statusLabel,
} from './workspace/helpers'
import { useAuthWorkspace } from './workspace/hooks/useAuthWorkspace'
import { defaultAdminConsoleSettings, useAdminConsoleWorkspace } from './workspace/hooks/useAdminConsoleWorkspace'
import { useConversationWorkspace } from './workspace/hooks/useConversationWorkspace'
import { useDocumentsWorkspace } from './workspace/hooks/useDocumentsWorkspace'
import { useMasterDataWorkspace } from './workspace/hooks/useMasterDataWorkspace'
import { useSettlementWorkspace } from './workspace/hooks/useSettlementWorkspace'
import { tabs, tabFromPath, workspacePathByTab } from './workspace/navigation'
import { AdminConsolePage, AdjustPage, AuditPage, ChatPage, CountPage, DashboardPage, InventoryPage, MasterDataPage, PurchasePage, PurchaseReturnPage, SalesPage, SalesReturnPage, SettlementPage, TeamPage } from './workspace/pages'
import type { TabKey } from './workspace/types'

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
  const location = useLocation()
  const navigate = useNavigate()
  const [pageError, setPageError] = createSignal('')
  const [pageNotice, setPageNotice] = createSignal('')
  const [pageBusy, setPageBusy] = createSignal(false)

  const [inventory, setInventory] = createSignal<InventoryItem[]>([])
  const [movements, setMovements] = createSignal<StockMovement[]>([])
  const [dashboardOverview, setDashboardOverview] = createSignal<DashboardOverview | null>(null)
  const [dashboardTrends, setDashboardTrends] = createSignal<DashboardTrendPoint[]>([])
  const [dashboardAlerts, setDashboardAlerts] = createSignal<DashboardAlert[]>([])

  const [users, setUsers] = createSignal<User[]>([])
  const [auditLogs, setAuditLogs] = createSignal<AuditLog[]>([])
  const [inviteEmail, setInviteEmail] = createSignal('')
  const [inviteNickname, setInviteNickname] = createSignal('')
  const [invitePassword, setInvitePassword] = createSignal('')
  const [inviteRole, setInviteRole] = createSignal('warehouse_clerk')
  const [passwordDrafts, setPasswordDrafts] = createSignal<Record<string, string>>({})

  function navigateToTab(tab: TabKey, replace = false) {
    void navigate(workspacePathByTab[tab], { replace })
  }

  const activeTab = createMemo<TabKey>(() => tabFromPath(location.pathname))
  const isOIDCCallback = createMemo(() => location.pathname === '/auth/oidc/callback')

  async function loadInventoryView() {
    const data = await getInventory()
    setInventory(data.items)
    setMovements(await getStockMovements())
  }

  async function exportInventoryWorkbook() {
    setPageBusy(true)
    try {
      await exportInventorySummary()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法导出库存汇总'))
    } finally {
      setPageBusy(false)
    }
  }

  async function exportMovementWorkbook() {
    setPageBusy(true)
    try {
      await exportStockMovementWorkbook()
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法导出库存流水'))
    } finally {
      setPageBusy(false)
    }
  }

  async function exportDocumentDetail(kind: 'purchase' | 'purchaseReturn' | 'sales' | 'salesReturn' | 'count' | 'adjust', id: string) {
    setPageBusy(true)
    try {
      switch (kind) {
        case 'purchase':
          await exportPurchaseInbound(id)
          break
        case 'purchaseReturn':
          await exportPurchaseReturn(id)
          break
        case 'sales':
          await exportSalesOutbound(id)
          break
        case 'salesReturn':
          await exportSalesReturn(id)
          break
        case 'count':
          await exportStockCount(id)
          break
        case 'adjust':
          await exportStockAdjust(id)
          break
      }
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法导出单据明细'))
    } finally {
      setPageBusy(false)
    }
  }

  async function loadUsers() {
    setUsers(await listUsers())
  }

  async function loadAuditLogs() {
    setAuditLogs(await listAuditLogs())
  }

  async function loadAuditLogsIfAllowed() {
    if (!canViewAudit()) return
    await loadAuditLogs()
  }

  const settlement = useSettlementWorkspace({
    setPageBusy,
    setPageError,
    setPageNotice,
    onAfterAuditSync: async () => loadAuditLogsIfAllowed(),
  })

  const masterData = useMasterDataWorkspace({
    setPageBusy,
    setPageError,
    setPageNotice,
  })

  const adminConsole = useAdminConsoleWorkspace({
    setPageBusy,
    setPageError,
    setPageNotice,
  })

  const documents = useDocumentsWorkspace({
    setPageBusy,
    setPageError,
    setPageNotice,
    navigateToTab,
    onAfterInventorySync: async () => loadInventoryView(),
    onAfterAuditSync: async () => loadAuditLogsIfAllowed(),
    onAfterSettlementSync: async () =>
      Promise.all([settlement.loadReceivablesView(), settlement.loadPayablesView()]).then(() => undefined),
  })

  const conversation = useConversationWorkspace({
    setPageBusy,
    setPageError,
    setPageNotice,
    formatCommitStatus: statusLabel,
    onCommitted: async (result) => {
      if (result.doc_type === 'purchase_inbound') {
        await documents.loadPurchaseDocs()
        navigateToTab('purchase')
      } else if (result.doc_type === 'purchase_return') {
        await documents.loadPurchaseReturnDocs()
        navigateToTab('purchaseReturns')
      } else if (result.doc_type === 'sales_outbound') {
        await documents.loadSalesDocs()
        navigateToTab('sales')
      } else if (result.doc_type === 'sales_return') {
        await documents.loadSalesReturnDocs()
        navigateToTab('salesReturns')
      } else if (result.doc_type === 'stock_count') {
        await documents.loadCountDocs()
        navigateToTab('counts')
      } else if (result.doc_type === 'stock_adjust') {
        await documents.loadAdjustDocs()
        navigateToTab('adjusts')
      }
      await loadInventoryView()
      await loadAuditLogsIfAllowed()
    },
  })

  const auth = useAuthWorkspace({
    isOIDCCallback,
    navigatePath: (path, replace = false) => {
      void navigate(path, { replace })
    },
    navigateToTab,
    normalizeClientPath,
    onAfterLogin: async () => loadForTab('dashboard'),
    onLogoutReset: conversation.resetConversation,
  })

  const {
    consoleSettings,
    consoleDraft,
    loadAdminConsoleSettings,
    updatePermission,
    updateAlert,
    resetAdminConsoleDraft,
    saveAdminConsoleSettings,
  } = adminConsole

  const {
    purchaseDocs,
    purchaseReturnDocs,
    salesDocs,
    salesReturnDocs,
    countDocs,
    adjustDocs,
    selectedPurchaseId,
    setSelectedPurchaseId,
    selectedPurchaseReturnId,
    setSelectedPurchaseReturnId,
    selectedSalesId,
    setSelectedSalesId,
    selectedSalesReturnId,
    setSelectedSalesReturnId,
    selectedCountId,
    setSelectedCountId,
    selectedAdjustId,
    setSelectedAdjustId,
    selectedPurchase,
    setSelectedPurchase,
    selectedPurchaseReturn,
    setSelectedPurchaseReturn,
    selectedSales,
    setSelectedSales,
    selectedSalesReturn,
    setSelectedSalesReturn,
    selectedCount,
    setSelectedCount,
    selectedAdjust,
    setSelectedAdjust,
    purchaseSupplier,
    setPurchaseSupplier,
    purchaseRemark,
    setPurchaseRemark,
    purchaseLines,
    setPurchaseLines,
    purchaseReturnRemark,
    setPurchaseReturnRemark,
    purchaseReturnLines,
    setPurchaseReturnLines,
    salesCustomer,
    setSalesCustomer,
    salesRemark,
    setSalesRemark,
    salesLines,
    setSalesLines,
    salesReturnRemark,
    setSalesReturnRemark,
    salesReturnLines,
    setSalesReturnLines,
    countRemark,
    setCountRemark,
    countLines,
    setCountLines,
    adjustReason,
    setAdjustReason,
    adjustRemark,
    setAdjustRemark,
    adjustLines,
    setAdjustLines,
    loadPurchaseDocs,
    selectPurchaseReturnSource,
    loadPurchaseReturnDocs,
    loadSalesDocs,
    selectSalesReturnSource,
    loadSalesReturnDocs,
    loadCountDocs,
    loadAdjustDocs,
    createPurchaseDraft,
    createSalesDraft,
    createCountDraft,
    createAdjustDraft,
    takeDocumentAction,
    generateReturn,
    createCustomReturn,
    takeReturnAction,
    updatePricedLine,
    updateCountLine,
    updateAdjustLine,
  } = documents

  const {
    receivables,
    payables,
    customerSummary,
    supplierSummary,
    selectedLedgerId,
    ledgerTransactions,
    settlementAmount,
    setSettlementAmount,
    settlementRemark,
    setSettlementRemark,
    settlementAttachments,
    setSettlementAttachments,
    uploadedSettlementAttachments,
    settlementAttachmentUploading,
    selectedLedger,
    loadReceivablesView,
    loadPayablesView,
    loadReconciliation,
    loadLedgerTransactions,
    saveSettlement,
    exportReconciliation,
    uploadSettlementVoucher,
    removeUploadedSettlementVoucher,
    openSettlementVoucher,
  } = settlement

  const {
    warehouses,
    products,
    suppliers,
    customers,
    masterTab,
    setMasterTab,
    productForm,
    setProductForm,
    supplierForm,
    setSupplierForm,
    customerForm,
    setCustomerForm,
    latestImportReport,
    loadMasterDataView,
    editProduct,
    editParty,
    saveProduct,
    saveParty,
    importProductsFile,
    importPartyFile,
    downloadFailedImportRows,
  } = masterData

  const {
    email,
    setEmail,
    password,
    setPassword,
    nickname,
    setNickname,
    authMode,
    setAuthMode,
    authError,
    authBusy,
    oidcEnabled,
    oidcBusy,
    oidcCallbackBusy,
    oidcCallbackError,
    currentUser,
    handleOIDCCallback,
    handleAuth,
    handleOIDCLogin,
    returnToLogin,
    handleLogout,
  } = auth

  const {
    conversationId,
    chat,
    chatInput,
    setChatInput,
    ensureConversation,
    sendChatMessage,
    commitChat,
    cancelChatConversation,
    draftSummary,
  } = conversation

  const tokenReady = createMemo(() => Boolean(currentUser()))
  const currentRole = createMemo(() => currentUser()?.role || '')
  const currentRolePermissions = createMemo(() => {
    const role = currentRole() as keyof AdminConsoleSettings['permissions']
    const settings = consoleSettings() || defaultAdminConsoleSettings()
    return settings.permissions[role] || defaultAdminConsoleSettings().permissions.warehouse_clerk
  })
  const canAccessConsole = createMemo(() => ['owner', 'admin'].includes(currentRole()))
  const canReviewPurchaseInbound = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_purchase_inbound)
  const canCancelPurchaseInbound = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_purchase_inbound)
  const canReviewPurchaseReturn = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_purchase_return)
  const canCancelPurchaseReturn = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_purchase_return)
  const canReviewSalesOutbound = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_sales_outbound)
  const canCancelSalesOutbound = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_sales_outbound)
  const canReviewSalesReturn = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_sales_return)
  const canCancelSalesReturn = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_sales_return)
  const canReviewStockCount = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_stock_count)
  const canCancelStockCount = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_stock_count)
  const canReviewStockAdjust = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().review_stock_adjust)
  const canCancelStockAdjust = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().cancel_stock_adjust)
  const canEditPurchasePrice = createMemo(() => ['owner', 'admin', 'buyer', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().edit_purchase_price)
  const canEditSalesPrice = createMemo(() => ['owner', 'admin', 'seller'].includes(currentRole()) && currentRolePermissions().edit_sales_price)
  const canCreatePurchaseInbound = createMemo(() => ['owner', 'admin', 'buyer', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().create_purchase_inbound)
  const canSubmitPurchaseInbound = createMemo(() => ['owner', 'admin', 'buyer', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().submit_purchase_inbound)
  const canCreatePurchaseReturn = createMemo(() => ['owner', 'admin', 'buyer', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().create_purchase_return)
  const canSubmitPurchaseReturn = createMemo(() => ['owner', 'admin', 'buyer', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().submit_purchase_return)
  const canCreateSalesOutbound = createMemo(() => ['owner', 'admin', 'seller'].includes(currentRole()) && currentRolePermissions().create_sales_outbound)
  const canSubmitSalesOutbound = createMemo(() => ['owner', 'admin', 'seller'].includes(currentRole()) && currentRolePermissions().submit_sales_outbound)
  const canCreateSalesReturn = createMemo(() => ['owner', 'admin', 'seller'].includes(currentRole()) && currentRolePermissions().create_sales_return)
  const canSubmitSalesReturn = createMemo(() => ['owner', 'admin', 'seller'].includes(currentRole()) && currentRolePermissions().submit_sales_return)
  const canCreateStockCount = createMemo(() => ['owner', 'admin', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().create_stock_count)
  const canSubmitStockCount = createMemo(() => ['owner', 'admin', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().submit_stock_count)
  const canCreateStockAdjust = createMemo(() => ['owner', 'admin', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().create_stock_adjust)
  const canSubmitStockAdjust = createMemo(() => ['owner', 'admin', 'warehouse_clerk'].includes(currentRole()) && currentRolePermissions().submit_stock_adjust)
  const canViewSettlement = createMemo(() => ['owner', 'admin', 'auditor'].includes(currentRole()) && currentRolePermissions().view_settlement)
  const canExportReports = createMemo(() => ['owner', 'admin', 'auditor'].includes(currentRole()) && currentRolePermissions().export_reports)
  const canManageSettlement = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().manage_settlement)
  const canManageUsers = createMemo(() => ['owner', 'admin'].includes(currentRole()) && currentRolePermissions().manage_users)
  const canViewAudit = createMemo(() => ['owner', 'admin', 'auditor'].includes(currentRole()) && currentRolePermissions().view_audit)
  const canManageMasterData = createMemo(() => ['owner', 'admin', 'buyer', 'seller'].includes(currentRole()) && currentRolePermissions().manage_master_data)

  const visibleTabs = createMemo(() =>
    tabs.filter((tab) => {
      if (tab.key === 'settlement') return canViewSettlement()
      if (tab.key === 'console') return canAccessConsole()
      if (tab.key === 'team') return canManageUsers()
      if (tab.key === 'audit') return canViewAudit()
      return true
    }),
  )

  const dashboardStats = createMemo(() => {
    const metrics = dashboardOverview()?.metrics
    return [
      { label: '待审核', value: metrics?.pending_review_count ?? 0, copy: '当前仍在等待审核的单据数量' },
      { label: '已完成单据', value: metrics?.completed_document_count ?? 0, copy: '已完成并落账的单据总数' },
      { label: '库存商品', value: metrics?.inventory_sku_count ?? 0, copy: '当前仍有库存余额的商品数量' },
      { label: '库存总量', value: metrics?.inventory_qty_total ?? 0, copy: '所有商品当前账面库存总量' },
      { label: '近30天采购', value: formatMoney(metrics?.purchase_amount_30d_cents ?? 0), copy: '最近 30 天采购金额汇总' },
      { label: '近30天销售', value: formatMoney(metrics?.sales_amount_30d_cents ?? 0), copy: '最近 30 天销售金额汇总' },
      { label: '近30天毛利', value: formatMoney(metrics?.gross_profit_30d_cents ?? 0), copy: '最近 30 天销售毛利净额' },
      { label: '应收未结', value: formatMoney(metrics?.receivable_outstanding_cents ?? 0), copy: '当前应收账款未结金额' },
      { label: '低库存预警', value: metrics?.low_stock_count ?? 0, copy: '已经触发库存预警的商品数' },
    ]
  })

  const canCommitConversation = createMemo(() => {
    const summary = draftSummary()
    if (!summary) return false
    switch (summary.intent) {
      case 'purchase_inbound.create':
        return canCreatePurchaseInbound() && canSubmitPurchaseInbound()
      case 'purchase_return.create':
        return canCreatePurchaseReturn() && canSubmitPurchaseReturn()
      case 'sales_outbound.create':
        return canCreateSalesOutbound() && canSubmitSalesOutbound()
      case 'sales_return.create':
        return canCreateSalesReturn() && canSubmitSalesReturn()
      case 'stock.count':
        return canCreateStockCount() && canSubmitStockCount()
      case 'stock.adjust':
        return canCreateStockAdjust() && canSubmitStockAdjust()
      default:
        return false
    }
  })

  createEffect(() => {
    if (canEditPurchasePrice()) return
    setPurchaseLines((items) => items.map((item) => (item.unit_price ? { ...item, unit_price: '' } : item)))
  })

  createEffect(() => {
    if (canEditSalesPrice()) return
    setSalesLines((items) => items.map((item) => (item.unit_price ? { ...item, unit_price: '' } : item)))
  })

  createEffect(() => {
    if (!tokenReady()) return
    void loadAdminConsoleSettings().catch(() => undefined)
    void loadForTab(activeTab())
  })

  async function loadForTab(tab: TabKey) {
    setPageBusy(true)
    setPageError('')
    setPageNotice('')
    try {
      switch (tab) {
        case 'dashboard':
          await loadDashboardView()
          break
        case 'purchase':
          await loadPurchaseDocs()
          break
        case 'purchaseReturns':
          await Promise.all([loadPurchaseDocs(), loadPurchaseReturnDocs()])
          break
        case 'sales':
          await loadSalesDocs()
          break
        case 'salesReturns':
          await Promise.all([loadSalesDocs(), loadSalesReturnDocs()])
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
        case 'masterdata':
          await loadMasterDataView()
          break
        case 'settlement':
          await Promise.all([loadReceivablesView(), loadPayablesView(), loadReconciliation()])
          if (selectedLedgerId()) {
            await loadLedgerTransactions(selectedLedgerId())
          }
          break
        case 'console':
          await loadAdminConsoleSettings()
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

  async function loadDashboardView() {
    const [overview, trends, alerts] = await Promise.all([
      getDashboardOverview(),
      getDashboardTrends(),
      getDashboardAlerts(),
    ])
    setDashboardOverview(overview)
    setDashboardTrends(trends)
    setDashboardAlerts(alerts)
  }

  async function exportDashboardReport() {
    setPageBusy(true)
    try {
      await exportDashboardOperationsReport(30)
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法导出经营报表'))
    } finally {
      setPageBusy(false)
    }
  }

  async function saveUserRole(userId: string, role: string) {
    setPageBusy(true)
    try {
      await updateUserRole(userId, role)
      await loadUsers()
      setPageNotice('成员角色已更新')
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法更新角色'))
    } finally {
      setPageBusy(false)
    }
  }

  async function saveUserStatus(userId: string, status: string) {
    setPageBusy(true)
    try {
      await updateUserStatus(userId, status)
      await loadUsers()
      setPageNotice(status === 'inactive' ? '成员账号已停用' : '成员账号已启用')
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法更新账号状态'))
    } finally {
      setPageBusy(false)
    }
  }

  async function resetPassword(userId: string) {
    const nextPassword = (passwordDrafts()[userId] || '').trim()
    if (!nextPassword) {
      setPageError('请填写新密码')
      return
    }
    setPageBusy(true)
    try {
      await resetUserPassword(userId, nextPassword)
      setPasswordDrafts((items) => {
        const next = { ...items }
        delete next[userId]
        return next
      })
      setPageNotice('成员密码已重置，新密码立即生效')
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法重置密码'))
    } finally {
      setPageBusy(false)
    }
  }

  async function inviteUser() {
    if (!inviteEmail().trim()) {
      setPageError('请填写成员邮箱')
      return
    }
    if (!invitePassword().trim()) {
      setPageError('请填写临时密码')
      return
    }
    setPageBusy(true)
    try {
      await createUser({
        email: inviteEmail().trim(),
        nickname: inviteNickname().trim(),
        password: invitePassword(),
        role: inviteRole(),
      })
      const invitedEmail = inviteEmail().trim()
      setInviteEmail('')
      setInviteNickname('')
      setInvitePassword('')
      setInviteRole('warehouse_clerk')
      await loadUsers()
      setPageNotice(`成员已创建：${invitedEmail}`)
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法邀请成员'))
    } finally {
      setPageBusy(false)
    }
  }

  async function downloadMasterDataTemplate(kind: 'product' | 'supplier' | 'customer') {
    setPageBusy(true)
    try {
      if (kind === 'product') {
        await downloadProductImportTemplate()
        setPageNotice('商品导入模板已下载')
      } else if (kind === 'supplier') {
        await downloadSupplierImportTemplate()
        setPageNotice('供应商导入模板已下载')
      } else {
        await downloadCustomerImportTemplate()
        setPageNotice('客户导入模板已下载')
      }
    } catch (error) {
      setPageError(getErrorMessage(error, '暂时无法下载导入模板'))
    } finally {
      setPageBusy(false)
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
          <Show when={pageNotice()}>
            <div class="rounded-xl border border-emerald-400/20 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-100">{pageNotice()}</div>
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
                  onClick={() => navigateToTab(tab.key)}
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
              <DashboardPage
                stats={dashboardStats()}
                trends={dashboardTrends()}
                alerts={dashboardAlerts()}
                overview={dashboardOverview()}
                canExportReport={canExportReports()}
                onExportReport={() => void exportDashboardReport()}
                onRefresh={() => void loadDashboardView()}
              />
            </Match>

            <Match when={activeTab() === 'chat'}>
              <ChatPage
                chat={chat()}
                conversationId={conversationId()}
                draftSummary={draftSummary()}
                chatInput={chatInput()}
                onEnsureConversation={() => void ensureConversation()}
                onCancelConversation={() => void cancelChatConversation()}
                onChatInput={setChatInput}
                onSend={() => void sendChatMessage()}
                onCommit={() => void commitChat()}
                canCommit={canCommitConversation()}
              />
            </Match>

            <Match when={activeTab() === 'purchase'}>
              <PurchasePage
                purchaseLines={purchaseLines()}
                onPurchaseLines={setPurchaseLines}
                updatePricedLine={updatePricedLine}
                purchaseSupplier={purchaseSupplier()}
                onPurchaseSupplier={setPurchaseSupplier}
                purchaseRemark={purchaseRemark()}
                onPurchaseRemark={setPurchaseRemark}
                onCreatePurchaseDraft={() => void createPurchaseDraft()}
                canCreate={canCreatePurchaseInbound()}
                canEditPrice={canEditPurchasePrice()}
                canSubmit={canSubmitPurchaseInbound()}
                purchaseDocs={purchaseDocs()}
                selectedPurchaseId={selectedPurchaseId()}
                selectedPurchase={selectedPurchase()}
                onSelectPurchase={(id) => {
                  setSelectedPurchaseId(id)
                  void getPurchaseInbound(id).then(setSelectedPurchase)
                }}
                onExportPurchase={(id) => void exportDocumentDetail('purchase', id)}
                onGenerateReturn={(id) => void generateReturn('purchase', id)}
                onTakeDocumentAction={(kind, action, id) => void takeDocumentAction(kind, action, id)}
                canReview={canReviewPurchaseInbound()}
                canCancel={canCancelPurchaseInbound()}
              />
            </Match>

            <Match when={activeTab() === 'purchaseReturns'}>
              <PurchaseReturnPage
                purchaseDocs={purchaseDocs()}
                selectedPurchaseId={selectedPurchaseId()}
                onSelectSource={(id) => void selectPurchaseReturnSource(id)}
                purchaseReturnLines={purchaseReturnLines()}
                onDraftQtyChange={(lineId, value) =>
                  setPurchaseReturnLines((items) =>
                    items.map((item) => (item.source_line_id === lineId ? { ...item, qty: value } : item)),
                  )
                }
                purchaseReturnRemark={purchaseReturnRemark()}
                onDraftRemarkChange={setPurchaseReturnRemark}
                onCreateDraft={() => void createCustomReturn('purchase')}
                canCreate={canCreatePurchaseReturn()}
                canSubmit={canSubmitPurchaseReturn()}
                purchaseReturnDocs={purchaseReturnDocs()}
                selectedPurchaseReturnId={selectedPurchaseReturnId()}
                selectedPurchaseReturn={selectedPurchaseReturn()}
                onSelectReturn={(id) => {
                  setSelectedPurchaseReturnId(id)
                  void getPurchaseReturn(id).then(setSelectedPurchaseReturn)
                }}
                onExportReturn={(id) => void exportDocumentDetail('purchaseReturn', id)}
                onTakeReturnAction={(kind, action, id) => void takeReturnAction(kind, action, id)}
                canReview={canReviewPurchaseReturn()}
                canCancel={canCancelPurchaseReturn()}
              />
            </Match>

            <Match when={activeTab() === 'sales'}>
              <SalesPage
                salesLines={salesLines()}
                onSalesLines={setSalesLines}
                updatePricedLine={updatePricedLine}
                salesCustomer={salesCustomer()}
                onSalesCustomer={setSalesCustomer}
                salesRemark={salesRemark()}
                onSalesRemark={setSalesRemark}
                onCreateSalesDraft={() => void createSalesDraft()}
                canCreate={canCreateSalesOutbound()}
                canEditPrice={canEditSalesPrice()}
                canSubmit={canSubmitSalesOutbound()}
                salesDocs={salesDocs()}
                selectedSalesId={selectedSalesId()}
                selectedSales={selectedSales()}
                onSelectSales={(id) => {
                  setSelectedSalesId(id)
                  void getSalesOutbound(id).then(setSelectedSales)
                }}
                onExportSales={(id) => void exportDocumentDetail('sales', id)}
                onGenerateReturn={(id) => void generateReturn('sales', id)}
                onTakeDocumentAction={(kind, action, id) => void takeDocumentAction(kind, action, id)}
                canReview={canReviewSalesOutbound()}
                canCancel={canCancelSalesOutbound()}
              />
            </Match>

            <Match when={activeTab() === 'salesReturns'}>
              <SalesReturnPage
                salesDocs={salesDocs()}
                selectedSalesId={selectedSalesId()}
                onSelectSource={(id) => void selectSalesReturnSource(id)}
                salesReturnLines={salesReturnLines()}
                onDraftQtyChange={(lineId, value) =>
                  setSalesReturnLines((items) =>
                    items.map((item) => (item.source_line_id === lineId ? { ...item, qty: value } : item)),
                  )
                }
                salesReturnRemark={salesReturnRemark()}
                onDraftRemarkChange={setSalesReturnRemark}
                onCreateDraft={() => void createCustomReturn('sales')}
                canCreate={canCreateSalesReturn()}
                canSubmit={canSubmitSalesReturn()}
                salesReturnDocs={salesReturnDocs()}
                selectedSalesReturnId={selectedSalesReturnId()}
                selectedSalesReturn={selectedSalesReturn()}
                onSelectReturn={(id) => {
                  setSelectedSalesReturnId(id)
                  void getSalesReturn(id).then(setSelectedSalesReturn)
                }}
                onExportReturn={(id) => void exportDocumentDetail('salesReturn', id)}
                onTakeReturnAction={(kind, action, id) => void takeReturnAction(kind, action, id)}
                canReview={canReviewSalesReturn()}
                canCancel={canCancelSalesReturn()}
              />
            </Match>

            <Match when={activeTab() === 'counts'}>
              <CountPage
                countLines={countLines()}
                onCountLines={setCountLines}
                updateCountLine={updateCountLine}
                countRemark={countRemark()}
                onCountRemark={setCountRemark}
                onCreateCountDraft={() => void createCountDraft()}
                canCreate={canCreateStockCount()}
                canSubmit={canSubmitStockCount()}
                countDocs={countDocs()}
                selectedCountId={selectedCountId()}
                selectedCount={selectedCount()}
                onSelectCount={(id) => {
                  setSelectedCountId(id)
                  void getStockCount(id).then(setSelectedCount)
                }}
                onExportCount={(id) => void exportDocumentDetail('count', id)}
                onTakeDocumentAction={(kind, action, id) => void takeDocumentAction(kind, action, id)}
                canReview={canReviewStockCount()}
                canCancel={canCancelStockCount()}
              />
            </Match>

            <Match when={activeTab() === 'adjusts'}>
              <AdjustPage
                adjustLines={adjustLines()}
                onAdjustLines={setAdjustLines}
                updateAdjustLine={updateAdjustLine}
                adjustReason={adjustReason()}
                onAdjustReason={setAdjustReason}
                adjustRemark={adjustRemark()}
                onAdjustRemark={setAdjustRemark}
                onCreateAdjustDraft={() => void createAdjustDraft()}
                canCreate={canCreateStockAdjust()}
                canSubmit={canSubmitStockAdjust()}
                adjustDocs={adjustDocs()}
                selectedAdjustId={selectedAdjustId()}
                selectedAdjust={selectedAdjust()}
                onSelectAdjust={(id) => {
                  setSelectedAdjustId(id)
                  void getStockAdjust(id).then(setSelectedAdjust)
                }}
                onExportAdjust={(id) => void exportDocumentDetail('adjust', id)}
                onTakeDocumentAction={(kind, action, id) => void takeDocumentAction(kind, action, id)}
                canReview={canReviewStockAdjust()}
                canCancel={canCancelStockAdjust()}
              />
            </Match>

            <Match when={activeTab() === 'inventory'}>
              <InventoryPage
                inventory={inventory()}
                movements={movements()}
                onRefresh={() => void loadInventoryView()}
                onExportInventory={() => void exportInventoryWorkbook()}
                onExportMovements={() => void exportMovementWorkbook()}
                movementLabel={movementLabel}
              />
            </Match>

            <Match when={activeTab() === 'masterdata'}>
              <MasterDataPage
                masterTab={masterTab()}
                onMasterTab={setMasterTab}
                warehouses={warehouses()}
                products={products()}
                suppliers={suppliers()}
                customers={customers()}
                latestImportReport={latestImportReport()}
                onDownloadImportFailures={() => downloadFailedImportRows()}
                canManageMasterData={canManageMasterData()}
                productForm={productForm()}
                onProductForm={setProductForm}
                onSaveProduct={() => void saveProduct()}
                onImportProducts={(file, source) => void importProductsFile(file, source)}
                onDownloadProductTemplate={() => void downloadMasterDataTemplate('product')}
                onResetProduct={() => setProductForm(emptyProductForm())}
                onEditProduct={editProduct}
                supplierForm={supplierForm()}
                onSupplierForm={setSupplierForm}
                onSaveSupplier={() => void saveParty('supplier')}
                onImportSuppliers={(file, source) => void importPartyFile('supplier', file, source)}
                onDownloadSupplierTemplate={() => void downloadMasterDataTemplate('supplier')}
                onResetSupplier={() => setSupplierForm(emptyPartyForm())}
                onEditSupplier={(item) => editParty('supplier', item)}
                customerForm={customerForm()}
                onCustomerForm={setCustomerForm}
                onSaveCustomer={() => void saveParty('customer')}
                onImportCustomers={(file, source) => void importPartyFile('customer', file, source)}
                onDownloadCustomerTemplate={() => void downloadMasterDataTemplate('customer')}
                onResetCustomer={() => setCustomerForm(emptyPartyForm())}
                onEditCustomer={(item) => editParty('customer', item)}
              />
            </Match>

            <Match when={activeTab() === 'settlement'}>
              <SettlementPage
                receivables={receivables()}
                payables={payables()}
                selectedLedgerId={selectedLedgerId()}
                onSelectLedger={(id) => void loadLedgerTransactions(id)}
                selectedLedger={selectedLedger()}
                settlementAmount={settlementAmount()}
                settlementRemark={settlementRemark()}
                settlementAttachments={settlementAttachments()}
                uploadedSettlementAttachments={uploadedSettlementAttachments()}
                settlementAttachmentUploading={settlementAttachmentUploading()}
                onSettlementAmount={setSettlementAmount}
                onSettlementRemark={setSettlementRemark}
                onSettlementAttachments={setSettlementAttachments}
                onUploadSettlementAttachment={(file) => void uploadSettlementVoucher(file)}
                onRemoveUploadedSettlementAttachment={removeUploadedSettlementVoucher}
                onOpenSettlementAttachment={(attachment) => void openSettlementVoucher(attachment)}
                canManageSettlement={canManageSettlement()}
                onSaveSettlement={(kind) => void saveSettlement(kind)}
                onExportReconciliation={(kind) => void exportReconciliation(kind)}
                ledgerTransactions={ledgerTransactions()}
                customerSummary={customerSummary()}
                supplierSummary={supplierSummary()}
              />
            </Match>

            <Match when={activeTab() === 'console'}>
              <AdminConsolePage
                draft={consoleDraft()}
                onTogglePermission={(role, key, value) => updatePermission(role as any, key as any, value)}
                onAlertToggle={(key, value) => updateAlert(key as any, value as any)}
                onSave={() => void saveAdminConsoleSettings()}
                onReset={resetAdminConsoleDraft}
              />
            </Match>

            <Match when={activeTab() === 'team'}>
              <TeamPage
                users={users()}
                currentUserId={currentUser()?.id || ''}
                canManageUsers={canManageUsers()}
                inviteEmail={inviteEmail()}
                inviteNickname={inviteNickname()}
                invitePassword={invitePassword()}
                inviteRole={inviteRole()}
                onInviteEmail={setInviteEmail}
                onInviteNickname={setInviteNickname}
                onInvitePassword={setInvitePassword}
                onInviteRole={setInviteRole}
                onInviteUser={() => void inviteUser()}
                passwordDrafts={passwordDrafts()}
                onPasswordDraft={(userId, value) => setPasswordDrafts((items) => ({ ...items, [userId]: value }))}
                onRefresh={() => void loadUsers()}
                onSaveUserRole={(userId, role) => void saveUserRole(userId, role)}
                onSaveUserStatus={(userId, status) => void saveUserStatus(userId, status)}
                onResetUserPassword={(userId) => void resetPassword(userId)}
              />
            </Match>

            <Match when={activeTab() === 'audit'}>
              <AuditPage auditLogs={auditLogs()} onRefresh={() => void loadAuditLogs()} />
            </Match>
          </Switch>
        </Show>
      </main>
    </div>
  )
}

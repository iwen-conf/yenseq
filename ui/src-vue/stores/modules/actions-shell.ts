// @ts-nocheck
import {
  clearTokens,
  consumeOIDCCallback,
  exportDashboardOperationsReport,
  getAuthOptions,
  getDashboardAlerts,
  getDashboardOverview,
  getDashboardTrends,
  getErrorCode,
  getErrorMessage,
  getMe,
  login,
  refreshAccessToken,
  register,
  setTokens,
  startOIDCLogin,
} from '../../../src/api'
import { startRemoteLiveSync, subscribeLiveSync } from '../../../src/workspace/liveSync'
import { workspacePathByTab } from '../../../src/workspace/navigation'

import { useDocumentsStore } from '../documents'
import { useWorkspaceStore } from '../workspace'
import { clearStoredUser, normalizeClientPath, persistCurrentUser, readStoredUser } from './shared'

export const shellActions = {
  syncLocation() {
    if (typeof window === 'undefined') return
    this.currentPath = normalizeClientPath(window.location.pathname)
  },
  navigatePath(path, replace = false) {
    if (typeof window === 'undefined') return
    const next = normalizeClientPath(path)
    if (replace) {
      window.history.replaceState({}, '', next)
    } else {
      window.history.pushState({}, '', next)
    }
    this.currentPath = next
  },
  navigateToTab(tab, replace = false) {
    this.navigatePath(workspacePathByTab[tab], replace)
    if (this.tokenReady) {
      void this.loadForTab(tab)
    }
  },
  toggleAuthMode() {
    this.authMode = this.authMode === 'login' ? 'register' : 'login'
    this.authError = ''
  },
  async loadAuthOptions() {
    try {
      const optionsResult = await getAuthOptions()
      this.oidcEnabled = Boolean(optionsResult.oidc_enabled)
    } catch {
      this.oidcEnabled = false
    }
  },
  async restoreSession() {
    const token = typeof window !== 'undefined' ? window.localStorage.getItem('cloudpsi_access_token') : ''
    if (!token) return
    const savedUser = readStoredUser()
    if (savedUser) {
      this.currentUser = savedUser
      this.shellMode = 'workspace'
    }
    try {
      this.applyAuthenticatedUser(await getMe())
    } catch (error) {
      const status = error?.response?.status
      if (status === 401 && typeof window !== 'undefined' && window.localStorage.getItem('cloudpsi_refresh_token')) {
        try {
          await refreshAccessToken()
          this.applyAuthenticatedUser(await getMe())
          return
        } catch {
          // fall through
        }
      }
      clearTokens()
      clearStoredUser()
      this.currentUser = null
      this.shellMode = 'auth'
      this.authMode = 'login'
    }
  },
  async handleOIDCCallback() {
    this.oidcCallbackBusy = true
    this.oidcCallbackError = ''
    this.authError = ''
    try {
      const next = normalizeClientPath(consumeOIDCCallback(window.location.hash))
      this.applyAuthenticatedUser(await getMe())
      await this.enterWorkspace(next, true)
    } catch (error) {
      clearTokens()
      clearStoredUser()
      this.currentUser = null
      this.shellMode = 'auth'
      this.authMode = 'login'
      this.oidcCallbackError = getErrorMessage(error, '这次统一登录没有完成，请回到登录页再试一次')
    } finally {
      this.oidcCallbackBusy = false
    }
  },
  async initialize() {
    if (typeof window !== 'undefined') {
      window.addEventListener('popstate', this.syncLocation)
    }
    await this.loadAuthOptions()
    if (this.isOIDCCallback) {
      await this.handleOIDCCallback()
      return
    }
    await this.restoreSession()
    if (this.tokenReady) {
      const workspace = useWorkspaceStore()
      await workspace.loadAdminConsoleSettings().catch(() => undefined)
      this.startLiveSync()
      await this.loadForTab(this.activeTab)
    }
  },
  async handleAuth() {
    this.authBusy = true
    this.authError = ''
    try {
      const result = this.authMode === 'register'
        ? await register(this.email, this.password, this.nickname)
        : await login(this.email, this.password)
      setTokens(result.access_token, result.refresh_token)
      this.applyAuthenticatedUser(result.user)
      await this.enterWorkspace(workspacePathByTab.dashboard, true)
    } catch (error) {
      if (this.authMode === 'register' && getErrorCode(error) === 'EMAIL_EXISTS') {
        this.authMode = 'login'
        this.authError = '这个邮箱已经注册过，已切换到登录，请直接输入密码登录'
        return
      }
      this.authError = getErrorMessage(error, this.authMode === 'register' ? '暂时无法完成注册' : '暂时无法登录')
    } finally {
      this.authBusy = false
    }
  },
  applyAuthenticatedUser(user) {
    this.currentUser = user
    this.shellMode = 'workspace'
    persistCurrentUser(user)
  },
  async enterWorkspace(path = this.currentPath, replace = false) {
    this.navigatePath(path, replace)
    const workspace = useWorkspaceStore()
    await workspace.loadAdminConsoleSettings().catch(() => undefined)
    this.startLiveSync()
    await this.loadForTab(this.activeTab)
  },
  handleOIDCLogin() {
    if (this.oidcBusy || !this.oidcEnabled) return
    this.oidcBusy = true
    this.authError = ''
    try {
      startOIDCLogin('/')
    } catch (error) {
      this.oidcBusy = false
      this.authError = getErrorMessage(error, '暂时无法发起统一登录')
    }
  },
  returnToLogin() {
    this.navigatePath('/', true)
    this.oidcCallbackError = ''
    this.authError = ''
    this.authMode = 'login'
  },
  handleLogout() {
    this.stopLiveSync()
    const nextEmail = this.currentUser?.email || this.email
    clearTokens()
    clearStoredUser()
    this.currentUser = null
    this.shellMode = 'auth'
    this.authError = ''
    this.authMode = 'login'
    if (typeof window !== 'undefined') {
      window.location.replace('/')
      return
    }
    this.navigateToTab('dashboard', true)
    this.email = nextEmail
    this.password = ''
    this.nickname = '演示账号'
  },
  startLiveSync() {
    if (this._liveSyncStarted) return
    this._liveSyncStarted = true
    this._stopRemoteLiveSync = startRemoteLiveSync()
    this._stopLocalLiveSync = subscribeLiveSync((event) => {
      if (!this.tokenReady) return
      void this.syncLiveData(event.scopes)
    })
  },
  stopLiveSync() {
    this._liveSyncStarted = false
    if (typeof this._stopRemoteLiveSync === 'function') {
      this._stopRemoteLiveSync()
    }
    if (typeof this._stopLocalLiveSync === 'function') {
      this._stopLocalLiveSync()
    }
    this._stopRemoteLiveSync = null
    this._stopLocalLiveSync = null
  },
  async loadForTab(tab) {
    const docs = useDocumentsStore()
    const workspace = useWorkspaceStore()
    this.pageBusy = true
    this.pageError = ''
    this.pageNotice = ''
    docs.pageError = ''
    docs.pageNotice = ''
    workspace.pageError = ''
    workspace.pageNotice = ''
    try {
      if (tab === 'dashboard') {
        await this.loadDashboardView()
      } else if (tab === 'chat') {
        // no preload needed
      } else if (tab === 'purchase') {
        await docs.loadPurchaseDocs()
      } else if (tab === 'purchaseReturns') {
        await Promise.all([docs.loadPurchaseDocs(), docs.loadPurchaseReturnDocs()])
      } else if (tab === 'sales') {
        await docs.loadSalesDocs()
      } else if (tab === 'salesReturns') {
        await Promise.all([docs.loadSalesDocs(), docs.loadSalesReturnDocs()])
      } else if (tab === 'inventory') {
        await docs.loadInventoryView()
      } else if (tab === 'counts') {
        await docs.loadCountDocs()
      } else if (tab === 'adjusts') {
        await docs.loadAdjustDocs()
      } else if (tab === 'masterdata') {
        await workspace.loadMasterDataView()
      } else if (tab === 'settlement') {
        await workspace.loadSettlementView()
      } else if (tab === 'console') {
        await workspace.loadAdminConsoleSettings()
      } else if (tab === 'team') {
        await workspace.loadUsers()
      } else if (tab === 'audit') {
        await docs.loadAuditLogs()
      }
    } catch (error) {
      this.pageError = getErrorMessage(error, '暂时无法读取当前页面数据')
    } finally {
      this.pageBusy = false
    }
  },
  async loadDashboardView() {
    const [overview, trends, alerts] = await Promise.all([
      getDashboardOverview(),
      getDashboardTrends(),
      getDashboardAlerts(50),
    ])
    this.dashboardOverview = overview
    this.dashboardTrends = trends
    this.dashboardAlerts = alerts
  },
  async exportDashboardReport() {
    this.pageBusy = true
    try {
      await exportDashboardOperationsReport(30)
    } catch (error) {
      this.pageError = getErrorMessage(error, '暂时无法导出经营报表')
    } finally {
      this.pageBusy = false
    }
  },
  async syncLiveData(scopes) {
    const docs = useDocumentsStore()
    const workspace = useWorkspaceStore()
    const tasks = []
    if (scopes.includes('dashboard')) tasks.push(this.loadDashboardView())
    if (scopes.includes('purchaseDocs')) tasks.push(docs.loadPurchaseDocs())
    if (scopes.includes('salesDocs')) tasks.push(docs.loadSalesDocs())
    if (scopes.includes('inventory')) tasks.push(docs.loadInventoryView())
    if (scopes.includes('purchaseReturnDocs')) tasks.push(docs.loadPurchaseReturnDocs())
    if (scopes.includes('salesReturnDocs')) tasks.push(docs.loadSalesReturnDocs())
    if (scopes.includes('countDocs')) tasks.push(docs.loadCountDocs())
    if (scopes.includes('adjustDocs')) tasks.push(docs.loadAdjustDocs())
    if (scopes.includes('settlement')) tasks.push(workspace.loadSettlementView())
    if (scopes.includes('team')) tasks.push(workspace.loadUsers())
    if (scopes.includes('masterdata')) tasks.push(workspace.loadMasterDataView())
    if (scopes.includes('console')) tasks.push(workspace.loadAdminConsoleSettings().catch(() => undefined))
    if (scopes.includes('audit')) tasks.push(docs.loadAuditLogs())
    if (tasks.length === 0) return
    try {
      await Promise.all(tasks)
    } catch {
      // keep current UI interactive
    }
  },
}

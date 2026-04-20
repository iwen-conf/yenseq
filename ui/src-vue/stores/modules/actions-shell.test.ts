import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

const defaultUser = {
  id: 'user-1',
  email: 'owner@example.com',
  nickname: '所有者',
  role: 'owner',
}

const apiMocks = vi.hoisted(() => ({
  clearTokens: vi.fn(),
  consumeOIDCCallback: vi.fn(),
  exportDashboardOperationsReport: vi.fn(),
  getAuthOptions: vi.fn(),
  getDashboardAlerts: vi.fn(),
  getDashboardOverview: vi.fn(),
  getDashboardTrends: vi.fn(),
  getErrorCode: vi.fn(),
  getErrorMessage: vi.fn((error: { message?: string } | undefined, fallback?: string) => error?.message || fallback || '请求失败'),
  getMe: vi.fn(),
  login: vi.fn(),
  refreshAccessToken: vi.fn(),
  register: vi.fn(),
  setTokens: vi.fn(),
  startOIDCLogin: vi.fn(),
}))

const liveSyncMocks = vi.hoisted(() => ({
  startRemoteLiveSync: vi.fn(),
  subscribeLiveSync: vi.fn(),
}))

const documentsStoreMock = vi.hoisted(() => ({
  pageError: '',
  pageNotice: '',
  loadAuditLogs: vi.fn(),
  loadAdjustDocs: vi.fn(),
  loadCountDocs: vi.fn(),
  loadInventoryView: vi.fn(),
  loadPurchaseDocs: vi.fn(),
  loadPurchaseReturnDocs: vi.fn(),
  loadSalesDocs: vi.fn(),
  loadSalesReturnDocs: vi.fn(),
}))

const workspaceStoreMock = vi.hoisted(() => ({
  pageError: '',
  pageNotice: '',
  loadAdminConsoleSettings: vi.fn(),
  loadMasterDataView: vi.fn(),
  loadSettlementView: vi.fn(),
  loadUsers: vi.fn(),
}))

vi.mock('../../../src/api', () => ({
  clearTokens: apiMocks.clearTokens,
  consumeOIDCCallback: apiMocks.consumeOIDCCallback,
  exportDashboardOperationsReport: apiMocks.exportDashboardOperationsReport,
  getAuthOptions: apiMocks.getAuthOptions,
  getDashboardAlerts: apiMocks.getDashboardAlerts,
  getDashboardOverview: apiMocks.getDashboardOverview,
  getDashboardTrends: apiMocks.getDashboardTrends,
  getErrorCode: apiMocks.getErrorCode,
  getErrorMessage: apiMocks.getErrorMessage,
  getMe: apiMocks.getMe,
  login: apiMocks.login,
  refreshAccessToken: apiMocks.refreshAccessToken,
  register: apiMocks.register,
  setTokens: apiMocks.setTokens,
  startOIDCLogin: apiMocks.startOIDCLogin,
}))

vi.mock('../../../src/workspace/liveSync', () => ({
  startRemoteLiveSync: liveSyncMocks.startRemoteLiveSync,
  subscribeLiveSync: liveSyncMocks.subscribeLiveSync,
}))

vi.mock('../documents', () => ({
  useDocumentsStore: () => documentsStoreMock,
}))

vi.mock('../workspace', () => ({
  useWorkspaceStore: () => workspaceStoreMock,
}))

import { useShellStore } from '../shell'

function createStorage() {
  const data = new Map<string, string>()
  return {
    getItem(key: string) {
      return data.has(key) ? data.get(key) || null : null
    },
    setItem(key: string, value: string) {
      data.set(key, String(value))
    },
    removeItem(key: string) {
      data.delete(key)
    },
    clear() {
      data.clear()
    },
  }
}

describe('shell actions', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    Object.defineProperty(window, 'localStorage', {
      value: createStorage(),
      configurable: true,
    })
    window.history.replaceState({}, '', '/')

    documentsStoreMock.pageError = ''
    documentsStoreMock.pageNotice = ''
    workspaceStoreMock.pageError = ''
    workspaceStoreMock.pageNotice = ''

    apiMocks.getAuthOptions.mockResolvedValue({ oidc_enabled: true })
    apiMocks.getDashboardOverview.mockResolvedValue({ metrics: {} })
    apiMocks.getDashboardTrends.mockResolvedValue([])
    apiMocks.getDashboardAlerts.mockResolvedValue([])
    apiMocks.getMe.mockResolvedValue(defaultUser)
    apiMocks.getErrorCode.mockReturnValue('')
    apiMocks.login.mockResolvedValue({
      access_token: 'access-token',
      refresh_token: 'refresh-token',
      user: defaultUser,
    })
    apiMocks.register.mockResolvedValue({
      access_token: 'access-token',
      refresh_token: 'refresh-token',
      user: defaultUser,
    })
    apiMocks.consumeOIDCCallback.mockImplementation(() => {
      apiMocks.setTokens('oidc-access-token', 'oidc-refresh-token')
      return '/workspace/dashboard'
    })
    liveSyncMocks.startRemoteLiveSync.mockReturnValue(() => undefined)
    liveSyncMocks.subscribeLiveSync.mockReturnValue(() => undefined)
    workspaceStoreMock.loadAdminConsoleSettings.mockResolvedValue(undefined)
    workspaceStoreMock.loadMasterDataView.mockResolvedValue(undefined)
    workspaceStoreMock.loadSettlementView.mockResolvedValue(undefined)
    workspaceStoreMock.loadUsers.mockResolvedValue(undefined)
  })

  it('enters the workspace immediately after local login without a hard refresh', async () => {
    const store = useShellStore()

    await store.handleAuth()

    expect(apiMocks.login).toHaveBeenCalledWith('demo@example.com', 'password123')
    expect(apiMocks.setTokens).toHaveBeenCalledWith('access-token', 'refresh-token')
    expect(store.shellMode).toBe('workspace')
    expect(store.currentUser).toEqual(defaultUser)
    expect(store.currentPath).toBe('/workspace/dashboard')
    expect(window.localStorage.getItem('cloudpsi_current_user')).toBe(JSON.stringify(defaultUser))
    expect(workspaceStoreMock.loadAdminConsoleSettings).toHaveBeenCalledTimes(1)
    expect(liveSyncMocks.startRemoteLiveSync).toHaveBeenCalledTimes(1)
    expect(apiMocks.getDashboardOverview).toHaveBeenCalledTimes(1)
    expect(apiMocks.getDashboardTrends).toHaveBeenCalledTimes(1)
    expect(apiMocks.getDashboardAlerts).toHaveBeenCalledWith(50)
  })

  it('finalizes the OIDC callback session so the workspace opens without a manual refresh', async () => {
    window.history.replaceState({}, '', '/auth/oidc/callback#accessToken=oidc&refreshToken=refresh&expiresIn=3600')
    const store = useShellStore()

    await store.initialize()

    expect(apiMocks.consumeOIDCCallback).toHaveBeenCalledWith('#accessToken=oidc&refreshToken=refresh&expiresIn=3600')
    expect(store.shellMode).toBe('workspace')
    expect(store.currentUser).toEqual(defaultUser)
    expect(store.currentPath).toBe('/workspace/dashboard')
    expect(window.localStorage.getItem('cloudpsi_current_user')).toBe(JSON.stringify(defaultUser))
    expect(workspaceStoreMock.loadAdminConsoleSettings).toHaveBeenCalledTimes(1)
    expect(liveSyncMocks.startRemoteLiveSync).toHaveBeenCalledTimes(1)
    expect(apiMocks.getDashboardOverview).toHaveBeenCalledTimes(1)
  })
})

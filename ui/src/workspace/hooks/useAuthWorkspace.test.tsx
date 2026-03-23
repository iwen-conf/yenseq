import { render, waitFor } from '@solidjs/testing-library'
import { createSignal } from 'solid-js'
import { vi, describe, it, expect, beforeEach } from 'vitest'

const authApiMocks = vi.hoisted(() => ({
  clearTokens: vi.fn(),
  consumeOIDCCallback: vi.fn(),
  getAuthOptions: vi.fn(),
  getErrorCode: vi.fn(),
  getErrorMessage: vi.fn(),
  getMe: vi.fn(),
  login: vi.fn(),
  refreshAccessToken: vi.fn(),
  register: vi.fn(),
  setTokens: vi.fn(),
  startOIDCLogin: vi.fn(),
}))

vi.mock('../../api', () => ({
  clearTokens: authApiMocks.clearTokens,
  consumeOIDCCallback: authApiMocks.consumeOIDCCallback,
  getAuthOptions: authApiMocks.getAuthOptions,
  getErrorCode: authApiMocks.getErrorCode,
  getErrorMessage: authApiMocks.getErrorMessage,
  getMe: authApiMocks.getMe,
  login: authApiMocks.login,
  refreshAccessToken: authApiMocks.refreshAccessToken,
  register: authApiMocks.register,
  setTokens: authApiMocks.setTokens,
  startOIDCLogin: authApiMocks.startOIDCLogin,
}))

import { useAuthWorkspace } from './useAuthWorkspace'

describe('useAuthWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const store = new Map<string, string>()
    Object.defineProperty(globalThis, 'localStorage', {
      configurable: true,
      value: {
        getItem: (key: string) => store.get(key) ?? null,
        setItem: (key: string, value: string) => {
          store.set(key, String(value))
        },
        removeItem: (key: string) => {
          store.delete(key)
        },
        clear: () => {
          store.clear()
        },
      },
    })
    authApiMocks.getAuthOptions.mockResolvedValue({ oidc_enabled: true })
    authApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
    authApiMocks.getErrorCode.mockReturnValue('')
    authApiMocks.getMe.mockRejectedValue(new Error('no session'))
  })

  it('logs in and navigates to dashboard', async () => {
    const [isOIDCCallback] = createSignal(false)
    const navigatePath = vi.fn()
    const navigateToTab = vi.fn()
    const onAfterLogin = vi.fn().mockResolvedValue(undefined)
    const onLogoutReset = vi.fn()
    authApiMocks.login.mockResolvedValue({
      access_token: 'access-1',
      refresh_token: 'refresh-1',
      user: { id: 'user-1', nickname: '演示账号', email: 'demo@example.com', role: 'owner' },
    })

    let workspace!: ReturnType<typeof useAuthWorkspace>
    render(() => {
      workspace = useAuthWorkspace({
        isOIDCCallback,
        navigatePath,
        navigateToTab,
        normalizeClientPath: (raw) => raw,
        onAfterLogin,
        onLogoutReset,
      })
      return null
    })

    workspace.setEmail('owner@example.com')
    workspace.setPassword('secret')
    await workspace.handleAuth()

    expect(authApiMocks.login).toHaveBeenCalledWith('owner@example.com', 'secret')
    expect(authApiMocks.setTokens).toHaveBeenCalledWith('access-1', 'refresh-1')
    expect(workspace.currentUser()?.id).toBe('user-1')
    expect(navigateToTab).toHaveBeenCalledWith('dashboard', true)
    expect(onAfterLogin).toHaveBeenCalledTimes(1)
  })

  it('handles OIDC callback and logout', async () => {
    const [isOIDCCallback] = createSignal(true)
    const navigatePath = vi.fn()
    const navigateToTab = vi.fn()
    const onAfterLogin = vi.fn().mockResolvedValue(undefined)
    const onLogoutReset = vi.fn()
    authApiMocks.consumeOIDCCallback.mockReturnValue('/workspace/dashboard')
    authApiMocks.getMe.mockResolvedValue({ id: 'user-2', nickname: 'OIDC账号', email: 'oidc@example.com', role: 'admin' })

    let workspace!: ReturnType<typeof useAuthWorkspace>
    render(() => {
      workspace = useAuthWorkspace({
        isOIDCCallback,
        navigatePath,
        navigateToTab,
        normalizeClientPath: (raw) => raw,
        onAfterLogin,
        onLogoutReset,
      })
      return null
    })

    await waitFor(() => {
      expect(workspace.currentUser()?.id).toBe('user-2')
    })
    expect(navigatePath).toHaveBeenCalledWith('/workspace/dashboard', true)
    expect(onAfterLogin).toHaveBeenCalledTimes(1)

    workspace.handleLogout()
    expect(authApiMocks.clearTokens).toHaveBeenCalledTimes(1)
    expect(onLogoutReset).toHaveBeenCalledTimes(1)
    expect(navigateToTab).toHaveBeenCalledWith('dashboard', true)
    expect(workspace.currentUser()).toBeNull()
  })

  it('shows inactive account message on login failure', async () => {
    const [isOIDCCallback] = createSignal(false)
    authApiMocks.getErrorMessage.mockReturnValueOnce('当前账号已停用')
    authApiMocks.login.mockRejectedValue({
      response: { data: { message: '当前账号已停用' } },
    })

    let workspace!: ReturnType<typeof useAuthWorkspace>
    render(() => {
      workspace = useAuthWorkspace({
        isOIDCCallback,
        navigatePath: vi.fn(),
        navigateToTab: vi.fn(),
        normalizeClientPath: (raw) => raw,
        onAfterLogin: vi.fn().mockResolvedValue(undefined),
        onLogoutReset: vi.fn(),
      })
      return null
    })

    workspace.setEmail('inactive@example.com')
    workspace.setPassword('password123')
    await workspace.handleAuth()

    expect(workspace.authError()).toBe('当前账号已停用')
  })
})

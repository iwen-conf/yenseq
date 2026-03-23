import { createSignal, onMount, type Accessor } from 'solid-js'

import {
  clearTokens,
  consumeOIDCCallback,
  getAuthOptions,
  getErrorCode,
  getErrorMessage,
  getMe,
  login,
  refreshAccessToken,
  register,
  setTokens,
  startOIDCLogin,
  type User,
} from '../../api'
import type { TabKey } from '../types'

type UseAuthWorkspaceOptions = {
  isOIDCCallback: Accessor<boolean>
  navigatePath: (path: string, replace?: boolean) => void
  navigateToTab: (tab: TabKey, replace?: boolean) => void
  normalizeClientPath: (raw: string) => string
  onAfterLogin: () => Promise<void>
  onLogoutReset: () => void
}

export function useAuthWorkspace(options: UseAuthWorkspaceOptions) {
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
  const [currentUser, setCurrentUser] = createSignal<User | null>(null)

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
      const optionsResult = await getAuthOptions()
      setOIDCEnabled(Boolean(optionsResult.oidc_enabled))
    } catch {
      setOIDCEnabled(false)
    }
  }

  async function handleOIDCCallback() {
    setOIDCCallbackBusy(true)
    setOIDCCallbackError('')
    setAuthError('')

    try {
      const next = options.normalizeClientPath(consumeOIDCCallback(window.location.hash))
      const user = await getMe()
      setCurrentUser(user)
      options.navigatePath(next, true)
      await options.onAfterLogin()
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
    if (options.isOIDCCallback()) {
      await handleOIDCCallback()
      return
    }
    await restoreSession()
  }

  onMount(() => {
    void initializeAuth()
  })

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
      options.navigateToTab('dashboard', true)
      await options.onAfterLogin()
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
    options.navigatePath('/', true)
    setOIDCCallbackError('')
    setAuthError('')
    setAuthMode('login')
  }

  function handleLogout() {
    const nextEmail = currentUser()?.email || email()
    clearTokens()
    setCurrentUser(null)
    options.onLogoutReset()
    setAuthError('')
    setAuthMode('login')
    options.navigateToTab('dashboard', true)
    setEmail(nextEmail)
    setPassword('')
    setNickname('演示账号')
  }

  return {
    email,
    setEmail,
    password,
    setPassword,
    nickname,
    setNickname,
    authMode,
    setAuthMode,
    authError,
    setAuthError,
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
  }
}

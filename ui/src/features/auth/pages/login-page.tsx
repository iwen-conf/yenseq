import { useEffect } from 'react'
import { Link, useLocation, useNavigate } from '@/lib/router'
import { useAuthStore } from '@/lib/stores/auth-store'
import { Separator } from '@/components/ui/separator'
import { LoginForm } from '../components/login-form'
import { OIDCButton } from '../components/oidc-button'
import { OnePassKeyButton } from '../components/onepasskey-button'
import { useAuthOptions } from '../hooks/use-auth-options'
import type { AuthOptions } from '@/types/api'

interface LocationState {
  from?: string
}

export function identityLoginVisibility(options?: Pick<AuthOptions, 'oidc_enabled' | 'onepasskey_enabled' | 'onepasskey_available'>) {
  const showOnePassKey = !!options?.onepasskey_enabled && !!options?.onepasskey_available
  const showOIDC = !!options?.oidc_enabled
  return {
    showOnePassKey,
    showOIDC,
    showIdentityLogin: showOnePassKey || showOIDC,
  }
}

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const state = (location.state ?? null) as LocationState | null
  const from = state?.from && state.from !== '/login' ? state.from : '/dashboard'
  const accessToken = useAuthStore((s) => s.accessToken)
  const optionsQuery = useAuthOptions()
  const { showIdentityLogin, showOIDC, showOnePassKey } = identityLoginVisibility(optionsQuery.data)

  useEffect(() => {
    if (accessToken) navigate(from, { replace: true })
  }, [accessToken, from, navigate])

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-1 text-center lg:text-left">
        <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
          CloudPSI · 登录
        </p>
        <h1 className="text-2xl font-semibold tracking-tight">欢迎回到 CloudPSI</h1>
        <p className="text-sm text-muted-foreground">
          支持自然语言快速录单，轻松完成业务录入。
        </p>
      </header>

      {showIdentityLogin ? (
        <div className="space-y-3">
          {showOnePassKey ? (
            <OnePassKeyButton onSuccess={() => navigate(from, { replace: true })} disabled={optionsQuery.isPending} />
          ) : null}
          {showOIDC ? <OIDCButton redirect={from} loading={optionsQuery.isPending} /> : null}
          <div className="flex items-center gap-3 text-xs text-muted-foreground">
            <Separator className="flex-1" />
            <span>或者</span>
            <Separator className="flex-1" />
          </div>
        </div>
      ) : null}

      <LoginForm onSuccess={() => navigate(from, { replace: true })} />

      <p className="text-center text-xs text-muted-foreground">
        遇到问题？可以
        <Link to="/register" className="mx-1 font-medium text-brand-600 hover:underline">
          注册一个新账号
        </Link>
        ，或者联系你的老板开通。
      </p>
    </div>
  )
}

export default LoginPage

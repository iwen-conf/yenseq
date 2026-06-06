import { useEffect } from 'react'
import { Link, useLocation, useNavigate } from '@/lib/router'
import { useAuthStore } from '@/lib/stores/auth-store'
import { Separator } from '@/components/ui/separator'
import { LoginForm } from '../components/login-form'
import { OIDCButton } from '../components/oidc-button'
import { OnePassKeyButton } from '../components/onepasskey-button'
import { useAuthOptions } from '../hooks/use-auth-options'

interface LocationState {
  from?: string
}

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const state = (location.state ?? null) as LocationState | null
  const from = state?.from && state.from !== '/login' ? state.from : '/dashboard'
  const accessToken = useAuthStore((s) => s.accessToken)
  const optionsQuery = useAuthOptions()
  const onePassKeyEnabled = !!optionsQuery.data?.onepasskey_enabled
  const oidcEnabled = !!optionsQuery.data?.oidc_enabled
  const showOIDC = oidcEnabled && !onePassKeyEnabled
  const showIdentityLogin = onePassKeyEnabled || showOIDC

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
          今天也可以像聊天一样，轻松录完单子。
        </p>
      </header>

      {showIdentityLogin ? (
        <div className="space-y-3">
          {onePassKeyEnabled ? (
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

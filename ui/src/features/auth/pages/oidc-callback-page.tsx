import { useEffect, useState } from 'react'
import { Link, useNavigate } from '@/lib/router'
import { AlertCircleIcon, Loader2Icon } from 'lucide-react'
import { consumeOIDCCallback } from '@/lib/api/oidc'
import { useAuthStore } from '@/lib/stores/auth-store'
import { Button } from '@/components/ui/button'

export function OIDCCallbackPage() {
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)
  const [done, setDone] = useState(false)

  useEffect(() => {
    const fragment = consumeOIDCCallback(window.location.hash)
    if (fragment.errorMessage) {
      setError(fragment.errorMessage)
      return
    }
    if (!fragment.accessToken || !fragment.refreshToken) {
      setError('统一登录没有返回有效的凭证，请回到登录页再试一次。')
      return
    }
    const expiresIn = Number.parseInt(fragment.expiresIn ?? '0', 10)
    useAuthStore
      .getState()
      .setTokens(fragment.accessToken, fragment.refreshToken, Number.isFinite(expiresIn) ? expiresIn : 0)
    setDone(true)
    const next = fragment.next && fragment.next.startsWith('/') ? fragment.next : '/dashboard'
    // 把 hash 清掉以防后退按钮重放
    window.history.replaceState(null, '', window.location.pathname + window.location.search)
    const timer = window.setTimeout(() => navigate(next, { replace: true }), fragment.message ? 800 : 200)
    return () => window.clearTimeout(timer)
  }, [navigate])

  if (error) {
    return (
      <div className="space-y-4 text-center lg:text-left">
        <div
          role="alert"
          className="flex items-start gap-2 rounded-md border border-danger-500/30 bg-danger-50/40 px-3 py-2 text-sm text-danger-700"
        >
          <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
          <span>{error}</span>
        </div>
        <Button asChild variant="outline">
          <Link to="/login">回到登录页</Link>
        </Button>
      </div>
    )
  }

  return (
    <div className="flex flex-col items-center gap-3 py-10 text-center text-muted-foreground">
      <Loader2Icon className="size-6 animate-spin" aria-hidden="true" />
      <p className="text-sm">{done ? '懒猫统一登录已连接，正在跳转…' : '正在连接懒猫账号…'}</p>
    </div>
  )
}

export default OIDCCallbackPage

import { useEffect } from 'react'
import { useNavigate } from '@/lib/router'
import { useAuthStore } from '@/lib/stores/auth-store'
import { RegisterForm } from '../components/register-form'

export function RegisterPage() {
  const navigate = useNavigate()
  const accessToken = useAuthStore((s) => s.accessToken)

  useEffect(() => {
    if (accessToken) navigate('/dashboard', { replace: true })
  }, [accessToken, navigate])

  return (
    <div className="flex flex-col gap-6">
      <header className="space-y-1 text-center lg:text-left">
        <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
          CloudPSI · 注册
        </p>
        <h1 className="text-2xl font-semibold tracking-tight">创建你的第一个账号</h1>
        <p className="text-sm text-muted-foreground">
          注册后你会是首位管理员，后续成员由你加入。
        </p>
      </header>
      <RegisterForm onSuccess={() => navigate('/dashboard', { replace: true })} />
    </div>
  )
}

export default RegisterPage

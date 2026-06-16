import { useState, type FormEvent } from 'react'
import { RefreshCwIcon, SearchIcon, ShieldCheckIcon, UserPlusIcon } from 'lucide-react'
import { toast } from 'sonner'

import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  useCreateAdminUser,
  useResetAdminUserPassword,
  useUpdateAdminUserRole,
  useUpdateAdminUserStatus,
  useUsersAdminQuery,
} from '@/lib/queries/admin'
import { useLiveSyncInvalidation } from '@/lib/hooks/use-live-sync'
import { useAuthStore } from '@/lib/stores/auth-store'
import type { User, UserRole } from '@/types/api'
import { ROLE_OPTIONS, roleLabel, statusLabel } from '../admin-metadata'

export function UserAdminPage() {
  const me = useAuthStore((s) => s.me)
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [email, setEmail] = useState('')
  const [nickname, setNickname] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState<UserRole>('seller')
  const [resetPasswords, setResetPasswords] = useState<Record<string, string>>({})

  const usersQuery = useUsersAdminQuery({ keyword, limit: 500 })
  const createUser = useCreateAdminUser()
  const updateRole = useUpdateAdminUserRole()
  const updateStatus = useUpdateAdminUserStatus()
  const resetPassword = useResetAdminUserPassword()

  useLiveSyncInvalidation(() => {
    usersQuery.refetch()
  })

  const users = usersQuery.data ?? []
  const activeCount = users.filter((item) => item.status === 'active').length
  const ownerCount = users.filter((item) => item.role === 'owner').length

  const handleSearch = (event: FormEvent) => {
    event.preventDefault()
    setKeyword(keywordInput.trim())
  }

  const handleInvite = async (event: FormEvent) => {
    event.preventDefault()
    try {
      await createUser.mutateAsync({
        email: email.trim(),
        nickname: nickname.trim(),
        password,
        role,
      })
      setEmail('')
      setNickname('')
      setPassword('')
      setRole('seller')
      toast.success('成员已创建')
    } catch (err) {
      toast.error(errorMessage(err, '创建成员失败'))
    }
  }

  const handleRoleChange = async (user: User, nextRole: string) => {
    if (user.role === nextRole) return
    try {
      await updateRole.mutateAsync({ id: user.id, payload: { role: nextRole } })
      toast.success('角色已更新')
    } catch (err) {
      toast.error(errorMessage(err, '角色更新失败'))
    }
  }

  const handleStatusChange = async (user: User) => {
    const nextStatus = user.status === 'active' ? 'inactive' : 'active'
    try {
      await updateStatus.mutateAsync({ id: user.id, payload: { status: nextStatus } })
      toast.success(nextStatus === 'active' ? '账号已启用' : '账号已停用')
    } catch (err) {
      toast.error(errorMessage(err, '账号状态更新失败'))
    }
  }

  const handleResetPassword = async (user: User) => {
    const nextPassword = (resetPasswords[user.id] ?? '').trim()
    if (nextPassword.length < 8) {
      toast.error('新密码至少需要 8 位字符')
      return
    }
    try {
      await resetPassword.mutateAsync({ id: user.id, payload: { password: nextPassword } })
      setResetPasswords((prev) => ({ ...prev, [user.id]: '' }))
      toast.success('密码已重置')
    } catch (err) {
      toast.error(errorMessage(err, '密码重置失败'))
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="成员与权限"
        description="创建本地成员账号，调整角色、启停状态，并为协作成员重置临时密码。"
        actions={
          <Button variant="outline" onClick={() => usersQuery.refetch()} disabled={usersQuery.isFetching}>
            <RefreshCwIcon className="size-4" aria-hidden="true" />
            刷新
          </Button>
        }
      />

      <div className="grid gap-3 md:grid-cols-3">
        <SummaryCard label="成员总数" value={String(users.length)} helper="本地、OIDC 与 OnePassKey 账号" />
        <SummaryCard label="启用账号" value={String(activeCount)} helper="可正常登录并执行授权操作" />
        <SummaryCard label="Owner" value={String(ownerCount)} helper="系统至少保留一个启用老板账号" />
      </div>

      <section className="rounded-xl border bg-card p-4">
        <form className="grid gap-4 lg:grid-cols-[1fr_1fr_1fr_190px_auto]" onSubmit={handleInvite}>
          <div className="space-y-1.5">
            <Label htmlFor="invite-email">邮箱</Label>
            <Input
              id="invite-email"
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="member@example.com"
              required
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="invite-nickname">昵称</Label>
            <Input
              id="invite-nickname"
              value={nickname}
              onChange={(event) => setNickname(event.target.value)}
              placeholder="成员姓名"
              required
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="invite-password">临时密码</Label>
            <Input
              id="invite-password"
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="至少 8 位"
              minLength={8}
              required
            />
          </div>
          <div className="space-y-1.5">
            <Label>邀请角色</Label>
            <Select value={role} onValueChange={(value) => setRole(value as UserRole)}>
              <SelectTrigger aria-label="邀请角色" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {ROLE_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="flex items-end">
            <Button type="submit" disabled={createUser.isPending} className="w-full">
              <UserPlusIcon className="size-4" aria-hidden="true" />
              邀请成员
            </Button>
          </div>
        </form>
      </section>

      <section className="space-y-3">
        <form className="flex flex-col gap-2 sm:flex-row" onSubmit={handleSearch}>
          <div className="relative flex-1">
            <SearchIcon className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={keywordInput}
              onChange={(event) => setKeywordInput(event.target.value)}
              placeholder="按邮箱或昵称筛选"
              className="pl-9"
              aria-label="筛选成员"
            />
          </div>
          <Button type="submit" variant="outline">
            搜索
          </Button>
        </form>

        {usersQuery.isLoading ? (
          <div className="grid gap-3">
            {Array.from({ length: 4 }).map((_, index) => (
              <Skeleton key={index} className="h-32 rounded-xl" />
            ))}
          </div>
        ) : usersQuery.error ? (
          <ErrorState error={usersQuery.error} onRetry={() => usersQuery.refetch()} />
        ) : users.length === 0 ? (
          <EmptyState
            title="没有匹配的成员"
            description="调整筛选条件，或用上方表单创建一个新成员。"
            icon={<ShieldCheckIcon className="size-6" aria-hidden="true" />}
          />
        ) : (
          <div className="grid gap-3">
            {users.map((user) => {
              const isSelf = user.id === me?.id
              const isOwner = user.role === 'owner'
              const nextStatusLabel = user.status === 'active' ? '停用账号' : '启用账号'
              return (
                <article
                  key={user.id}
                  className="rounded-xl border bg-card p-4 shadow-xs"
                >
                  <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
                    <div className="min-w-0 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <h2 className="truncate text-sm font-semibold">{user.nickname || user.email}</h2>
                        <Badge variant={user.status === 'active' ? 'default' : 'secondary'}>
                          {statusLabel(user.status)}
                        </Badge>
                        <Badge variant="outline">{roleLabel(user.role)}</Badge>
                        {isSelf ? <Badge variant="secondary">当前账号</Badge> : null}
                      </div>
                      <p className="truncate text-sm text-muted-foreground">{user.email}</p>
                      <p className="text-xs text-muted-foreground">
                        {authProviderLabel(user.auth_provider)} · 创建于{' '}
                        {formatDate(user.created_at)}
                      </p>
                    </div>

                    <div className="grid gap-2 sm:grid-cols-[180px_220px_auto] lg:min-w-[620px]">
                      <Select
                        value={String(user.role)}
                        disabled={isOwner || updateRole.isPending}
                        onValueChange={(nextRole) => handleRoleChange(user, nextRole)}
                      >
                        <SelectTrigger aria-label={`${user.email} 角色`} className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="owner" disabled>
                            {roleLabel('owner')}
                          </SelectItem>
                          {ROLE_OPTIONS.map((option) => (
                            <SelectItem key={option.value} value={option.value}>
                              {option.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>

                      <Input
                        type="password"
                        value={resetPasswords[user.id] ?? ''}
                        onChange={(event) =>
                          setResetPasswords((prev) => ({ ...prev, [user.id]: event.target.value }))
                        }
                        aria-label={`${user.email} 新密码`}
                        placeholder="新密码"
                        minLength={8}
                        disabled={isOwner || resetPassword.isPending}
                      />

                      <div className="flex gap-2">
                        <Button
                          type="button"
                          variant="outline"
                          onClick={() => handleResetPassword(user)}
                          disabled={isOwner || resetPassword.isPending}
                          aria-label={`${user.email} 重置密码`}
                        >
                          重置密码
                        </Button>
                        <Button
                          type="button"
                          variant={user.status === 'active' ? 'outline' : 'default'}
                          onClick={() => handleStatusChange(user)}
                          disabled={isSelf || updateStatus.isPending}
                          aria-label={`${user.email} ${nextStatusLabel}`}
                        >
                          {user.status === 'active' ? '停用' : '启用'}
                        </Button>
                      </div>
                    </div>
                  </div>
                </article>
              )
            })}
          </div>
        )}
      </section>
    </div>
  )
}

function SummaryCard({ label, value, helper }: { label: string; value: string; helper: string }) {
  return (
    <div className="rounded-xl border bg-card px-4 py-3">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-2xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-muted-foreground">{helper}</p>
    </div>
  )
}

function formatDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function authProviderLabel(provider: string | undefined): string {
  switch (provider) {
    case 'oidc':
      return 'OIDC 账号'
    case 'onepasskey':
      return 'OnePassKey 账号'
    case 'wechat':
      return '微信账号'
    default:
      return '本地账号'
  }
}

function errorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message) return err.message
  return fallback
}

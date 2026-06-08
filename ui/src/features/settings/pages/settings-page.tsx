import type { ReactNode } from 'react'
import { CommandIcon, MonitorIcon, MoonIcon, SunIcon } from 'lucide-react'
import { toast } from 'sonner'

import { PageHeader } from '@/components/layout/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Switch } from '@/components/ui/switch'
import { useAuthStore } from '@/lib/stores/auth-store'
import { useShellStore, type ThemeMode } from '@/lib/stores/shell-store'
import { roleLabel, statusLabel } from '@/features/admin/admin-metadata'

const THEME_OPTIONS: Array<{ value: ThemeMode; label: string; icon: typeof SunIcon }> = [
  { value: 'light', label: '浅色', icon: SunIcon },
  { value: 'dark', label: '深色', icon: MoonIcon },
  { value: 'system', label: '跟随系统', icon: MonitorIcon },
]

export function SettingsPage() {
  const me = useAuthStore((s) => s.me)
  const theme = useShellStore((s) => s.theme)
  const setTheme = useShellStore((s) => s.setTheme)
  const sidebarCollapsed = useShellStore((s) => s.sidebarCollapsed)
  const setSidebarCollapsed = useShellStore((s) => s.setSidebarCollapsed)
  const setCommandOpen = useShellStore((s) => s.setCommandOpen)

  const handleThemeChange = (value: string) => {
    setTheme(value as ThemeMode)
    toast.success('偏好设置已保存')
  }

  const handleSidebarChange = (checked: boolean) => {
    setSidebarCollapsed(checked)
    toast.success('侧栏偏好已保存')
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="偏好设置"
        description="调整当前工作台显示偏好，并查看当前账号的基础信息。"
        actions={
          <Button variant="outline" onClick={() => setCommandOpen(true)}>
            <CommandIcon className="size-4" aria-hidden="true" />
            打开命令面板
          </Button>
        }
      />

      <section className="grid gap-4 lg:grid-cols-[1fr_1.2fr]">
        <div className="rounded-xl border bg-card p-4">
          <div className="space-y-1">
            <h2 className="text-sm font-semibold">当前账号</h2>
            <p className="text-xs text-muted-foreground">本地会话中的身份和授权入口。</p>
          </div>
          <div className="mt-4 space-y-3">
            <InfoRow label="昵称" value={me?.nickname || '-'} />
            <InfoRow label="邮箱" value={me?.email || '-'} />
            <InfoRow
              label="角色"
              value={
                <span className="inline-flex items-center gap-2">
                  {roleLabel(me?.role)}
                  {me?.role ? <Badge variant="outline">{roleLabel(me.role)}</Badge> : null}
                </span>
              }
            />
            <InfoRow label="账号状态" value={statusLabel(me?.status)} />
          </div>
        </div>

        <div className="rounded-xl border bg-card p-4">
          <div className="space-y-1">
            <h2 className="text-sm font-semibold">界面偏好</h2>
            <p className="text-xs text-muted-foreground">这些设置会保存在当前浏览器。</p>
          </div>

          <div className="mt-5 space-y-5">
            <div className="space-y-3">
              <Label>主题模式</Label>
              <RadioGroup value={theme} onValueChange={handleThemeChange} className="grid gap-2 sm:grid-cols-3">
                {THEME_OPTIONS.map((option) => {
                  const Icon = option.icon
                  const id = `theme-${option.value}`
                  return (
                    <Label
                      key={option.value}
                      htmlFor={id}
                      className="flex cursor-pointer items-center gap-3 rounded-lg border bg-background px-3 py-2 text-sm transition-colors has-[[data-state=checked]]:border-primary has-[[data-state=checked]]:bg-accent"
                    >
                      <RadioGroupItem id={id} value={option.value} aria-label={option.label} />
                      <Icon className="size-4 text-muted-foreground" aria-hidden="true" />
                      {option.label}
                    </Label>
                  )
                })}
              </RadioGroup>
            </div>

            <div className="flex items-center justify-between gap-4 rounded-lg border bg-background px-3 py-3">
              <div>
                <Label htmlFor="sidebar-collapsed">默认收起侧栏</Label>
                <p className="mt-1 text-xs text-muted-foreground">适合小屏幕或需要更多表格空间的场景。</p>
              </div>
              <Switch
                id="sidebar-collapsed"
                checked={sidebarCollapsed}
                onCheckedChange={handleSidebarChange}
                aria-label="默认收起侧栏"
              />
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}

function InfoRow({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="grid grid-cols-[96px_1fr] gap-3 text-sm">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0 break-words font-medium">{value}</dd>
    </div>
  )
}

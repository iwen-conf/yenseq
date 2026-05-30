import { LogOutIcon, UserCircle2Icon } from 'lucide-react'
import { useNavigate } from 'react-router'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { useAuthStore } from '@/lib/stores/auth-store'

const ROLE_LABELS: Record<string, string> = {
  owner: '老板',
  admin: '管理员',
  buyer: '采购',
  seller: '销售',
  warehouse_clerk: '仓管',
  auditor: '审计',
  store_clerk: '店员',
  store_manager: '店长',
  product_lead: '产品负责人',
  operations_lead: '运营负责人',
  supply_chain_lead: '供应链负责人',
}

export function UserMenu() {
  const navigate = useNavigate()
  const me = useAuthStore((s) => s.me)
  const clear = useAuthStore((s) => s.clear)

  const initials = (me?.nickname || me?.email || '?').slice(0, 1).toUpperCase()

  const handleLogout = () => {
    clear()
    navigate('/login', { replace: true })
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="inline-flex items-center gap-2 rounded-full border border-border bg-background px-2 py-1 text-sm transition-colors hover:bg-accent hover:text-accent-foreground">
        <Avatar className="size-7">
          <AvatarFallback className="bg-brand-100 text-xs font-medium text-brand-700">
            {initials}
          </AvatarFallback>
        </Avatar>
        <span className="hidden max-w-[120px] truncate md:inline">
          {me?.nickname || me?.email || '未登录'}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="space-y-0.5">
          <p className="truncate text-sm font-medium">{me?.nickname || me?.email || '—'}</p>
          <p className="truncate text-xs text-muted-foreground">
            {me?.email}
            {me?.role ? ` · ${ROLE_LABELS[me.role] ?? me.role}` : ''}
          </p>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={() => navigate('/settings')}>
          <UserCircle2Icon className="size-4" aria-hidden="true" />
          偏好设置
        </DropdownMenuItem>
        <DropdownMenuItem onClick={handleLogout} className="text-danger-700">
          <LogOutIcon className="size-4" aria-hidden="true" />
          退出登录
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

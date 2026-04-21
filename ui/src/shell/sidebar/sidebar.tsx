import { useState } from 'react'
import { Link, NavLink } from 'react-router'
import { ChevronDownIcon, PackageCheckIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useShellStore } from '@/lib/stores/shell-store'
import { useAuthStore } from '@/lib/stores/auth-store'
import { navItems, type NavItem, type NavLeaf } from './nav-items'

function itemVisible(
  item: Pick<NavItem, 'roles' | 'requires'>,
  ctx: { role: string | undefined; profile: Record<string, boolean | undefined> | null },
): boolean {
  if (item.roles && item.roles.length > 0) {
    if (!ctx.role || !item.roles.includes(ctx.role)) return false
  }
  if (item.requires && item.requires.length > 0) {
    const profile = ctx.profile ?? {}
    return item.requires.every((p) => !!profile[p])
  }
  return true
}

function leafVisible(
  leaf: NavLeaf,
  ctx: { role: string | undefined; profile: Record<string, boolean | undefined> | null },
): boolean {
  return itemVisible(leaf, ctx)
}

export function Sidebar() {
  const collapsed = useShellStore((s) => s.sidebarCollapsed)
  const role = useAuthStore((s) => s.me?.role)
  const profile = useAuthStore((s) => s.permissionProfile)
  const ctx = { role, profile }

  return (
    <aside
      data-collapsed={collapsed ? 'true' : 'false'}
      className={cn(
        'relative flex shrink-0 flex-col border-r border-border bg-card/70 transition-[width] duration-200 ease-out',
        collapsed ? 'w-[72px]' : 'w-[240px]',
      )}
    >
      <div className="flex items-center gap-3 px-4 py-4">
        <Link to="/dashboard" className="inline-flex items-center gap-3">
          <span className="inline-flex size-9 items-center justify-center rounded-lg bg-brand-500 text-primary-foreground shadow-sm">
            <PackageCheckIcon className="size-5" aria-hidden="true" />
          </span>
          {collapsed ? null : (
            <div className="min-w-0 leading-tight">
              <p className="truncate text-sm font-semibold tracking-tight">CloudPSI</p>
              <p className="truncate text-[11px] text-muted-foreground">进销库存 · 对话录单</p>
            </div>
          )}
        </Link>
      </div>

      <nav className="flex-1 overflow-y-auto px-2 pb-6">
        <ul className="space-y-0.5">
          {navItems
            .filter((item) => itemVisible(item, ctx))
            .map((item) => (
              <SidebarItem key={item.key} item={item} collapsed={collapsed} ctx={ctx} />
            ))}
        </ul>
      </nav>
    </aside>
  )
}

interface SidebarItemProps {
  item: NavItem
  collapsed: boolean
  ctx: { role: string | undefined; profile: Record<string, boolean | undefined> | null }
}

function SidebarItem({ item, collapsed, ctx }: SidebarItemProps) {
  const Icon = item.icon
  const children = item.children?.filter((c) => leafVisible(c, ctx)) ?? []
  const [open, setOpen] = useState(true)

  if (!item.to && children.length === 0) return null

  if (children.length === 0 && item.to) {
    return (
      <li>
        <NavLink
          to={item.to}
          end
          className={({ isActive }) =>
            cn(
              'inline-flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground',
              isActive && 'bg-accent text-accent-foreground',
              collapsed && 'justify-center px-0',
            )
          }
          title={collapsed ? item.label : undefined}
        >
          <Icon className="size-5 shrink-0" aria-hidden="true" />
          {collapsed ? null : <span className="truncate">{item.label}</span>}
        </NavLink>
      </li>
    )
  }

  return (
    <li>
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className={cn(
          'group inline-flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground',
          collapsed && 'justify-center px-0',
        )}
        aria-expanded={open}
        title={collapsed ? item.label : undefined}
      >
        <Icon className="size-5 shrink-0" aria-hidden="true" />
        {collapsed ? null : (
          <>
            <span className="flex-1 truncate text-left">{item.label}</span>
            <ChevronDownIcon
              className={cn('size-4 transition-transform', open ? 'rotate-0' : '-rotate-90')}
              aria-hidden="true"
            />
          </>
        )}
      </button>
      {!collapsed && open ? (
        <ul className="mt-1 space-y-0.5 pl-10 pr-1">
          {children.map((leaf) => (
            <li key={leaf.to}>
              <NavLink
                to={leaf.to}
                end
                className={({ isActive }) =>
                  cn(
                    'block rounded-md px-3 py-1.5 text-[13px] text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground',
                    isActive && 'bg-accent/70 text-accent-foreground',
                  )
                }
              >
                {leaf.label}
              </NavLink>
            </li>
          ))}
        </ul>
      ) : null}
    </li>
  )
}


import { useMemo, useState } from 'react'
import { Link, useLocation } from '@/lib/router'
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

interface SidebarProps {
  className?: string
  forceExpanded?: boolean
  onNavigate?: () => void
}

export function Sidebar({ className, forceExpanded = false, onNavigate }: SidebarProps) {
  const storeCollapsed = useShellStore((s) => s.sidebarCollapsed)
  const collapsed = forceExpanded ? false : storeCollapsed
  const role = useAuthStore((s) => s.me?.role)
  const profile = useAuthStore((s) => s.permissionProfile)
  const ctx = { role, profile }
  const location = useLocation()
  const visibleItems = useMemo(
    () => navItems.filter((item) => itemVisible(item, ctx)),
    [ctx.profile, ctx.role],
  )
  const activeKey = useMemo(
    () => resolveActiveKey(visibleItems, ctx, location.pathname, location.search),
    [ctx.profile, ctx.role, location.pathname, location.search, visibleItems],
  )

  return (
    <aside
      data-collapsed={collapsed ? 'true' : 'false'}
      className={cn(
        'relative flex shrink-0 flex-col border-r border-border bg-card/70 transition-[width] duration-200 ease-out',
        forceExpanded ? 'w-full' : collapsed ? 'w-[72px]' : 'w-[240px]',
        className,
      )}
    >
      <div className="flex items-center gap-3 px-4 py-4">
        <Link to="/dashboard" className="inline-flex items-center gap-3" onClick={onNavigate}>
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
          {visibleItems.map((item) => (
            <SidebarItem
              key={item.key}
              item={item}
              collapsed={collapsed}
              ctx={ctx}
              activeKey={activeKey}
              {...(onNavigate ? { onNavigate } : {})}
            />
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
  activeKey: string | null
  onNavigate?: () => void
}

function SidebarItem({ item, collapsed, ctx, activeKey, onNavigate }: SidebarItemProps) {
  const Icon = item.icon
  const children = item.children?.filter((c) => leafVisible(c, ctx)) ?? []
  const [open, setOpen] = useState(true)
  const itemActive = activeKey === item.key

  if (!item.to && children.length === 0) return null

  if (children.length === 0 && item.to) {
    return (
      <li>
        <Link
          to={item.to}
          className={cn(
            'inline-flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground',
            itemActive && 'bg-accent text-accent-foreground',
            collapsed && 'justify-center px-0',
          )}
          title={collapsed ? item.label : undefined}
          aria-current={itemActive ? 'page' : undefined}
          onClick={onNavigate}
        >
          <Icon className="size-5 shrink-0" aria-hidden="true" />
          {collapsed ? null : <span className="truncate">{item.label}</span>}
        </Link>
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
              <Link
                to={leaf.to}
                className={cn(
                  'block rounded-md px-3 py-1.5 text-[13px] text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground',
                  activeKey === leafKey(item, leaf) && 'bg-accent/70 text-accent-foreground',
                )}
                aria-current={activeKey === leafKey(item, leaf) ? 'page' : undefined}
                onClick={onNavigate}
              >
                {leaf.label}
              </Link>
            </li>
          ))}
        </ul>
      ) : null}
    </li>
  )
}

function leafKey(item: NavItem, leaf: NavLeaf): string {
  return `${item.key}:${leaf.to}`
}

function resolveActiveKey(
  items: readonly NavItem[],
  ctx: { role: string | undefined; profile: Record<string, boolean | undefined> | null },
  pathname: string,
  search: string,
): string | null {
  let best: { key: string; score: number } | null = null

  for (const item of items) {
    if (item.to) {
      best = pickBetterMatch(best, item.key, item.to, pathname, search)
    }
    for (const leaf of item.children?.filter((child) => leafVisible(child, ctx)) ?? []) {
      best = pickBetterMatch(best, leafKey(item, leaf), leaf.to, pathname, search)
    }
  }

  return best?.key ?? null
}

function pickBetterMatch(
  current: { key: string; score: number } | null,
  key: string,
  to: string,
  pathname: string,
  search: string,
): { key: string; score: number } | null {
  const target = parseNavTo(to)
  const pathMatches = pathname === target.pathname || pathname.startsWith(`${target.pathname}/`)
  if (!pathMatches) return current

  const searchMatches = target.search ? search === target.search : search === ''
  const score =
    target.pathname.length +
    (target.search && searchMatches ? 10_000 : 0) +
    (searchMatches ? 100 : 0)

  if (!current || score > current.score) return { key, score }
  return current
}

function parseNavTo(to: string): { pathname: string; search: string } {
  const [pathname, query = ''] = to.split('?')
  return {
    pathname: pathname || '/',
    search: query ? `?${query}` : '',
  }
}

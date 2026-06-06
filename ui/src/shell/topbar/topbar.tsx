import { PanelLeftIcon, SearchIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { useShellStore } from '@/lib/stores/shell-store'
import { UserMenu } from './user-menu'
import { NotificationBell } from './notification-bell'

export function Topbar({ onOpenMobileNav }: { onOpenMobileNav?: () => void }) {
  const toggleSidebar = useShellStore((s) => s.toggleSidebar)
  const setCommandOpen = useShellStore((s) => s.setCommandOpen)

  return (
    <header className="flex h-14 items-center gap-3 border-b border-border bg-card/50 px-4">
      <Button
        size="icon-sm"
        variant="ghost"
        className="hidden md:inline-flex"
        onClick={toggleSidebar}
        aria-label="收起或展开侧栏"
      >
        <PanelLeftIcon className="size-4" aria-hidden="true" />
      </Button>
      <Button
        size="icon-sm"
        variant="ghost"
        className="md:hidden"
        onClick={onOpenMobileNav}
        aria-label="打开主导航"
      >
        <PanelLeftIcon className="size-4" aria-hidden="true" />
      </Button>

      <Button
        variant="outline"
        size="sm"
        className="min-w-0 flex-1 justify-start gap-2 text-muted-foreground md:ml-1 md:max-w-sm lg:w-80 lg:flex-none"
        onClick={() => setCommandOpen(true)}
      >
        <SearchIcon className="size-4" aria-hidden="true" />
        <span className="flex-1 truncate text-left">搜索或快速录单（⌘K）</span>
        <kbd className="pointer-events-none hidden rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground md:inline">
          ⌘K
        </kbd>
      </Button>

      <div className="ml-auto flex items-center gap-2">
        <NotificationBell />
        <UserMenu />
      </div>
    </header>
  )
}

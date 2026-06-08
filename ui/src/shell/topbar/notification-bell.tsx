import { BellIcon } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { fetchNotificationUnreadCount } from '@/lib/api/resources/notifications'
import { useLiveSyncInvalidation } from '@/lib/hooks/use-live-sync'
import { useShellStore } from '@/lib/stores/shell-store'
import { NotificationDrawer } from '@/features/notifications/drawer'

export function NotificationBell() {
  const [unreadCount, setUnreadCount] = useState(0)
  const drawerOpen = useShellStore((s) => s.notificationDrawerOpen)
  const setDrawerOpen = useShellStore((s) => s.setNotificationDrawerOpen)

  const refreshCount = useCallback(async () => {
    try {
      const count = await fetchNotificationUnreadCount()
      setUnreadCount(count)
    } catch (err) {
      console.error('Failed to fetch unread count', err)
    }
  }, [])

  useEffect(() => {
    refreshCount()
    const interval = setInterval(refreshCount, 60000)
    return () => clearInterval(interval)
  }, [refreshCount])

  useLiveSyncInvalidation(() => {
    refreshCount()
  })

  const displayCount = unreadCount > 99 ? '99+' : unreadCount

  return (
    <>
      <Button
        variant="ghost"
        size="icon-sm"
        className="relative"
        aria-label="通知"
        onClick={() => setDrawerOpen(true)}
      >
        <BellIcon className="size-4" aria-hidden="true" />
        {unreadCount > 0 && (
          <span className="absolute right-1 top-1 flex size-4 -translate-y-1 translate-x-1 items-center justify-center rounded-full bg-destructive text-[10px] font-medium text-destructive-foreground">
            {displayCount}
          </span>
        )}
      </Button>

      <NotificationDrawer
        open={drawerOpen}
        onOpenChange={setDrawerOpen}
        onCountChange={setUnreadCount}
      />
    </>
  )
}

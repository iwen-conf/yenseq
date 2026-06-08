import { Suspense, useState } from 'react'
import { Outlet } from '@/lib/router'
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet'
import { Sidebar } from '@/shell/sidebar/sidebar'
import { Topbar } from '@/shell/topbar/topbar'
import { SuspenseFallback } from '@/app/suspense-fallback'
import { useShellStore } from '@/lib/stores/shell-store'

export function AppShell() {
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const setNotificationDrawerOpen = useShellStore((s) => s.setNotificationDrawerOpen)

  const handleMobileNavOpenChange = (open: boolean) => {
    setMobileNavOpen(open)
    if (open) {
      setNotificationDrawerOpen(false)
    }
  }

  return (
    <div className="flex min-h-dvh w-full bg-background">
      <Sidebar className="hidden md:flex" />
      <Sheet open={mobileNavOpen} onOpenChange={handleMobileNavOpenChange}>
        <SheetContent side="left" className="w-[288px] max-w-[82vw] p-0" showCloseButton={false}>
          <SheetTitle className="sr-only">主导航</SheetTitle>
          <Sidebar forceExpanded className="h-full w-full border-r-0 bg-card" onNavigate={() => handleMobileNavOpenChange(false)} />
        </SheetContent>
      </Sheet>
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar onOpenMobileNav={() => handleMobileNavOpenChange(true)} />
        <main
          id="main-content"
          className="min-w-0 flex-1 overflow-y-auto px-4 py-4 md:px-6 md:py-6"
          tabIndex={-1}
        >
          <Suspense fallback={<SuspenseFallback />}>
            <Outlet />
          </Suspense>
        </main>
      </div>
    </div>
  )
}

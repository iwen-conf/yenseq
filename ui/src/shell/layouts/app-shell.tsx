import { Suspense } from 'react'
import { Outlet } from 'react-router'
import { Sidebar } from '@/shell/sidebar/sidebar'
import { Topbar } from '@/shell/topbar/topbar'
import { SuspenseFallback } from '@/app/suspense-fallback'

export function AppShell() {
  return (
    <div className="flex min-h-dvh w-full bg-background">
      <Sidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar />
        <main
          id="main-content"
          className="min-w-0 flex-1 overflow-y-auto px-6 py-6"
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

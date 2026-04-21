import { Outlet } from 'react-router'
import type { ReactNode } from 'react'
import { cn } from '@/lib/utils'

interface BlankShellProps {
  children?: ReactNode
  className?: string
}

/** 适用于打印、导出等需要彻底纯净版心的场景。 */
export function BlankShell({ children, className }: BlankShellProps) {
  return (
    <main className={cn('min-h-dvh bg-background', className)}>
      {children ?? <Outlet />}
    </main>
  )
}

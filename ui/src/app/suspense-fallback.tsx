import { Loader2Icon } from 'lucide-react'

export function SuspenseFallback() {
  return (
    <div
      role="status"
      aria-live="polite"
      aria-busy="true"
      className="flex min-h-[60vh] w-full items-center justify-center"
    >
      <div className="inline-flex items-center gap-2 text-sm text-muted-foreground">
        <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
        <span>加载中…</span>
      </div>
    </div>
  )
}

export function BootSplash() {
  return (
    <div
      role="status"
      aria-live="polite"
      aria-busy="true"
      className="flex min-h-dvh w-full items-center justify-center bg-background"
    >
      <div className="inline-flex flex-col items-center gap-3 text-muted-foreground">
        <Loader2Icon className="size-6 animate-spin" aria-hidden="true" />
        <span className="text-sm">CloudPSI 正在启动…</span>
      </div>
    </div>
  )
}

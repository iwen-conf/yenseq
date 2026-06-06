import { AlertTriangleIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'

interface RouteErrorPageProps {
  error?: unknown
}

export function RouteErrorPage({ error }: RouteErrorPageProps) {
  const message = getErrorMessage(error)

  return (
    <main
      role="alert"
      className="flex min-h-[60vh] flex-col items-center justify-center gap-4 px-6 py-12 text-center"
    >
      <AlertTriangleIcon className="size-10 text-danger-500" aria-hidden="true" />
      <div className="space-y-1">
        <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Error</p>
        <h1 className="text-2xl font-semibold tracking-tight">页面出了点问题</h1>
        <p className="max-w-md text-sm text-muted-foreground">
          当前页面渲染失败。可以刷新页面，或返回看板后继续操作。
        </p>
      </div>
      {import.meta.env.DEV ? (
        <pre className="max-h-64 max-w-2xl overflow-auto rounded-md border bg-muted p-3 text-left text-xs text-muted-foreground">
          {message}
        </pre>
      ) : null}
      <div className="flex gap-2">
        <Button variant="outline" onClick={() => window.location.assign('/dashboard')}>
          回到看板
        </Button>
        <Button onClick={() => window.location.reload()}>刷新页面</Button>
      </div>
    </main>
  )
}

function getErrorMessage(error: unknown): string {
  if (isStatusError(error)) {
    return `${error.status} ${error.statusText ?? ''}\n${error.data ?? ''}`.trim()
  }
  if (error instanceof Error) {
    return error.stack || error.message
  }
  return String(error)
}

function isStatusError(error: unknown): error is { status: number; statusText?: string; data?: unknown } {
  return typeof error === 'object' && error !== null && 'status' in error
}

export default RouteErrorPage

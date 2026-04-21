import { AlertTriangleIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { getErrorMessage } from '@/lib/api/envelope'
import type { ReactNode } from 'react'

interface ErrorStateProps {
  title?: ReactNode
  error: unknown
  onRetry?: () => void
  retryLabel?: string
  className?: string
}

export function ErrorState({
  title = '加载失败',
  error,
  onRetry,
  retryLabel = '再试一次',
  className,
}: ErrorStateProps) {
  const message = getErrorMessage(error)
  return (
    <div
      role="alert"
      className={cn(
        'flex flex-col items-center justify-center gap-3 rounded-xl border border-danger-500/30 bg-danger-50/40 px-6 py-12 text-center',
        className,
      )}
    >
      <AlertTriangleIcon className="size-6 text-danger-500" aria-hidden="true" />
      <div className="space-y-1">
        <p className="text-sm font-medium">{title}</p>
        <p className="max-w-md text-xs text-muted-foreground">{message}</p>
      </div>
      {onRetry ? (
        <Button size="sm" variant="outline" onClick={onRetry}>
          {retryLabel}
        </Button>
      ) : null}
    </div>
  )
}

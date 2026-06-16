import * as React from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { ErrorState } from '@/components/feedback/error-state'

interface ChartCardProps {
  title: string
  loading?: boolean
  error?: unknown
  onRetry?: () => void
  children: React.ReactNode
  className?: string
}

export function ChartCard({ title, loading, error, onRetry, children, className }: ChartCardProps) {
  return (
    <Card className={className}>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium">{title}</CardTitle>
      </CardHeader>
      <CardContent className="h-[300px]">
        {loading ? (
          <Skeleton className="h-full w-full rounded-lg" />
        ) : error ? (
          <ErrorState
            title={`${title}加载失败`}
            error={error}
            {...(onRetry ? { onRetry } : {})}
            className="h-full rounded-lg px-4 py-6"
          />
        ) : (
          children
        )}
      </CardContent>
    </Card>
  )
}

import * as React from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { AlertCircleIcon } from 'lucide-react'

interface ChartCardProps {
  title: string
  loading?: boolean
  error?: Error | null
  children: React.ReactNode
  className?: string
}

export function ChartCard({ title, loading, error, children, className }: ChartCardProps) {
  return (
    <Card className={className}>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium">{title}</CardTitle>
      </CardHeader>
      <CardContent className="h-[300px]">
        {loading ? (
          <Skeleton className="h-full w-full rounded-lg" />
        ) : error ? (
          <div className="flex h-full flex-col items-center justify-center gap-2 text-destructive">
            <AlertCircleIcon className="size-8" />
            <p className="text-sm">加载失败</p>
          </div>
        ) : (
          children
        )}
      </CardContent>
    </Card>
  )
}

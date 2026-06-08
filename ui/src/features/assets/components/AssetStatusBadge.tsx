/* eslint-disable @typescript-eslint/no-explicit-any */
import { Badge } from '@/components/ui/badge'
import { formatStatusLabel } from '@/lib/format'
import { cn } from '@/lib/utils'

export interface AssetStatusBadgeProps {
  status: string
  className?: string
}

const statusConfig: Record<string, { label: string; colorClass: string }> = {
  in_stock: { label: '在库', colorClass: 'bg-blue-100 text-blue-700 hover:bg-blue-200' },
  assigned: { label: '领用中', colorClass: 'bg-green-100 text-green-700 hover:bg-green-200' },
  under_repair: { label: '维修中', colorClass: 'bg-orange-100 text-orange-700 hover:bg-orange-200' },
  retired: { label: '已报废', colorClass: 'bg-gray-100 text-gray-700 hover:bg-gray-200' },
}

export function AssetStatusBadge({ status, className }: AssetStatusBadgeProps) {
  const config = statusConfig[status.toLowerCase()] || { label: formatStatusLabel(status), colorClass: 'bg-gray-100 text-gray-700' }
  
  return (
    <Badge variant="outline" className={cn('border-transparent font-medium', config.colorClass, className)}>
      {config.label}
    </Badge>
  )
}

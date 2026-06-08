import { Badge } from '@/components/ui/badge'
import { formatStatusLabel } from '@/lib/format'

interface DocumentStatusBadgeProps {
  status: string | undefined
  className?: string
}

export function DocumentStatusBadge({ status, className }: DocumentStatusBadgeProps) {
  if (!status) return null

  switch (status.toLowerCase()) {
    case 'draft':
      return <Badge variant="secondary" className={className}>草稿</Badge>
    case 'submitted':
    case 'pending_review':
      return <Badge variant="outline" className={`bg-amber-100 text-amber-800 border-amber-200 hover:bg-amber-100 ${className ?? ''}`}>待审核</Badge>
    case 'allocating':
      return <Badge variant="outline" className={`bg-amber-100 text-amber-800 border-amber-200 hover:bg-amber-100 ${className ?? ''}`}>配货中</Badge>
    case 'shipped':
      return <Badge variant="outline" className={`bg-sky-100 text-sky-800 border-sky-200 hover:bg-sky-100 ${className ?? ''}`}>已发货</Badge>
    case 'fulfilled':
    case 'approved':
    case 'completed':
    case 'received':
      return <Badge variant="outline" className={`bg-emerald-100 text-emerald-800 border-emerald-200 hover:bg-emerald-100 ${className ?? ''}`}>已完成</Badge>
    case 'rejected':
      return <Badge variant="destructive" className={className}>已驳回</Badge>
    case 'canceled':
    case 'cancelled':
      return <Badge variant="destructive" className={className}>已取消</Badge>
    default:
      return <Badge variant="secondary" className={className}>{formatStatusLabel(status)}</Badge>
  }
}

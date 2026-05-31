import { Badge } from '@/components/ui/badge'

interface DocumentStatusBadgeProps {
  status: string | undefined
  className?: string
}

export function DocumentStatusBadge({ status, className }: DocumentStatusBadgeProps) {
  if (!status) return null

  switch (status) {
    case 'DRAFT':
      return <Badge variant="secondary" className={className}>草稿</Badge>
    case 'PENDING_REVIEW':
      return <Badge variant="outline" className={`bg-amber-100 text-amber-800 border-amber-200 hover:bg-amber-100 ${className ?? ''}`}>待审批</Badge>
    case 'COMPLETED':
      return <Badge variant="outline" className={`bg-emerald-100 text-emerald-800 border-emerald-200 hover:bg-emerald-100 ${className ?? ''}`}>已完成</Badge>
    case 'CANCELED':
      return <Badge variant="destructive" className={className}>已取消</Badge>
    default:
      return <Badge variant="secondary" className={className}>{status}</Badge>
  }
}

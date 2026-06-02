import { useNavigate, useParams } from 'react-router'
import { ArrowLeftIcon, RefreshCcwIcon } from 'lucide-react'
import { toast } from 'sonner'

import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { ErrorState } from '@/components/feedback/error-state'
import { Skeleton } from '@/components/ui/skeleton'
import { DocumentStatusBadge } from '@/features/shared/document-status-badge'
import { getErrorMessage } from '@/lib/api/envelope'
import { useOrderRequestQuery, useResubmitOrderRequest, useShipmentByBizQuery } from '@/lib/queries/supply-chain'
import { WorkflowTraceTimeline } from '@/features/workflow/components/workflow-trace-timeline'
import { ShipmentTimeline } from '../../shared/shipment-timeline'
import { ShipmentActions } from '../../shared/shipment-actions'

export function OrderRequestDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  
  const { data, isLoading, error, refetch } = useOrderRequestQuery(id)
  const { data: shipment, isLoading: isShipmentLoading } = useShipmentByBizQuery('order_request', id)
  const resubmitMutation = useResubmitOrderRequest()

  const handleResubmit = () => {
    if (!id) return
    resubmitMutation.mutate(id, {
      onSuccess: () => {
        toast.success('单据已重新提交审批')
      },
      onError: (err) => {
        toast.error(getErrorMessage(err, '重新提交失败'))
      }
    })
  }

  if (isLoading) {
    return (
      <div className="flex h-full flex-col">
        <PageHeader title={
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate(-1)}>
              <ArrowLeftIcon className="size-4" />
            </Button>
            单据详情
          </div>
        } />
        <div className="p-6 space-y-4">
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-64 w-full" />
        </div>
      </div>
    )
  }

  if (error || !data) {
    return (
      <div className="flex h-full flex-col">
        <PageHeader title={
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate(-1)}>
              <ArrowLeftIcon className="size-4" />
            </Button>
            单据详情
          </div>
        } />
        <div className="flex-1 p-6">
          <ErrorState error={error} onRetry={refetch} />
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-full flex-col">
      <PageHeader 
        title={
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate(-1)}>
              <ArrowLeftIcon className="size-4" />
            </Button>
            订货请求: {data.no}
          </div>
        } 
        actions={
          <div className="flex items-center gap-2">
            <ShipmentActions shipment={shipment ?? null} />
            {data.status === 'draft' ? (
              <Button onClick={handleResubmit} disabled={resubmitMutation.isPending}>
                <RefreshCcwIcon className="mr-2 size-4" />
                重新提交
              </Button>
            ) : undefined}
          </div>
        }
      />
      <div className="flex-1 overflow-auto p-4 md:p-6 space-y-6">
        {data.status === 'draft' && (
          <div className="bg-amber-50 border border-amber-200 text-amber-800 p-4 rounded-lg flex items-center justify-between">
            <span>此单据在草稿状态或被驳回，请编辑后重新提交。</span>
          </div>
        )}

        <div className="grid gap-6 md:grid-cols-3">
          <div className="md:col-span-2 space-y-6">
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 bg-card p-5 rounded-xl border shadow-sm">
              <div>
                <div className="text-sm text-muted-foreground">状态</div>
                <div className="mt-1"><DocumentStatusBadge status={data.status} /></div>
              </div>
              <div>
                <div className="text-sm text-muted-foreground">门店 ID</div>
                <div className="mt-1 font-medium">{data.store_id}</div>
              </div>
              <div>
                <div className="text-sm text-muted-foreground">总金额</div>
                <div className="mt-1 font-medium"><AmountDisplay value={data.total_amount_cents} /></div>
              </div>
              <div>
                <div className="text-sm text-muted-foreground">创建时间</div>
                <div className="mt-1 font-medium"><DateTimeDisplay value={data.created_at} /></div>
              </div>
            </div>

            <div className="bg-card rounded-xl border shadow-sm overflow-hidden">
              <div className="px-5 py-4 border-b bg-muted/20">
                <h3 className="font-medium">商品明细 ({data.items?.length || 0})</h3>
              </div>
              <div className="p-0 overflow-x-auto">
                <table className="w-full text-sm text-left">
                  <thead className="bg-muted/40 text-muted-foreground border-b">
                    <tr>
                      <th className="px-5 py-3 font-medium">商品 ID</th>
                      <th className="px-5 py-3 font-medium text-right">数量</th>
                      <th className="px-5 py-3 font-medium text-right">单价</th>
                      <th className="px-5 py-3 font-medium">备注</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y">
                    {data.items?.map((item) => (
                      <tr key={item.id} className="hover:bg-muted/20">
                        <td className="px-5 py-3">{item.product_id}</td>
                        <td className="px-5 py-3 text-right">{item.quantity}</td>
                        <td className="px-5 py-3 text-right">
                          {item.unit_price_cents != null ? <AmountDisplay value={item.unit_price_cents} /> : '-'}
                        </td>
                        <td className="px-5 py-3">{item.remark || '-'}</td>
                      </tr>
                    ))}
                    {!data.items?.length && (
                      <tr>
                        <td colSpan={4} className="px-5 py-8 text-center text-muted-foreground">无商品明细</td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div className="md:col-span-1 space-y-6">
            <div className="bg-card rounded-xl border shadow-sm p-5">
              <h3 className="font-medium mb-4">审批时间线</h3>
              {id && <WorkflowTraceTimeline bizType="order_request" bizId={id} />}
            </div>
            <div className="bg-card rounded-xl border shadow-sm p-5">
              {isShipmentLoading ? (
                <Skeleton className="h-24 w-full" />
              ) : (
                <ShipmentTimeline 
                  status={shipment?.status ?? data.status}
                  allocatedBy={shipment?.allocated_by}
                  allocatedAt={shipment?.allocated_at}
                  shippedBy={shipment?.shipped_by}
                  shippedAt={shipment?.shipped_at}
                  receivedBy={shipment?.received_by}
                  receivedAt={shipment?.received_at}
                  carrier={shipment?.carrier}
                  trackingNo={shipment?.tracking_no}
                  className="border-none p-0 bg-transparent"
                />
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

import { useEffect, useState } from 'react'
import { useParams, useNavigate } from '@/lib/router'
import { toast } from 'sonner'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type AssetClaim } from '@/lib/api/resources/assets'
import { formatStatusLabel } from '@/lib/format'

export function AssetClaimDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  
  const [claim, setClaim] = useState<AssetClaim | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    assetsApi.getClaim(id)
      .then(res => setClaim(res))
      .catch(err => {
        console.error(err)
        toast.error('加载领用申请失败')
        navigate('/assets/claims')
      })
      .finally(() => setLoading(false))
  }, [id, navigate])

  if (loading) return <div className="p-6">加载中...</div>
  if (!claim) return null

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader 
        title={`领用申请单: ${claim.no}`} 
        description={`状态: ${formatStatusLabel(claim.status)}`}
      />

      <div className="grid grid-cols-1 gap-6">
        <div className="rounded-md border bg-card p-6">
          <h3 className="text-lg font-medium mb-4">单据详情</h3>
          <div className="grid grid-cols-2 gap-y-4 text-sm">
            <div><span className="text-muted-foreground">申请人 ID:</span> {claim.requester_id}</div>
            <div><span className="text-muted-foreground">资产条码:</span> {claim.asset?.code || '-'}</div>
            <div><span className="text-muted-foreground">预计归还日期:</span> {claim.expected_return_date || '-'}</div>
            <div className="col-span-2">
              <span className="text-muted-foreground block mb-1">领用用途:</span>
              <p className="bg-muted/50 p-3 rounded-md">{claim.purpose || '-'}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

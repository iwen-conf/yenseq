import { useEffect, useState } from 'react'
import { useParams, useNavigate } from '@/lib/router'
import { toast } from 'sonner'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type AssetScrap } from '@/lib/api/resources/assets'
import { formatStatusLabel } from '@/lib/format'

export function AssetScrapDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  
  const [scrap, setScrap] = useState<AssetScrap | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    assetsApi.getScrap(id)
      .then(res => setScrap(res))
      .catch(err => {
        console.error(err)
        toast.error('加载报废单失败')
        navigate('/assets/scraps')
      })
      .finally(() => setLoading(false))
  }, [id, navigate])

  if (loading) return <div className="p-6">加载中...</div>
  if (!scrap) return null

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader 
        title={`报废单: ${scrap.no}`} 
        description={`状态: ${formatStatusLabel(scrap.status)}`}
      />

      <div className="grid grid-cols-1 gap-6">
        <div className="rounded-md border bg-card p-6">
          <h3 className="text-lg font-medium mb-4">单据详情</h3>
          <div className="grid grid-cols-2 gap-y-4 text-sm">
            <div><span className="text-muted-foreground">申请人 ID:</span> {scrap.requester_id}</div>
            <div><span className="text-muted-foreground">资产条码:</span> {scrap.asset?.code || '-'}</div>
            <div><span className="text-muted-foreground">残值预期:</span> {scrap.residual_value_cents ? `¥${(scrap.residual_value_cents/100).toFixed(2)}` : '-'}</div>
            <div className="col-span-2">
              <span className="text-muted-foreground block mb-1">报废原因:</span>
              <p className="bg-muted/50 p-3 rounded-md">{scrap.reason || '-'}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

import { useEffect, useState } from 'react'
import { useParams, useNavigate, Link } from '@/lib/router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type Asset, type AssetEvent } from '@/lib/api/resources/assets'
import { AssetStatusBadge } from '../../components/AssetStatusBadge'
import { AssetEventTimeline } from '../../components/AssetEventTimeline'
import { useAuthStore } from '@/lib/stores/auth-store'
import { 
  canSubmitClaim, 
  canReturnAsset, 
  canSubmitRepair, 
  canSubmitScrap,
  canEditAssetBaseInfo
} from '../../gating'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'

export function AssetRegistryDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const me = useAuthStore(s => s.me)
  
  const [asset, setAsset] = useState<Asset | null>(null)
  const [events, setEvents] = useState<AssetEvent[]>([])
  const [loading, setLoading] = useState(true)

  const loadData = () => {
    if (!id) return
    setLoading(true)
    assetsApi.getAsset(id)
      .then(res => {
        setAsset(res.asset)
        setEvents(res.events)
      })
      .catch(_err => {
        console.error(_err)
        toast.error('加载资产详情失败')
        navigate('/assets/registry')
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    loadData()
  }, [id])

  const handleReturn = async () => {
    if (!id) return
    try {
      await assetsApi.returnClaim(id) // Mock API call logic for return
      toast.success('归还成功')
      loadData()
    } catch {
      toast.error('归还失败')
    }
  }

  if (loading) return <div className="p-6">加载中...</div>
  if (!asset) return null

  const retired = asset.status === 'retired'

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader 
        title={`资产详情: ${asset.name}`} 
        description={`条码: ${asset.code}`}
      >
        <div className="flex gap-2">
          {canEditAssetBaseInfo(me) && (
             <Button variant="outline" disabled={retired}>编辑基础信息</Button>
          )}
          {canSubmitClaim(me, asset.status) && (
            <Button asChild disabled={retired}>
              <Link to={`/assets/claims/new?asset_id=${asset.id}`}>提交领用</Link>
            </Button>
          )}
          {canReturnAsset(me, asset.status, asset.holder?.user_id) && (
            <AlertDialog>
              <AlertDialogTrigger asChild>
                <Button variant="secondary" disabled={retired}>归还</Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>确认归还资产？</AlertDialogTitle>
                  <AlertDialogDescription>
                    归还后该资产状态将变更为「在库」。
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction onClick={handleReturn}>确认</AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          )}
          {canSubmitRepair(me, asset.status) && (
            <Button variant="outline" asChild disabled={retired}>
              <Link to={`/assets/repairs/new?asset_id=${asset.id}`}>提交维修</Link>
            </Button>
          )}
          {canSubmitScrap(me, asset.status) && (
            <Button variant="destructive" asChild disabled={retired}>
              <Link to={`/assets/scraps/new?asset_id=${asset.id}`}>提交报废</Link>
            </Button>
          )}
        </div>
      </PageHeader>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="md:col-span-2 space-y-6">
          <div className="rounded-md border bg-card p-6">
            <h3 className="text-lg font-medium mb-4">基础信息</h3>
            <div className="grid grid-cols-2 gap-y-4 text-sm">
              <div><span className="text-muted-foreground">状态:</span> <AssetStatusBadge status={asset.status} className="ml-2" /></div>
              <div><span className="text-muted-foreground">类目:</span> {asset.category?.path}</div>
              <div><span className="text-muted-foreground">当前持有人:</span> {asset.holder?.name || '-'}</div>
              <div><span className="text-muted-foreground">所在门店:</span> {asset.store?.name || '-'}</div>
              <div><span className="text-muted-foreground">采购日期:</span> {asset.purchase_date || '-'}</div>
              <div><span className="text-muted-foreground">采购成本:</span> {asset.purchase_cost_cents ? `¥${(asset.purchase_cost_cents / 100).toFixed(2)}` : '-'}</div>
              <div><span className="text-muted-foreground">维保到期:</span> {asset.warranty_until || '-'}</div>
            </div>
            {asset.remark && (
              <div className="mt-4 text-sm">
                <span className="text-muted-foreground block mb-1">备注:</span>
                <p>{asset.remark}</p>
              </div>
            )}
          </div>
        </div>
        <div>
          <div className="rounded-md border bg-card p-6">
            <h3 className="text-lg font-medium mb-4">流转记录</h3>
            <AssetEventTimeline events={events} />
          </div>
        </div>
      </div>
    </div>
  )
}

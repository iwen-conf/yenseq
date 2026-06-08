import { useEffect, useState } from 'react'
import { useParams, useNavigate } from '@/lib/router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type AssetRepair } from '@/lib/api/resources/assets'
import { formatStatusLabel } from '@/lib/format'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'

export function AssetRepairDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  
  const [repair, setRepair] = useState<AssetRepair | null>(null)
  const [loading, setLoading] = useState(true)
  const [actualCost, setActualCost] = useState('')
  const [completing, setCompleting] = useState(false)

  const loadData = () => {
    if (!id) return
    setLoading(true)
    assetsApi.getRepair(id)
      .then(res => setRepair(res))
      .catch(err => {
        console.error(err)
        toast.error('加载维修单失败')
        navigate('/assets/repairs')
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    loadData()
  }, [id, navigate])

  const handleComplete = async () => {
    if (!id) return
    setCompleting(true)
    try {
      const payload: { actual_cost_cents?: number } = {}
      if (actualCost) {
        payload.actual_cost_cents = Math.round(parseFloat(actualCost) * 100)
      }
      await assetsApi.completeRepair(id, payload)
      toast.success('维修已完成')
      loadData()
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '操作失败')
    } finally {
      setCompleting(false)
    }
  }

  if (loading) return <div className="p-6">加载中...</div>
  if (!repair) return null

  // Suppose approved status is "approved" or asset status is under repair.
  // The brief states POST /asset-repairs/:id/complete.
  // We'll show this button if status isn't completed/rejected. 
  // Let's assume the button is shown when status is 'approved' or 'in_progress'.
  const canComplete = ['approved', 'in_progress'].includes(repair.status)

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader 
        title={`维修单: ${repair.no}`} 
        description={`状态: ${formatStatusLabel(repair.status)}`}
      >
        <div className="flex gap-2">
          {canComplete && (
            <Dialog>
              <DialogTrigger asChild>
                <Button>完成维修</Button>
              </DialogTrigger>
              <DialogContent>
                <DialogHeader>
                  <DialogTitle>完成维修</DialogTitle>
                  <DialogDescription>
                    请输入实际维修费用以完成此维修单，关联资产将恢复至原状态。
                  </DialogDescription>
                </DialogHeader>
                <div className="space-y-4 py-4">
                  <div className="space-y-2">
                    <Label htmlFor="actual_cost">实际费用 (元)</Label>
                    <Input 
                      id="actual_cost" 
                      type="number" 
                      step="0.01" 
                      value={actualCost} 
                      onChange={(e) => setActualCost(e.target.value)} 
                    />
                  </div>
                </div>
                <DialogFooter>
                  <Button variant="outline" type="button">取消</Button>
                  <Button onClick={handleComplete} disabled={completing}>确认完成</Button>
                </DialogFooter>
              </DialogContent>
            </Dialog>
          )}
        </div>
      </PageHeader>

      <div className="grid grid-cols-1 gap-6">
        <div className="rounded-md border bg-card p-6">
          <h3 className="text-lg font-medium mb-4">单据详情</h3>
          <div className="grid grid-cols-2 gap-y-4 text-sm">
            <div><span className="text-muted-foreground">申请人 ID:</span> {repair.requester_id}</div>
            <div><span className="text-muted-foreground">资产条码:</span> {repair.asset?.code || '-'}</div>
            <div><span className="text-muted-foreground">建议维修商:</span> {repair.vendor || '-'}</div>
            <div><span className="text-muted-foreground">预计费用:</span> {repair.estimated_cost_cents ? `¥${(repair.estimated_cost_cents/100).toFixed(2)}` : '-'}</div>
            <div><span className="text-muted-foreground">实际费用:</span> {repair.actual_cost_cents ? `¥${(repair.actual_cost_cents/100).toFixed(2)}` : '-'}</div>
            <div className="col-span-2">
              <span className="text-muted-foreground block mb-1">故障描述:</span>
              <p className="bg-muted/50 p-3 rounded-md">{repair.problem || '-'}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

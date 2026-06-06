import React, { useState, useEffect } from 'react'
import { useNavigate, useSearchParams } from '@/lib/router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type Asset, type AssetRepair } from '@/lib/api/resources/assets'

export function AssetRepairDraftPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const initialAssetId = searchParams.get('asset_id') || ''
  
  const [loading, setLoading] = useState(false)
  const [assetId, setAssetId] = useState(initialAssetId)
  const [asset, setAsset] = useState<Asset | null>(null)
  
  const [formData, setFormData] = useState({
    problem: '',
    vendor: '',
    estimated_cost_cents: '',
  })

  useEffect(() => {
    if (assetId) {
      assetsApi.getAsset(assetId).then(res => setAsset(res.asset)).catch(console.error)
    }
  }, [assetId])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!assetId || !formData.problem) {
      toast.error('请填写必填项')
      return
    }

    setLoading(true)
    try {
      const payload: Partial<AssetRepair> = {
        asset_id: assetId,
        problem: formData.problem,
        vendor: formData.vendor,
      }
      if (formData.estimated_cost_cents) {
        payload.estimated_cost_cents = Math.round(parseFloat(formData.estimated_cost_cents) * 100)
      }
      const res = await assetsApi.createRepair(payload)
      toast.success('提交维修申请成功')
      navigate(`/assets/repairs/${res.id}`)
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '提交申请失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-6 p-6 max-w-2xl mx-auto">
      <PageHeader title="申请维修" description="发起固定资产维修申请" />

      <form onSubmit={handleSubmit} className="space-y-6">
        <div className="space-y-4">
          <div className="space-y-2">
            <Label>关联资产</Label>
            {asset ? (
              <div className="p-3 border rounded-md bg-muted/50 text-sm flex justify-between items-center">
                <span>{asset.name} ({asset.code})</span>
                {initialAssetId !== asset.id && (
                  <Button variant="ghost" size="sm" type="button" onClick={() => setAsset(null)}>重新选择</Button>
                )}
              </div>
            ) : (
              <Input 
                placeholder="输入资产ID进行关联" 
                value={assetId} 
                onChange={e => setAssetId(e.target.value)} 
              />
            )}
          </div>
          
          <div className="space-y-2">
            <Label htmlFor="problem">故障描述 <span className="text-red-500">*</span></Label>
            <Textarea 
              id="problem" 
              required
              rows={4}
              value={formData.problem} 
              onChange={e => setFormData(s => ({ ...s, problem: e.target.value }))} 
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="vendor">建议维修商</Label>
            <Input 
              id="vendor" 
              value={formData.vendor} 
              onChange={e => setFormData(s => ({ ...s, vendor: e.target.value }))} 
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="estimated_cost">预计费用 (元)</Label>
            <Input 
              id="estimated_cost" 
              type="number"
              step="0.01"
              value={formData.estimated_cost_cents} 
              onChange={e => setFormData(s => ({ ...s, estimated_cost_cents: e.target.value }))} 
            />
            <p className="text-xs text-muted-foreground mt-1">
              预计费用大于 1000 元将触发管理员审批。
            </p>
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <Button variant="outline" type="button" onClick={() => navigate(-1)}>取消</Button>
          <Button type="submit" disabled={loading || !assetId}>提交审批</Button>
        </div>
      </form>
    </div>
  )
}

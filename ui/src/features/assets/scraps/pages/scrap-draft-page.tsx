import React, { useState, useEffect } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type Asset, type AssetScrap } from '@/lib/api/resources/assets'

export function AssetScrapDraftPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const initialAssetId = searchParams.get('asset_id') || ''
  
  const [loading, setLoading] = useState(false)
  const [assetId, setAssetId] = useState(initialAssetId)
  const [asset, setAsset] = useState<Asset | null>(null)
  
  const [formData, setFormData] = useState({
    reason: '',
    residual_value_cents: '',
  })

  useEffect(() => {
    if (assetId) {
      assetsApi.getAsset(assetId).then(res => setAsset(res.asset)).catch(console.error)
    }
  }, [assetId])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!assetId || !formData.reason) {
      toast.error('请填写必填项')
      return
    }

    setLoading(true)
    try {
      const payload: Partial<AssetScrap> = {
        asset_id: assetId,
        reason: formData.reason,
      }
      if (formData.residual_value_cents) {
        payload.residual_value_cents = Math.round(parseFloat(formData.residual_value_cents) * 100)
      }
      const res = await assetsApi.createScrap(payload)
      toast.success('提交报废申请成功')
      navigate(`/assets/scraps/${res.id}`)
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '提交申请失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-6 p-6 max-w-2xl mx-auto">
      <PageHeader title="申请报废" description="发起固定资产报废申请" />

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
            <Label htmlFor="reason">报废原因 <span className="text-red-500">*</span></Label>
            <Textarea 
              id="reason" 
              required
              rows={4}
              value={formData.reason} 
              onChange={e => setFormData(s => ({ ...s, reason: e.target.value }))} 
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="residual_value">残值预期 (元)</Label>
            <Input 
              id="residual_value" 
              type="number"
              step="0.01"
              value={formData.residual_value_cents} 
              onChange={e => setFormData(s => ({ ...s, residual_value_cents: e.target.value }))} 
            />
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

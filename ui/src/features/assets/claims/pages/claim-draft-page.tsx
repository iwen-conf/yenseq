import React, { useState, useEffect } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { PageHeader } from '@/components/layout/page-header'
import { assetsApi, type Asset } from '@/lib/api/resources/assets'

export function AssetClaimDraftPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const initialAssetId = searchParams.get('asset_id') || ''
  
  const [loading, setLoading] = useState(false)
  const [assetId, setAssetId] = useState(initialAssetId)
  const [asset, setAsset] = useState<Asset | null>(null)
  
  const [formData, setFormData] = useState({
    expected_return_date: '',
    purpose: '',
  })

  useEffect(() => {
    if (assetId) {
      assetsApi.getAsset(assetId).then(res => setAsset(res.asset)).catch(console.error)
    }
  }, [assetId])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!assetId) {
      toast.error('请选择关联资产')
      return
    }

    setLoading(true)
    try {
      const res = await assetsApi.createClaim({
        asset_id: assetId,
        ...formData
      })
      toast.success('提交领用申请成功')
      navigate(`/assets/claims/${res.id}`)
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '提交申请失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-6 p-6 max-w-2xl mx-auto">
      <PageHeader title="申请领用" description="发起新的固定资产领用申请" />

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
            <Label htmlFor="expected_return_date">预计归还日期</Label>
            <Input 
              id="expected_return_date" 
              type="date"
              value={formData.expected_return_date} 
              onChange={e => setFormData(s => ({ ...s, expected_return_date: e.target.value }))} 
            />
          </div>
          
          <div className="space-y-2">
            <Label htmlFor="purpose">领用用途 <span className="text-red-500">*</span></Label>
            <Textarea 
              id="purpose" 
              required
              rows={4}
              value={formData.purpose} 
              onChange={e => setFormData(s => ({ ...s, purpose: e.target.value }))} 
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

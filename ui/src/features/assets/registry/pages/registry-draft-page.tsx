import React, { useState } from 'react'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { PageHeader } from '@/components/layout/page-header'
import { CategoryTreePicker } from '../../components/CategoryTreePicker'
import { assetsApi, type Asset } from '@/lib/api/resources/assets'

export function AssetRegistryDraftPage() {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [formData, setFormData] = useState({
    code: '',
    name: '',
    category_id: '',
    purchase_date: '',
    purchase_cost_cents: '',
    warranty_until: '',
    remark: '',
    spec_json: '',
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!formData.code || !formData.name || !formData.category_id) {
      toast.error('请填写必填项')
      return
    }

    setLoading(true)
    try {
      let specJsonParsed = undefined
      if (formData.spec_json) {
        try {
          specJsonParsed = JSON.parse(formData.spec_json)
        } catch {
          toast.error('规格参数 JSON 格式不正确')
          setLoading(false)
          return
        }
      }

      const payload: Partial<Asset> = {
        code: formData.code,
        name: formData.name,
        category_id: formData.category_id,
        remark: formData.remark,
      }
      if (formData.purchase_date) payload.purchase_date = formData.purchase_date
      if (formData.warranty_until) payload.warranty_until = formData.warranty_until
      if (formData.purchase_cost_cents) payload.purchase_cost_cents = Math.round(parseFloat(formData.purchase_cost_cents) * 100)
      if (specJsonParsed) payload.spec_json = specJsonParsed

      const res = await assetsApi.createAsset(payload)
      toast.success('登记资产成功')
      navigate(`/assets/registry/${res.id}`)
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '登记资产失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-6 p-6 max-w-3xl mx-auto">
      <PageHeader title="登记新资产" description="管理员注册入库新资产" />

      <form onSubmit={handleSubmit} className="space-y-6">
        <div className="grid grid-cols-2 gap-4">
          <div className="space-y-2">
            <Label htmlFor="code">资产条码 <span className="text-red-500">*</span></Label>
            <Input 
              id="code" 
              required
              value={formData.code} 
              onChange={e => setFormData(s => ({ ...s, code: e.target.value }))} 
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="name">资产名称 <span className="text-red-500">*</span></Label>
            <Input 
              id="name" 
              required
              value={formData.name} 
              onChange={e => setFormData(s => ({ ...s, name: e.target.value }))} 
            />
          </div>
          <div className="space-y-2">
            <Label>资产类目 <span className="text-red-500">*</span></Label>
            <CategoryTreePicker 
              value={formData.category_id}
              onChange={v => setFormData(s => ({ ...s, category_id: v }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="purchase_date">采购日期</Label>
            <Input 
              id="purchase_date" 
              type="date"
              value={formData.purchase_date} 
              onChange={e => setFormData(s => ({ ...s, purchase_date: e.target.value }))} 
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="purchase_cost">采购成本 (元)</Label>
            <Input 
              id="purchase_cost" 
              type="number"
              step="0.01"
              value={formData.purchase_cost_cents} 
              onChange={e => setFormData(s => ({ ...s, purchase_cost_cents: e.target.value }))} 
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="warranty_until">维保到期日</Label>
            <Input 
              id="warranty_until" 
              type="date"
              value={formData.warranty_until} 
              onChange={e => setFormData(s => ({ ...s, warranty_until: e.target.value }))} 
            />
          </div>
        </div>

        <div className="space-y-2">
          <Label htmlFor="spec_json">规格参数 (JSON)</Label>
          <Textarea 
            id="spec_json" 
            placeholder='{"brand": "Dell", "cpu": "i7"}'
            value={formData.spec_json} 
            onChange={e => setFormData(s => ({ ...s, spec_json: e.target.value }))} 
            className="font-mono text-sm"
            rows={4}
          />
        </div>

        <div className="space-y-2">
          <Label htmlFor="remark">备注</Label>
          <Textarea 
            id="remark" 
            value={formData.remark} 
            onChange={e => setFormData(s => ({ ...s, remark: e.target.value }))} 
            rows={3}
          />
        </div>

        <div className="flex justify-end gap-2">
          <Button variant="outline" type="button" onClick={() => navigate(-1)}>取消</Button>
          <Button type="submit" disabled={loading}>提交登记</Button>
        </div>
      </form>
    </div>
  )
}
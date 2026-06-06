import { useMemo, useState } from 'react'
import { ArrowLeftIcon, PlusIcon, SaveIcon, Trash2Icon } from 'lucide-react'
import { useNavigate } from '@/lib/router'
import { toast } from 'sonner'

import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { BarcodeScanButton } from '@/components/shared/BarcodeScanButton'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/ui/alert-dialog'
import { useDraftAutoSave } from '@/lib/hooks/use-draft-autosave'
import { useCreateAdHocPurchase } from '@/lib/queries/supply-chain'
import { useProductsQuery } from '@/lib/queries/master-data'
import { getErrorMessage } from '@/lib/api/envelope'
import type { AdHocPurchaseCreateParam, DocumentLineParam } from '@/lib/api/resources/supply-chain'

const INITIAL_DATA: AdHocPurchaseCreateParam = {
  kind: 'purchase',
  store_id: '',
  reason: '',
  remark: '',
  items: [],
}

export function AdHocPurchaseDraftPage() {
  const navigate = useNavigate()
  const { data, setData, hasDraft, clearDraft, discardDraftAndReset } = useDraftAutoSave('ad_hoc_purchase', 'new', INITIAL_DATA)
  const [showDraftPrompt, setShowDraftPrompt] = useState(hasDraft)
  const [showConfirm, setShowConfirm] = useState(false)
  const mutation = useCreateAdHocPurchase()
  const products = useProductsQuery({ limit: 200 })

  const totalQuantity = useMemo(
    () => data.items.reduce((sum, item) => sum + (Number(item.quantity) || 0), 0),
    [data.items],
  )
  const totalAmount = useMemo(
    () => data.items.reduce((sum, item) => sum + (Number(item.quantity) || 0) * (item.unit_price_cents || 0), 0),
    [data.items],
  )

  const handleAddItem = () => {
    setData({ ...data, items: [...data.items, { product_id: '', quantity: 1, remark: '' }] })
  }

  const handleItemChange = (index: number, field: keyof DocumentLineParam, value: string | number | undefined) => {
    const nextItems = [...data.items]
    nextItems[index] = { ...nextItems[index], [field]: value } as DocumentLineParam
    setData({ ...data, items: nextItems })
  }

  const handleRemoveItem = (index: number) => {
    const nextItems = [...data.items]
    nextItems.splice(index, 1)
    setData({ ...data, items: nextItems })
  }

  const handleSubmit = () => {
    if (!data.store_id.trim() || !data.reason.trim() || data.items.length === 0) {
      toast.error('请填写门店、事由，并至少添加一个商品')
      return
    }
    if (data.items.some(item => !item.product_id.trim() || (item.quantity || 0) <= 0)) {
      toast.error('请补全商品 ID，并确保数量大于 0')
      return
    }
    setShowConfirm(true)
  }

  const handleConfirmSubmit = () => {
    mutation.mutate(data, {
      onSuccess: (res) => {
        toast.success(data.kind === 'purchase' ? '临时采购提交成功' : '物品登记提交成功')
        clearDraft()
        navigate(`/supply-chain/ad-hoc-purchases/${res.id}`, { replace: true })
      },
      onError: (err) => {
        toast.error(getErrorMessage(err, '提交失败'))
        setShowConfirm(false)
      },
    })
  }

  return (
    <div className="flex h-full flex-col">
      <PageHeader
        title={
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate('/supply-chain/ad-hoc-purchases')}>
              <ArrowLeftIcon className="size-4" />
            </Button>
            新建临时采购 / 物品登记
          </div>
        }
        actions={
          <Button onClick={handleSubmit} disabled={mutation.isPending}>
            <SaveIcon className="mr-2 size-4" />
            提交单据
          </Button>
        }
      />
      <div className="flex-1 space-y-6 overflow-auto p-4 md:p-6">
        <section className="space-y-4 rounded-xl border bg-card p-5 shadow-sm">
          <div className="space-y-3">
            <Label>单据类型</Label>
            <div className="grid gap-3 md:grid-cols-2">
              <button
                type="button"
                className={`rounded-lg border p-4 text-left ${data.kind === 'purchase' ? 'border-brand-500 bg-brand-50' : 'border-border'}`}
                onClick={() => setData({ ...data, kind: 'purchase' })}
              >
                <div className="font-medium">临时采购</div>
                <div className="mt-1 text-sm text-muted-foreground">终审后生成入库，增加库存。</div>
              </button>
              <button
                type="button"
                className={`rounded-lg border p-4 text-left ${data.kind === 'registration' ? 'border-brand-500 bg-brand-50' : 'border-border'}`}
                onClick={() => setData({ ...data, kind: 'registration' })}
              >
                <div className="font-medium">物品登记</div>
                <div className="mt-1 text-sm text-muted-foreground">仅登记留痕，不影响库存。</div>
              </button>
            </div>
          </div>
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            <div className="space-y-2">
              <Label>门店 ID</Label>
              <Input
                value={data.store_id}
                onChange={(event) => setData({ ...data, store_id: event.target.value })}
                placeholder="例如: store_a"
              />
            </div>
            <div className="space-y-2 lg:col-span-2">
              <Label>事由</Label>
              <Input
                value={data.reason}
                onChange={(event) => setData({ ...data, reason: event.target.value })}
                placeholder="请填写申请原因"
              />
            </div>
            <div className="space-y-2 lg:col-span-3">
              <Label>备注</Label>
              <Input
                value={data.remark}
                onChange={(event) => setData({ ...data, remark: event.target.value })}
                placeholder="选填备注..."
              />
            </div>
          </div>
        </section>

        <section className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-lg font-medium">商品明细</h3>
            <Button variant="outline" size="sm" onClick={handleAddItem}>
              <PlusIcon className="mr-2 size-4" />
              添加商品
            </Button>
          </div>

          <div className="space-y-3">
            {data.items.map((item, index) => (
              <div key={index} className="flex flex-col items-start gap-3 rounded-lg border bg-muted/20 p-3 sm:flex-row sm:items-end">
                <div className="w-full flex-1 space-y-1">
                  <Label className="text-xs">商品 ID</Label>
                  <div className="flex gap-2">
                    <Input
                      list="ad-hoc-product-options"
                      value={item.product_id}
                      onChange={(event) => handleItemChange(index, 'product_id', event.target.value)}
                      placeholder="product_id"
                      className="flex-1"
                    />
                    <BarcodeScanButton
                      onScan={(code) => handleItemChange(index, 'product_id', code)}
                      buttonLabel=""
                      className="shrink-0"
                    />
                  </div>
                </div>
                <div className="w-full space-y-1 sm:w-32">
                  <Label className="text-xs">数量</Label>
                  <Input
                    type="number"
                    min={1}
                    step={1}
                    value={item.quantity}
                    onChange={(event) => handleItemChange(index, 'quantity', parseFloat(event.target.value) || 0)}
                    placeholder="输入数量"
                  />
                </div>
                <div className="w-full space-y-1 sm:w-36">
                  <Label className="text-xs">单价 (分)</Label>
                  <Input
                    type="number"
                    min={0}
                    value={item.unit_price_cents ?? ''}
                    onChange={(event) => {
                      const value = parseInt(event.target.value, 10)
                      handleItemChange(index, 'unit_price_cents', Number.isNaN(value) ? undefined : value)
                    }}
                    placeholder={data.kind === 'registration' ? '可留空' : '选填'}
                  />
                </div>
                <div className="w-full flex-1 space-y-1">
                  <Label className="text-xs">备注</Label>
                  <Input
                    value={item.remark}
                    onChange={(event) => handleItemChange(index, 'remark', event.target.value)}
                  />
                </div>
                <Button variant="ghost" size="icon" className="mt-5 shrink-0 text-danger-500" onClick={() => handleRemoveItem(index)}>
                  <Trash2Icon className="size-4" />
                </Button>
              </div>
            ))}
            {data.items.length === 0 && (
              <div className="rounded-lg border border-dashed py-8 text-center text-sm text-muted-foreground">
                尚未添加商品，点击右上角添加。
              </div>
            )}
          </div>
          <datalist id="ad-hoc-product-options">
            {(products.data ?? []).map(product => (
              <option key={product.id} value={product.id}>{product.name}</option>
            ))}
          </datalist>
        </section>
      </div>

      <AlertDialog open={showDraftPrompt} onOpenChange={setShowDraftPrompt}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>继续编辑草稿？</AlertDialogTitle>
            <AlertDialogDescription>检测到您上次有未提交的草稿内容，是否继续编辑？</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel onClick={discardDraftAndReset}>丢弃草稿</AlertDialogCancel>
            <AlertDialogAction onClick={() => setShowDraftPrompt(false)}>继续编辑</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <Dialog open={showConfirm} onOpenChange={setShowConfirm}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>提交确认</DialogTitle>
            <DialogDescription>请核对以下单据信息。</DialogDescription>
          </DialogHeader>
          <div className="space-y-3 py-3 text-sm">
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">单据类型</span>
              <span className="font-medium">{data.kind === 'purchase' ? '临时采购' : '物品登记'}</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">门店</span>
              <span className="font-medium">{data.store_id}</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">商品种类</span>
              <span className="font-medium">{data.items.length} 种</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">总数量</span>
              <span className="font-medium">{totalQuantity}</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">总金额</span>
              <span className="font-medium">¥ {(totalAmount / 100).toFixed(2)}</span>
            </div>
            <div className="rounded-lg bg-muted/40 p-3 text-muted-foreground">
              {data.kind === 'purchase'
                ? '临时采购会在终审通过后生成入库并增加库存。'
                : '物品登记仅做记录留痕，不会影响库存。'}
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowConfirm(false)}>取消</Button>
            <Button onClick={handleConfirmSubmit} disabled={mutation.isPending}>确认提交</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

import { useState } from 'react'
import { useNavigate } from '@/lib/router'
import { PlusIcon, SaveIcon, Trash2Icon } from 'lucide-react'
import { toast } from 'sonner'

import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/ui/alert-dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useProductsQuery } from '@/lib/queries/master-data'
import { useUserScope } from '@/features/dashboard/hooks/use-bi'
import { useDraftAutoSave } from '@/lib/hooks/use-draft-autosave'
import { useCreateStoreTransfer } from '@/lib/queries/supply-chain'
import type { StoreTransferCreateParam, DocumentLineParam } from '@/lib/api/resources/supply-chain'
import { getErrorMessage } from '@/lib/api/envelope'

const INITIAL_DATA: StoreTransferCreateParam = {
  from_store_id: '',
  to_store_id: '',
  remark: '',
  items: []
}

export function StoreTransferDraftPage() {
  const navigate = useNavigate()
  const { data, setData, hasDraft, clearDraft, discardDraftAndReset } = useDraftAutoSave('store_transfer', 'new', INITIAL_DATA)
  
  const [showDraftPrompt, setShowDraftPrompt] = useState(hasDraft)
  const [showConfirm, setShowConfirm] = useState(false)
  const mutation = useCreateStoreTransfer()
  const scopeQuery = useUserScope()
  const productsQuery = useProductsQuery({ limit: 300 })
  const stores = scopeQuery.data?.stores ?? []
  const products = productsQuery.data ?? []
  const storeNameById = new Map(stores.map((store) => [store.id, store.name || store.id]))

  const handleAddItem = () => {
    setData({ ...data, items: [...data.items, { product_id: '', quantity: 1, remark: '' }] })
  }

  const handleItemChange = (index: number, field: keyof DocumentLineParam, value: string | number) => {
    const newItems = [...data.items]
    newItems[index] = { ...newItems[index], [field]: value } as DocumentLineParam
    setData({ ...data, items: newItems })
  }

  const handleProductChange = (index: number, productId: string) => {
    const product = products.find((item) => item.id === productId)
    const newItems = [...data.items]
    const current = newItems[index]
    if (!current) return
    newItems[index] = {
      ...current,
      product_id: productId,
      ...(product?.default_purchase_price_cents
        ? { unit_price_cents: product.default_purchase_price_cents }
        : current.unit_price_cents !== undefined
          ? { unit_price_cents: current.unit_price_cents }
          : {}),
    }
    setData({ ...data, items: newItems })
  }

  const handleRemoveItem = (index: number) => {
    const newItems = [...data.items]
    newItems.splice(index, 1)
    setData({ ...data, items: newItems })
  }

  const handleSubmit = () => {
    if (!data.from_store_id.trim() || !data.to_store_id.trim() || data.items.length === 0) {
      toast.error('请填写调出/调入门店并添加至少一个商品')
      return
    }
    setShowConfirm(true)
  }

  const handleConfirmSubmit = () => {
    mutation.mutate(data, {
      onSuccess: (res) => {
        toast.success('调货单提交成功')
        clearDraft()
        navigate(`/supply-chain/store-transfers/${res.id}`, { replace: true })
      },
      onError: (err) => {
        toast.error(getErrorMessage(err, '提交失败'))
        setShowConfirm(false)
      }
    })
  }

  return (
    <div className="flex h-full flex-col">
      <PageHeader 
        title="新建调货单" 
        
        actions={
          <Button onClick={handleSubmit} disabled={mutation.isPending}>
            <SaveIcon className="mr-2 size-4" />
            提交单据
          </Button>
        }
      />
      <div className="flex-1 overflow-auto p-4 md:p-6 space-y-6">
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          <div className="space-y-2">
            <Label>调出门店</Label>
            <Select
              value={data.from_store_id}
              onValueChange={(value) => setData({ ...data, from_store_id: value })}
              disabled={scopeQuery.isLoading || stores.length === 0}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder="选择调出门店" />
              </SelectTrigger>
              <SelectContent>
                {stores.map((store) => (
                  <SelectItem key={store.id} value={store.id}>
                    {store.name || store.id}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2">
            <Label>调入门店</Label>
            <Select
              value={data.to_store_id}
              onValueChange={(value) => setData({ ...data, to_store_id: value })}
              disabled={scopeQuery.isLoading || stores.length === 0}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder="选择调入门店" />
              </SelectTrigger>
              <SelectContent>
                {stores.map((store) => (
                  <SelectItem key={store.id} value={store.id}>
                    {store.name || store.id}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-2 lg:col-span-3">
            <Label>备注</Label>
            <Input 
              value={data.remark} 
              onChange={(e) => setData({ ...data, remark: e.target.value })} 
              placeholder="选填备注..."
            />
          </div>
        </div>

        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="font-medium text-lg">商品明细</h3>
            <Button variant="outline" size="sm" onClick={handleAddItem}>
              <PlusIcon className="mr-2 size-4" />
              添加商品
            </Button>
          </div>
          
          <div className="space-y-3">
            {data.items.map((item, index) => (
              <div key={index} className="flex flex-col sm:flex-row gap-3 items-start sm:items-end border p-3 rounded-lg bg-muted/20">
                <div className="space-y-1 flex-1 w-full">
                  <Label className="text-xs">商品</Label>
                  <Select value={item.product_id} onValueChange={(value) => handleProductChange(index, value)}>
                    <SelectTrigger className="w-full">
                      <SelectValue placeholder="选择商品" />
                    </SelectTrigger>
                    <SelectContent>
                      {products.map((product) => (
                        <SelectItem key={product.id} value={product.id}>
                          {product.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1 w-full sm:w-32">
                  <Label className="text-xs">数量</Label>
                  <Input 
                    type="number" 
                    min={0}
                    step={1}
                    value={item.quantity} 
                    onChange={(e) => handleItemChange(index, 'quantity', parseFloat(e.target.value) || 0)} 
                    placeholder="输入数量"
                  />
                </div>
                <div className="space-y-1 w-full sm:w-32">
                  <Label className="text-xs">单价 (分) (选填)</Label>
                  <Input 
                    type="number" 
                    value={item.unit_price_cents ?? ''} 
                    onChange={(e) => {
                      const val = parseInt(e.target.value, 10)
                      handleItemChange(index, 'unit_price_cents', isNaN(val) ? undefined! : val)
                    }} 
                    placeholder="选填"
                  />
                </div>
                <div className="space-y-1 flex-1 w-full">
                  <Label className="text-xs">备注</Label>
                  <Input 
                    value={item.remark} 
                    onChange={(e) => handleItemChange(index, 'remark', e.target.value)} 
                  />
                </div>
                <Button variant="ghost" size="icon" className="text-danger-500 mt-5 shrink-0" onClick={() => handleRemoveItem(index)}>
                  <Trash2Icon className="size-4" />
                </Button>
              </div>
            ))}
            {data.items.length === 0 && (
              <div className="text-center text-sm text-muted-foreground py-8 border border-dashed rounded-lg">
                尚未添加商品，点击右上角添加。
              </div>
            )}
          </div>
        </div>
      </div>

      <AlertDialog open={showDraftPrompt} onOpenChange={setShowDraftPrompt}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>继续编辑草稿？</AlertDialogTitle>
            <AlertDialogDescription>
              检测到您上次有未提交的草稿内容，是否继续编辑？
            </AlertDialogDescription>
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
            <DialogDescription>
              请核对以下单据信息
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3 py-3 text-sm">
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">调出门店:</span>
              <span className="font-medium">{storeNameById.get(data.from_store_id) ?? data.from_store_id}</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">调入门店:</span>
              <span className="font-medium">{storeNameById.get(data.to_store_id) ?? data.to_store_id}</span>
            </div>
            <div className="flex justify-between border-b pb-2">
              <span className="text-muted-foreground">商品种类:</span>
              <span className="font-medium">{data.items.length} 种</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">总数量:</span>
              <span className="font-medium">{data.items.reduce((acc, curr) => acc + (curr.quantity || 0), 0)}</span>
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

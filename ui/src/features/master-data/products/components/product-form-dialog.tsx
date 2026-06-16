import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircleIcon, Loader2Icon } from 'lucide-react'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'

import { AmountInput } from '@/components/forms/amount-input'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { getErrorMessage } from '@/lib/api/envelope'
import { useProductSaveMutation } from '@/lib/queries/master-data'
import type { Product } from '@/types/api'

import {
  PRODUCT_FORM_DEFAULTS,
  productFormSchema,
  type ProductFormValues,
} from '../schemas/product-schema'

interface ProductFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  /** 传入则为编辑，未传则为新建 */
  product?: Product | null
  onSaved?: (product: Product) => void
}

function productToValues(product: Product): ProductFormValues {
  return {
    name: product.name,
    sku_code: product.sku_code ?? '',
    barcode: product.barcode ?? '',
    category_name: product.category_name ?? '',
    unit_name: product.unit_name ?? '',
    default_purchase_price_cents: product.default_purchase_price_cents,
    default_sale_price_cents: product.default_sale_price_cents,
    default_tax_rate_bps: product.default_tax_rate_bps,
    tax_mode: product.tax_mode === 'INCLUSIVE' ? 'INCLUSIVE' : 'EXCLUSIVE',
    low_stock_threshold: product.low_stock_threshold,
    status: product.status === 'inactive' ? 'inactive' : 'active',
  }
}

export function ProductFormDialog({ open, onOpenChange, product, onSaved }: ProductFormDialogProps) {
  const isEdit = Boolean(product)
  const form = useForm<ProductFormValues>({
    resolver: zodResolver(productFormSchema),
    defaultValues: product ? productToValues(product) : PRODUCT_FORM_DEFAULTS,
  })
  const save = useProductSaveMutation()
  const { reset: resetForm } = form
  const { reset: resetSaveState } = save

  useEffect(() => {
    if (!open) return
    resetForm(product ? productToValues(product) : PRODUCT_FORM_DEFAULTS)
    resetSaveState()
  }, [open, product, resetForm, resetSaveState])

  const onSubmit = form.handleSubmit(async (values) => {
    try {
      const payload = {
        ...values,
        sku_code: values.sku_code ?? '',
        barcode: values.barcode ?? '',
        category_name: values.category_name ?? '',
        unit_name: values.unit_name ?? '',
      }
      const saved = await save.mutateAsync(product?.id ? { id: product.id, payload } : { payload })
      toast.success(isEdit ? '商品已更新' : '商品已创建')
      onSaved?.(saved)
      onOpenChange(false)
    } catch {
      /* banner 中已展示 */
    }
  })

  const serverError =
    save.isError && !save.isPending ? getErrorMessage(save.error, '保存失败，请稍后重试') : null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle>{isEdit ? '编辑商品' : '新建商品'}</DialogTitle>
          <DialogDescription>
            商品名称必填且唯一。默认进/售价以分（cents）保存，前端输入元后自动换算。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form noValidate onSubmit={onSubmit} className="space-y-4">
            {serverError ? (
              <div
                role="alert"
                className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-2 text-sm text-destructive"
              >
                <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
                <span>{serverError}</span>
              </div>
            ) : null}

            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>商品名称</FormLabel>
                    <FormControl>
                      <Input autoFocus placeholder="必填，唯一" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="sku_code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>SKU 编码</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="barcode"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>条码</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="category_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>分类</FormLabel>
                    <FormControl>
                      <Input placeholder="例如 饮料 / 五金" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="unit_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>单位</FormLabel>
                    <FormControl>
                      <Input placeholder="例如 件 / 箱" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="default_purchase_price_cents"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>默认进价（元）</FormLabel>
                    <FormControl>
                      <AmountInput
                        value={field.value}
                        onChange={(cents) => field.onChange(cents ?? 0)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="default_sale_price_cents"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>默认售价（元）</FormLabel>
                    <FormControl>
                      <AmountInput
                        value={field.value}
                        onChange={(cents) => field.onChange(cents ?? 0)}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="default_tax_rate_bps"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>税率（%）</FormLabel>
                    <FormControl>
                      <Input
                        inputMode="decimal"
                        value={field.value === 0 ? '0' : (field.value / 100).toFixed(2)}
                        onChange={(event) => {
                          const raw = event.target.value.trim()
                          if (raw === '') {
                            field.onChange(0)
                            return
                          }
                          const num = Number(raw)
                          if (!Number.isFinite(num)) return
                          field.onChange(Math.max(0, Math.min(10000, Math.round(num * 100))))
                        }}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="tax_mode"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>税额口径</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="EXCLUSIVE">单价不含税</SelectItem>
                        <SelectItem value="INCLUSIVE">单价含税</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="low_stock_threshold"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>低库存阈值</FormLabel>
                    <FormControl>
                      <Input
                        inputMode="numeric"
                        value={String(field.value ?? 0)}
                        onChange={(event) => {
                          const raw = event.target.value.trim()
                          if (raw === '') {
                            field.onChange(0)
                            return
                          }
                          const num = Number(raw)
                          if (!Number.isFinite(num)) return
                          field.onChange(Math.max(0, Math.round(num)))
                        }}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>状态</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="active">启用</SelectItem>
                        <SelectItem value="inactive">停用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <DialogFooter className="gap-2">
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button type="submit" disabled={save.isPending}>
                {save.isPending ? (
                  <span className="inline-flex items-center gap-1">
                    <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                    保存中
                  </span>
                ) : isEdit ? (
                  '保存'
                ) : (
                  '创建'
                )}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}

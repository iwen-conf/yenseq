# 10 · 表单与校验

## 1. 技术栈

- **React Hook Form 7** 管理字段状态
- **Zod 3** 定义 schema 并推导 TS 类型
- **`@hookform/resolvers/zod`** 桥接
- **shadcn 的 `<Form>` 系列组件**（`FormField`、`FormItem`、`FormLabel`、`FormControl`、`FormDescription`、`FormMessage`）负责无障碍绑定

## 2. Schema 组织

- 跨表单共享原子 schema 放 `@/lib/schemas/common.ts`
- 单据表单 schema 放 `@/features/<domain>/schemas/*.ts`（就近原则）
- 所有 schema **以表单字段形状为准**，再在 mutation 前用 mapper 转成后端 payload

### 2.1 `common.ts`

```ts
import { z } from 'zod'

export const nonNegInt = z.coerce.number().int().min(0, '不能小于 0')
export const positiveInt = z.coerce.number().int().min(1, '数量至少是 1')

// 用户输入的人民币金额，前端以"元"（字符串）为介质，提交时转 cents
export const cnyAmount = z
  .string()
  .trim()
  .regex(/^\d+(\.\d{1,2})?$/, '金额最多保留 2 位小数')
  .transform((v) => Math.round(Number(v) * 100))

export const optionalRemark = z.string().max(200, '备注最多 200 个字').optional()

export const dateISO = z
  .string()
  .refine((v) => !Number.isNaN(Date.parse(v)), '时间格式不正确')

export const email = z.string().trim().email('邮箱格式不正确')
export const phone = z.string().trim().regex(/^\d{6,20}$/, '电话号码只能是 6–20 位数字').optional()

export const productName = z.string().trim().min(1, '请选择或输入商品')
export const supplierName = z.string().trim().min(1, '请选择或输入供应商')
export const customerName = z.string().trim().min(1, '请选择或输入客户')
```

### 2.2 采购入库 schema

```ts
// src/features/purchase-inbound/schemas/create.ts
import { z } from 'zod'
import { customerName, optionalRemark, positiveInt, cnyAmount, supplierName, dateISO } from '@/lib/schemas/common'

export const purchaseInboundLineSchema = z.object({
  product_name: z.string().trim().min(1, '请选择或输入商品'),
  qty: positiveInt,
  unit_price_cents: cnyAmount,
})

export const purchaseInboundCreateSchema = z.object({
  supplier_name: supplierName,
  occurred_at: dateISO,
  remark: optionalRemark,
  lines: z
    .array(purchaseInboundLineSchema)
    .min(1, '至少要有一行商品'),
})

export type PurchaseInboundCreateForm = z.input<typeof purchaseInboundCreateSchema>
export type PurchaseInboundCreatePayload = z.output<typeof purchaseInboundCreateSchema>
```

> 注意 `z.input` 与 `z.output` 的区分：表单控件消费 `input`（字符串金额），mutation 消费 `output`（已经是 `unit_price_cents: number`）。

## 3. 表单组件模板

```tsx
// src/features/purchase-inbound/components/create-form.tsx
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Form, FormField, FormItem, FormLabel, FormControl, FormMessage, FormDescription } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { SupplierCombobox } from '@/components/forms/party-combobox'
import { LineItemsEditor } from '@/components/forms/line-items-editor'
import { AmountInput } from '@/components/forms/amount-input'
import { purchaseInboundCreateSchema, PurchaseInboundCreateForm } from '../schemas/create'
import { useCreatePurchaseInbound } from '../hooks/use-create'

export function PurchaseInboundCreateForm() {
  const createMutation = useCreatePurchaseInbound()

  const form = useForm<PurchaseInboundCreateForm>({
    resolver: zodResolver(purchaseInboundCreateSchema),
    mode: 'onBlur',
    defaultValues: {
      supplier_name: '',
      occurred_at: new Date().toISOString(),
      remark: '',
      lines: [{ product_name: '', qty: 1, unit_price_cents: '' }],
    },
  })

  const onSubmit = form.handleSubmit(async (values) => {
    await createMutation.mutateAsync(purchaseInboundCreateSchema.parse(values))
  })

  return (
    <Form {...form}>
      <form onSubmit={onSubmit} className="space-y-6">
        <FormField
          control={form.control}
          name="supplier_name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>供应商 <span className="text-danger-500">*</span></FormLabel>
              <FormControl>
                <SupplierCombobox {...field} />
              </FormControl>
              <FormDescription>没有就直接输入名字，我会帮你新建档案。</FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        <LineItemsEditor control={form.control} name="lines" />

        <FormField
          control={form.control}
          name="remark"
          render={({ field }) => (
            <FormItem>
              <FormLabel>备注</FormLabel>
              <FormControl><Input placeholder="例如：首次合作 / 尾款下周结" {...field} /></FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <div className="flex justify-end gap-3">
          <Button variant="outline" type="button" onClick={() => form.reset()}>清空</Button>
          <Button type="submit" disabled={createMutation.isPending}>
            {createMutation.isPending ? '保存中…' : '保存草稿'}
          </Button>
        </div>
      </form>
    </Form>
  )
}
```

## 4. 通用表单控件（`src/components/forms/`）

| 控件 | 作用 | 关键点 |
|------|------|--------|
| `AmountInput` | 人民币金额输入 | 内部 text，失焦格式化 `¥ 1,234.56`；提交值暴露 cents |
| `DatePickerField` | 日期选择 | 与 RHF 结合；默认今天；支持快捷"今天/昨天/前天" |
| `ProductCombobox` | 商品选择 / 新建 | `cmdk`；前端缓存 `listProducts`；未命中显示"新建 '可乐'" |
| `PartyCombobox` | 客户/供应商选择 / 新建 | 同上；区分 `type=customer/supplier` |
| `WarehouseSelect` | 仓库选择 | MVP 单仓自动选中、禁用；未来多仓启用 |
| `LineItemsEditor` | 单据明细行编辑 | 基于 `useFieldArray`；每行有"复制"、"删除"按钮；合计实时计算 |
| `QuantityInput` | 数量输入 | 只允许正整数；加减按钮、回车确认 |
| `RemarkTextarea` | 备注 | `maxLength=200`，字数可见 |

### 4.1 `useFieldArray` 示例

```tsx
export function LineItemsEditor({ control, name }) {
  const { fields, append, remove } = useFieldArray({ control, name })

  return (
    <div className="rounded-lg border">
      <header className="grid grid-cols-[1fr_100px_140px_60px] gap-2 px-4 py-2 text-sm font-medium">
        <div>商品</div><div>数量</div><div>单价</div><div></div>
      </header>
      {fields.map((f, i) => (
        <div key={f.id} className="grid grid-cols-[1fr_100px_140px_60px] gap-2 px-4 py-2 border-t">
          <FormField control={control} name={`${name}.${i}.product_name`} render={({ field }) =>
            <ProductCombobox {...field} />} />
          <FormField control={control} name={`${name}.${i}.qty`} render={({ field }) =>
            <QuantityInput {...field} />} />
          <FormField control={control} name={`${name}.${i}.unit_price_cents`} render={({ field }) =>
            <AmountInput {...field} />} />
          <Button variant="ghost" onClick={() => remove(i)}>删除</Button>
        </div>
      ))}
      <footer className="p-3">
        <Button type="button" variant="outline" onClick={() => append({ product_name: '', qty: 1, unit_price_cents: '' })}>
          + 添加一行
        </Button>
      </footer>
    </div>
  )
}
```

## 5. Combobox + "新建"

关键是"搜不到就允许创建，不让用户反复跳档案页":

```
[可乐          ]       ← 用户在 combobox 里输入
 └ 可乐 330ml            ← 已有命中
 └ 可乐 500ml
 ┈┈┈┈┈┈┈┈┈┈┈┈┈┈
 └ ＋ 新建商品「可乐」   ← 回车确认 → 调用 createProduct 后再选中
```

实现细节：
- 输入防抖 300ms 调 `listProducts(keyword)`
- 回车选中首项；`Alt+Enter` 走"新建"
- 新建时弹出一个小 Dialog 让用户补充最低字段（sku_code 可空，后端生成），保存后 mutation 成功 → 自动选中 → 更新父字段

## 6. 提交与反馈

- **保存草稿**：调 `createPurchaseInbound` → 得到详情 → `navigate('/documents/purchase-inbounds/:id')` → toast "已保存草稿"。
- **直接提交**：保存草稿成功后连续 `submitPurchaseInbound` → toast "已提交，等待审核"。
- **审核落账**：AlertDialog 二次确认（参考 [09](./09-ux-non-technical.md) §2）。
- **禁止连点**：按钮 `disabled={mutation.isPending}`；防重：幂等 key 由 axios 层注入。

## 7. 服务端错误定位

```ts
mutation.mutateAsync(values).catch((err) => {
  const details: Array<{ field: string; reason: string }> | undefined =
    err?.response?.data?.error?.details
  details?.forEach((d) => form.setError(d.field as any, { message: d.reason }))
  toast.error(getErrorMessage(err))
})
```

## 8. 金额与数量测试

单测必须覆盖：

- `cnyAmount` schema 对 `"12"` / `"12.3"` / `"12.34"` / `"12.345"` / `"-1"` / `"abc"` 的行为
- `AmountInput` 格式化往返：输入 `1234.5` → 展示 `¥ 1,234.50` → `form.getValues` 仍 `cents=123450`

## 9. 可测性

- 所有表单字段有 `data-testid` 形如 `form.<section>.<field>`。
- 所有关键按钮有 `data-testid` 形如 `btn.<intent>`（如 `btn.purchase-inbound.submit`）。
- E2E 通过 testid 稳定定位，不依赖文案变更。

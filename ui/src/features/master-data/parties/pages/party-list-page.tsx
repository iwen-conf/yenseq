import { CheckIcon, PencilIcon, PlusIcon, RefreshCwIcon, SearchIcon, Trash2Icon, UploadIcon, XIcon } from 'lucide-react'
import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { getErrorMessage } from '@/lib/api/envelope'
import { useDebouncedValue } from '@/lib/hooks/use-debounced-value'
import { queryKeys } from '@/lib/queries/keys'
import {
  useCustomersQuery,
  useCustomerDeleteMutation,
  useProductsQuery,
  useSupplierDeleteMutation,
  useSupplierProductDeleteMutation,
  useSupplierProductsQuery,
  useSupplierProductSaveMutation,
  useSuppliersQuery,
} from '@/lib/queries/master-data'
import type { Customer, Supplier, SupplierProduct, SupplierProductWritePayload } from '@/types/api'

import { PartyFormDialog } from '../components/party-form-dialog'
import { PartyImportDialog } from '../components/party-import-dialog'
import { PARTY_COPY, type PartyKind } from '../schemas/party-schema'

type Party = Supplier | Customer

interface SupplierProductForm {
  id: string
  product_id: string
  supplier_sku: string
  price: string
  tax_rate: string
  min_order_qty: string
  lead_days: string
  delivery_weekdays: string
  cutoff_time: string
  valid_from: string
  valid_to: string
  status: string
  is_primary: boolean
}

const EMPTY_SUPPLIER_PRODUCT_FORM: SupplierProductForm = {
  id: '',
  product_id: '',
  supplier_sku: '',
  price: '',
  tax_rate: '0',
  min_order_qty: '0',
  lead_days: '0',
  delivery_weekdays: '',
  cutoff_time: '',
  valid_from: '',
  valid_to: '',
  status: 'active',
  is_primary: false,
}

interface PartyListPageProps {
  kind: PartyKind
}

export function PartyListPage({ kind }: PartyListPageProps) {
  const copy = PARTY_COPY[kind]
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const debounced = useDebouncedValue(keyword.trim(), 300)
  const [formOpen, setFormOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [editing, setEditing] = useState<Party | null>(null)
  const [selectedSupplierId, setSelectedSupplierId] = useState<string | null>(null)
  const supplierDeleteMutation = useSupplierDeleteMutation()
  const customerDeleteMutation = useCustomerDeleteMutation()

  const supplierList = useSuppliersQuery(debounced ? { keyword: debounced } : {}, {
    enabled: kind === 'supplier',
  })
  const customerList = useCustomersQuery(debounced ? { keyword: debounced } : {}, {
    enabled: kind === 'customer',
  })
  const list = kind === 'supplier' ? supplierList : customerList
  const suppliers = useMemo(
    () => (kind === 'supplier' ? ((list.data as Supplier[] | undefined) ?? []) : []),
    [kind, list.data],
  )

  useEffect(() => {
    if (kind !== 'supplier') return
    if (suppliers.length === 0) {
      setSelectedSupplierId(null)
      return
    }
    const firstSupplier = suppliers[0]
    if (firstSupplier && (!selectedSupplierId || !suppliers.some((supplier) => supplier.id === selectedSupplierId))) {
      setSelectedSupplierId(firstSupplier.id)
    }
  }, [kind, selectedSupplierId, suppliers])

  const columns = useMemo<DataTableColumn<Party>[]>(
    () => [
      {
        id: 'name',
        header: copy.nameLabel,
        cell: (row) => (
          <div className="space-y-0.5">
            <div className="font-medium text-foreground">{row.name}</div>
            {row.tax_no ? (
              <div className="text-xs text-muted-foreground">税号 {row.tax_no}</div>
            ) : null}
          </div>
        ),
      },
      {
        id: 'contact',
        header: '联系人',
        cell: (row) => (
          <div className="space-y-0.5">
            <div>{row.contact_name || <span className="text-muted-foreground">—</span>}</div>
            {row.phone ? <div className="text-xs text-muted-foreground">{row.phone}</div> : null}
          </div>
        ),
      },
      {
        id: 'email',
        header: '邮箱',
        hideOnMobile: true,
        cell: (row) => row.email || <span className="text-muted-foreground">—</span>,
      },
      {
        id: 'address',
        header: '地址',
        hideOnMobile: true,
        cell: (row) =>
          row.address ? (
            <span className="block max-w-[20rem] truncate" title={row.address}>
              {row.address}
            </span>
          ) : (
            <span className="text-muted-foreground">—</span>
          ),
      },
      {
        id: 'term',
        header: '账期',
        align: 'right',
        hideOnMobile: true,
        cell: (row) => (
          <span className="tabular-nums">
            {row.payment_term_days || 0}
            <span className="ml-1 text-xs text-muted-foreground">天</span>
          </span>
        ),
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => <StatusPill status={row.status} />,
      },
      {
        id: 'updated_at',
        header: '更新时间',
        hideOnMobile: true,
        cell: (row) => <DateTimeDisplay value={row.updated_at} mode="datetime" />,
      },
      {
        id: 'actions',
        header: '操作',
        align: 'right',
        cell: (row) => (
          <div className="flex justify-end gap-1">
            <Button
              size="sm"
              variant="ghost"
              onClick={(event) => {
                event.stopPropagation()
                setEditing(row)
                setFormOpen(true)
              }}
            >
              <PencilIcon className="size-4" aria-hidden="true" />
              编辑
            </Button>
            <Button
              size="sm"
              variant="ghost"
              disabled={supplierDeleteMutation.isPending || customerDeleteMutation.isPending}
              onClick={async (event) => {
                event.stopPropagation()
                if (!window.confirm(`确认删除${copy.entity}「${row.name}」？已被业务引用的数据会被系统拒绝删除。`)) {
                  return
                }
                try {
                  if (kind === 'supplier') {
                    await supplierDeleteMutation.mutateAsync(row.id)
                    if (selectedSupplierId === row.id) setSelectedSupplierId(null)
                  } else {
                    await customerDeleteMutation.mutateAsync(row.id)
                  }
                  toast.success(`${copy.entity}已删除`)
                } catch (err) {
                  toast.error(getErrorMessage(err, '删除失败'))
                }
              }}
            >
              <Trash2Icon className="size-4" aria-hidden="true" />
              删除
            </Button>
          </div>
        ),
      },
    ],
    [copy.entity, copy.nameLabel, customerDeleteMutation, kind, selectedSupplierId, supplierDeleteMutation],
  )

  const errorMessage = list.isError ? getErrorMessage(list.error, `${copy.entity}列表加载失败`) : null
  const invalidateKey =
    kind === 'supplier' ? queryKeys.suppliers.all : queryKeys.customers.all

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title={`${copy.entity}档案`}
        description={`维护${copy.entity}基础信息、联系人、账期与税务字段。`}
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => list.refetch()}
              disabled={list.isFetching}
              aria-label={`刷新${copy.entity}列表`}
            >
              <RefreshCwIcon className={list.isFetching ? 'size-4 animate-spin' : 'size-4'} aria-hidden="true" />
              刷新
            </Button>
            <Button variant="outline" onClick={() => setImportOpen(true)}>
              <UploadIcon className="size-4" aria-hidden="true" />
              批量导入
            </Button>
            <Button
              onClick={() => {
                setEditing(null)
                setFormOpen(true)
              }}
            >
              <PlusIcon className="size-4" aria-hidden="true" />
              {copy.create}
            </Button>
          </>
        }
      />

      <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div className="relative md:w-80">
          <SearchIcon
            className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder={`搜索${copy.entity}名称 / 联系人`}
            className="pl-9"
          />
        </div>
        <p className="text-xs text-muted-foreground">
          共 <span className="tabular-nums">{list.data?.length ?? 0}</span> 个{copy.entity}
        </p>
      </div>

      {errorMessage ? (
        <ErrorState title="加载失败" error={list.error} onRetry={() => list.refetch()} />
      ) : (
        <DataTable<Party>
          columns={columns}
          data={(list.data as Party[] | undefined) ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          {...(kind === 'supplier'
            ? {
                selectedKey: selectedSupplierId ?? '',
                onRowClick: (row: Party) => setSelectedSupplierId(row.id),
              }
            : {})}
          paginated
          pageSizeOptions={[10, 20, 50]}
          empty={
            <span>
              暂无{copy.entity}。可以点击「{copy.create}」或「批量导入」开始填充。
            </span>
          }
        />
      )}

      {kind === 'supplier' ? (
        <SupplierProductsPanel
          supplier={suppliers.find((supplier) => supplier.id === selectedSupplierId) ?? null}
        />
      ) : null}

      <PartyFormDialog
        kind={kind}
        open={formOpen}
        onOpenChange={(open) => {
          setFormOpen(open)
          if (!open) setEditing(null)
        }}
        party={editing}
        onSaved={() => {
          queryClient.invalidateQueries({ queryKey: invalidateKey })
        }}
      />
      <PartyImportDialog kind={kind} open={importOpen} onOpenChange={setImportOpen} />
    </div>
  )
}

function SupplierProductsPanel({ supplier }: { supplier: Supplier | null }) {
  const productsQuery = useProductsQuery({ limit: 300 }, { enabled: Boolean(supplier) })
  const supplierProductsQuery = useSupplierProductsQuery(supplier?.id)
  const saveMutation = useSupplierProductSaveMutation()
  const deleteMutation = useSupplierProductDeleteMutation()
  const [form, setForm] = useState<SupplierProductForm>(EMPTY_SUPPLIER_PRODUCT_FORM)

  useEffect(() => {
    setForm(EMPTY_SUPPLIER_PRODUCT_FORM)
  }, [supplier?.id])

  const products = productsQuery.data ?? []
  const items = supplierProductsQuery.data ?? []
  const selectedProduct = products.find((product) => product.id === form.product_id) ?? null

  const columns = useMemo<DataTableColumn<SupplierProduct>[]>(
    () => [
      {
        id: 'product',
        header: '商品',
        cell: (row) => (
          <div className="min-w-0">
            <p className="truncate font-medium">{row.product_name}</p>
            <p className="truncate text-xs text-muted-foreground">
              {row.supplier_sku || '未填供应商货号'}
            </p>
          </div>
        ),
      },
      {
        id: 'price',
        header: '协议价',
        align: 'right',
        cell: (row) => <AmountDisplay value={row.price_cents} />,
      },
      {
        id: 'terms',
        header: '起订/交期',
        hideOnMobile: true,
        cell: (row) => (
          <span className="text-sm">
            <span className="tabular-nums">{row.min_order_qty || 0}</span>
            <span className="mx-1 text-muted-foreground">/</span>
            <span className="tabular-nums">{row.lead_days || 0}</span>
            <span className="ml-1 text-xs text-muted-foreground">天</span>
          </span>
        ),
      },
      {
        id: 'valid',
        header: '有效期',
        hideOnMobile: true,
        cell: (row) => (
          <div className="space-y-0.5 text-xs">
            <div>
              起 <DateTimeDisplay value={row.valid_from ?? ''} mode="date" />
            </div>
            <div>
              止 <DateTimeDisplay value={row.valid_to ?? ''} mode="date" />
            </div>
          </div>
        ),
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => (
          <div className="flex flex-wrap items-center gap-2">
            <StatusPill status={row.status} />
            {row.is_primary ? (
              <span className="inline-flex items-center gap-1 rounded-md bg-amber-50 px-1.5 py-0.5 text-xs text-amber-700">
                <CheckIcon className="size-3" aria-hidden="true" />
                主供
              </span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'actions',
        header: '操作',
        align: 'right',
        cell: (row) => (
          <div className="flex justify-end gap-1">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={(event) => {
                event.stopPropagation()
                setForm(supplierProductToForm(row))
              }}
            >
              <PencilIcon className="size-4" aria-hidden="true" />
              编辑
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={!supplier || deleteMutation.isPending}
              onClick={async (event) => {
                event.stopPropagation()
                if (!supplier) return
                try {
                  await deleteMutation.mutateAsync({ supplierId: supplier.id, relationId: row.id })
                  toast.success('供货商品已删除')
                  if (form.id === row.id) setForm(EMPTY_SUPPLIER_PRODUCT_FORM)
                } catch (err) {
                  toast.error(getErrorMessage(err, '删除失败'))
                }
              }}
            >
              <Trash2Icon className="size-4" aria-hidden="true" />
              删除
            </Button>
          </div>
        ),
      },
    ],
    [deleteMutation, form.id, supplier],
  )

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!supplier) return
    if (!form.product_id) {
      toast.error('请选择商品')
      return
    }
    const payload = supplierProductPayload(form)
    try {
      await saveMutation.mutateAsync({ supplierId: supplier.id, payload })
      toast.success(form.id ? '协议价已更新' : '供货商品已保存')
      setForm(EMPTY_SUPPLIER_PRODUCT_FORM)
    } catch (err) {
      toast.error(getErrorMessage(err, '保存失败'))
    }
  }

  if (!supplier) {
    return (
      <section className="rounded-xl border border-dashed bg-muted/20 p-4 text-sm text-muted-foreground">
        选择一个供应商后维护供货商品。
      </section>
    )
  }

  return (
    <section className="grid gap-4 rounded-xl border bg-card p-4 xl:grid-cols-[minmax(0,1fr)_420px]">
      <div className="min-w-0 space-y-3">
        <div className="flex flex-col gap-1 md:flex-row md:items-end md:justify-between">
          <div>
            <h2 className="text-base font-semibold">{supplier.name} · 供货商品</h2>
            <p className="text-xs text-muted-foreground">
              共 <span className="tabular-nums">{items.length}</span> 条协议价
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => supplierProductsQuery.refetch()}
            disabled={supplierProductsQuery.isFetching}
          >
            <RefreshCwIcon
              className={supplierProductsQuery.isFetching ? 'size-4 animate-spin' : 'size-4'}
              aria-hidden="true"
            />
            刷新
          </Button>
        </div>
        {supplierProductsQuery.isError ? (
          <ErrorState
            title="协议价加载失败"
            error={supplierProductsQuery.error}
            onRetry={() => supplierProductsQuery.refetch()}
          />
        ) : (
          <DataTable<SupplierProduct>
            columns={columns}
            data={items}
            rowKey={(row) => row.id}
            loading={supplierProductsQuery.isLoading}
            density="compact"
            empty={<span>暂无供货商品。</span>}
          />
        )}
      </div>

      <form className="space-y-3 rounded-lg border bg-background p-3" onSubmit={submit}>
        <div className="flex items-center justify-between gap-3">
          <h3 className="text-sm font-semibold">{form.id ? '编辑协议' : '新增协议'}</h3>
          {form.id ? (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => setForm(EMPTY_SUPPLIER_PRODUCT_FORM)}
            >
              <XIcon className="size-4" aria-hidden="true" />
              取消编辑
            </Button>
          ) : null}
        </div>

        <div className="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-1">
          <div className="space-y-1.5">
            <Label>商品</Label>
            <Select
              value={form.product_id}
              onValueChange={(value) => setForm((prev) => ({ ...prev, product_id: value }))}
              disabled={productsQuery.isLoading}
            >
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

          <div className="space-y-1.5">
            <Label htmlFor="supplier-product-sku">供应商货号</Label>
            <Input
              id="supplier-product-sku"
              value={form.supplier_sku}
              onChange={(event) => setForm((prev) => ({ ...prev, supplier_sku: event.target.value }))}
              placeholder={selectedProduct?.sku_code || '可选'}
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-price">协议价</Label>
              <Input
                id="supplier-product-price"
                type="number"
                min="0"
                step="0.01"
                value={form.price}
                onChange={(event) => setForm((prev) => ({ ...prev, price: event.target.value }))}
                required
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-tax">税率 %</Label>
              <Input
                id="supplier-product-tax"
                type="number"
                min="0"
                max="100"
                step="0.01"
                value={form.tax_rate}
                onChange={(event) => setForm((prev) => ({ ...prev, tax_rate: event.target.value }))}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-min">起订量</Label>
              <Input
                id="supplier-product-min"
                type="number"
                min="0"
                step="1"
                value={form.min_order_qty}
                onChange={(event) => setForm((prev) => ({ ...prev, min_order_qty: event.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-lead">交期天数</Label>
              <Input
                id="supplier-product-lead"
                type="number"
                min="0"
                step="1"
                value={form.lead_days}
                onChange={(event) => setForm((prev) => ({ ...prev, lead_days: event.target.value }))}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-valid-from">有效起始</Label>
              <Input
                id="supplier-product-valid-from"
                type="date"
                value={form.valid_from}
                onChange={(event) => setForm((prev) => ({ ...prev, valid_from: event.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-valid-to">有效结束</Label>
              <Input
                id="supplier-product-valid-to"
                type="date"
                value={form.valid_to}
                onChange={(event) => setForm((prev) => ({ ...prev, valid_to: event.target.value }))}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-weekdays">可送达日</Label>
              <Input
                id="supplier-product-weekdays"
                value={form.delivery_weekdays}
                onChange={(event) => setForm((prev) => ({ ...prev, delivery_weekdays: event.target.value }))}
                placeholder="1,2,3"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="supplier-product-cutoff">截单时间</Label>
              <Input
                id="supplier-product-cutoff"
                type="time"
                value={form.cutoff_time}
                onChange={(event) => setForm((prev) => ({ ...prev, cutoff_time: event.target.value }))}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 items-end gap-3">
            <div className="space-y-1.5">
              <Label>状态</Label>
              <Select
                value={form.status}
                onValueChange={(value) => setForm((prev) => ({ ...prev, status: value }))}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="active">启用</SelectItem>
                  <SelectItem value="inactive">停用</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <label className="flex h-10 items-center gap-2 rounded-md border px-3 text-sm">
              <Checkbox
                checked={form.is_primary}
                onCheckedChange={(checked) => setForm((prev) => ({ ...prev, is_primary: checked === true }))}
              />
              主供应商
            </label>
          </div>
        </div>

        <Button type="submit" className="w-full" disabled={saveMutation.isPending}>
          {form.id ? '保存协议' : '新增供货商品'}
        </Button>
      </form>
    </section>
  )
}

function supplierProductToForm(item: SupplierProduct): SupplierProductForm {
  return {
    id: item.id,
    product_id: item.product_id,
    supplier_sku: item.supplier_sku ?? '',
    price: centsToYuan(item.price_cents),
    tax_rate: bpsToPercent(item.tax_rate_bps),
    min_order_qty: String(item.min_order_qty ?? 0),
    lead_days: String(item.lead_days ?? 0),
    delivery_weekdays: item.delivery_weekdays ?? '',
    cutoff_time: item.cutoff_time ?? '',
    valid_from: dateInputValue(item.valid_from),
    valid_to: dateInputValue(item.valid_to),
    status: item.status === 'inactive' ? 'inactive' : 'active',
    is_primary: Boolean(item.is_primary),
  }
}

function supplierProductPayload(form: SupplierProductForm): SupplierProductWritePayload {
  return {
    ...(form.id ? { id: form.id } : {}),
    product_id: form.product_id,
    supplier_sku: form.supplier_sku.trim(),
    price_cents: yuanToCents(form.price),
    tax_rate_bps: percentToBps(form.tax_rate),
    min_order_qty: toNonNegativeInt(form.min_order_qty),
    lead_days: toNonNegativeInt(form.lead_days),
    delivery_weekdays: form.delivery_weekdays.trim(),
    cutoff_time: form.cutoff_time.trim(),
    status: form.status,
    is_primary: form.is_primary,
    ...(form.valid_from ? { valid_from: dateToISOString(form.valid_from, false) } : {}),
    ...(form.valid_to ? { valid_to: dateToISOString(form.valid_to, true) } : {}),
  }
}

function dateInputValue(value: string | undefined): string {
  if (!value) return ''
  return value.slice(0, 10)
}

function dateToISOString(value: string, endOfDay: boolean): string {
  const localTime = endOfDay ? '23:59:59.999' : '00:00:00.000'
  return new Date(`${value}T${localTime}`).toISOString()
}

function centsToYuan(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return ''
  return (value / 100).toFixed(2).replace(/\.00$/, '')
}

function yuanToCents(value: string): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? Math.max(0, Math.round(parsed * 100)) : 0
}

function bpsToPercent(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0'
  return (value / 100).toFixed(2).replace(/\.00$/, '')
}

function percentToBps(value: string): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? Math.max(0, Math.min(10000, Math.round(parsed * 100))) : 0
}

function toNonNegativeInt(value: string): number {
  const parsed = Number.parseInt(value, 10)
  return Number.isFinite(parsed) ? Math.max(0, parsed) : 0
}

import { PlusIcon, RefreshCwIcon, SearchIcon, Trash2Icon, UploadIcon } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getErrorMessage } from '@/lib/api/envelope'
import { queryKeys } from '@/lib/queries/keys'
import { useProductDeleteMutation, useProductsQuery } from '@/lib/queries/master-data'
import { useDebouncedValue } from '@/lib/hooks/use-debounced-value'
import type { Product } from '@/types/api'

import { ProductFormDialog } from '../components/product-form-dialog'
import { ProductImportDialog } from '../components/product-import-dialog'

function formatTaxRate(bps: number): string {
  if (!bps) return '0%'
  return `${(bps / 100).toFixed(2)}%`
}

export function ProductsPage() {
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const debouncedKeyword = useDebouncedValue(keyword.trim(), 300)
  const [formOpen, setFormOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [deleting, setDeleting] = useState<Product | null>(null)

  const list = useProductsQuery(debouncedKeyword ? { keyword: debouncedKeyword } : {})
  const deleteMutation = useProductDeleteMutation()

  const columns = useMemo<DataTableColumn<Product>[]>(
    () => [
      {
        id: 'name',
        header: '名称',
        cell: (row) => (
          <div className="space-y-0.5">
            <div className="font-medium text-foreground">{row.name}</div>
            {row.sku_code ? (
              <div className="text-xs text-muted-foreground">编码 {row.sku_code}</div>
            ) : null}
          </div>
        ),
      },
      {
        id: 'category',
        header: '分类',
        hideOnMobile: true,
        cell: (row) => row.category_name || <span className="text-muted-foreground">—</span>,
      },
      {
        id: 'unit',
        header: '单位',
        hideOnMobile: true,
        cell: (row) => row.unit_name || <span className="text-muted-foreground">—</span>,
      },
      {
        id: 'purchase_price',
        header: '默认进价',
        align: 'right',
        cell: (row) => <AmountDisplay value={row.default_purchase_price_cents} />,
      },
      {
        id: 'sale_price',
        header: '默认售价',
        align: 'right',
        cell: (row) => <AmountDisplay value={row.default_sale_price_cents} />,
      },
      {
        id: 'tax',
        header: '税率',
        hideOnMobile: true,
        align: 'right',
        cell: (row) => (
          <span className="tabular-nums">
            {formatTaxRate(row.default_tax_rate_bps)}
            <span className="ml-1 text-xs text-muted-foreground">
              {row.tax_mode === 'INCLUSIVE' ? '含税' : '不含税'}
            </span>
          </span>
        ),
      },
      {
        id: 'threshold',
        header: '低库存阈值',
        hideOnMobile: true,
        align: 'right',
        cell: (row) => <span className="tabular-nums">{row.low_stock_threshold}</span>,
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
              编辑
            </Button>
            <Button
              size="icon"
              variant="ghost"
              className="text-danger-600"
              onClick={(event) => {
                event.stopPropagation()
                setDeleting(row)
              }}
              aria-label={`删除商品 ${row.name}`}
            >
              <Trash2Icon className="size-4" aria-hidden="true" />
            </Button>
          </div>
        ),
      },
    ],
    [],
  )

  const errorMessage = list.isError ? getErrorMessage(list.error, '商品列表加载失败') : null

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="商品档案"
        description="维护商品基本信息、默认价与库存阈值。"
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => list.refetch()}
              disabled={list.isFetching}
              aria-label="刷新商品列表"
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
              新建商品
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
            placeholder="搜索商品名称 / 编码"
            className="pl-9"
          />
        </div>
        <p className="text-xs text-muted-foreground">
          共 <span className="tabular-nums">{list.data?.length ?? 0}</span> 件商品
        </p>
      </div>

      {errorMessage ? (
        <ErrorState
          title="加载失败"
          error={list.error}
          onRetry={() => list.refetch()}
        />
      ) : (
        <DataTable<Product>
          columns={columns}
          data={list.data ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          paginated
          pageSizeOptions={[10, 20, 50]}
          empty={
            <span>
              没有匹配的商品。点击「新建商品」或「批量导入」开始填充档案。
            </span>
          }
        />
      )}

      <ProductFormDialog
        open={formOpen}
        onOpenChange={(open) => {
          setFormOpen(open)
          if (!open) setEditing(null)
        }}
        product={editing}
        onSaved={() => {
          queryClient.invalidateQueries({ queryKey: queryKeys.products.all })
        }}
      />
      <ProductImportDialog open={importOpen} onOpenChange={setImportOpen} />
      <AlertDialog open={Boolean(deleting)} onOpenChange={(open) => !open && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除商品</AlertDialogTitle>
            <AlertDialogDescription>
              商品「{deleting?.name}」删除后不再出现在商品档案中。已被单据、库存流水或供应商协议价引用的商品会被系统拒绝删除。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (!deleting) return
                deleteMutation.mutate(deleting.id, {
                  onSuccess: () => {
                    toast.success('商品已删除')
                    setDeleting(null)
                  },
                  onError: (err) => toast.error(getErrorMessage(err, '删除商品失败')),
                })
              }}
              disabled={deleteMutation.isPending}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

export default ProductsPage

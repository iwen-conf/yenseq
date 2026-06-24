import { useVirtualizer } from '@tanstack/react-virtual'
import { DownloadIcon, RefreshCwIcon, SaveIcon } from 'lucide-react'
import { useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { getErrorMessage } from '@/lib/api/envelope'
import {
  formatDocumentType,
  formatStockMovementType,
  STOCK_MOVEMENT_TYPE_PILL_MAP,
} from '@/lib/format'
import { useProductsQuery, useWarehousesQuery } from '@/lib/queries/master-data'
import {
  useStockMovementsExportMutation,
  useStockMovementsQuery,
} from '@/lib/queries/inventory'
import { cn } from '@/lib/utils/cn'

const ALL_PRODUCT = 'all'
const ROW_HEIGHT = 64

export function InventoryMovementsPage() {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const [productId, setProductId] = useState<string>(ALL_PRODUCT)
  const [limit, setLimit] = useState<number>(200)

  const products = useProductsQuery({ limit: 500 })
  const movements = useStockMovementsQuery(
    productId === ALL_PRODUCT ? { limit } : { product_id: productId, limit },
  )
  const exportMutation = useStockMovementsExportMutation()
  const warehouses = useWarehousesQuery()

  const rows = movements.data ?? []
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => containerRef.current,
    estimateSize: () => ROW_HEIGHT,
    overscan: 12,
  })

  const productOptions = useMemo(() => products.data ?? [], [products.data])
  const productNameById = useMemo(
    () => new Map(productOptions.map((product) => [product.id, product.name])),
    [productOptions],
  )
  const warehouseNameById = useMemo(
    () => new Map((warehouses.data ?? []).map((warehouse) => [warehouse.id, warehouse.name])),
    [warehouses.data],
  )

  const onExport = async (target: 'download' | 'cloud') => {
    try {
      await exportMutation.mutateAsync({
        query: productId === ALL_PRODUCT ? { limit } : { product_id: productId, limit },
        options: { target },
      })
      toast.success(target === 'cloud' ? '库存流水已保存到云盘' : '库存流水已开始下载')
    } catch (err) {
      toast.error(getErrorMessage(err, target === 'cloud' ? '保存到云盘失败' : '流水导出失败'))
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="库存流水"
        description="按时间倒序展示所有出入库、调整与盘点产生的库存变化。"
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => movements.refetch()}
              disabled={movements.isFetching}
              aria-label="刷新流水"
            >
              <RefreshCwIcon
                className={movements.isFetching ? 'size-4 animate-spin' : 'size-4'}
                aria-hidden="true"
              />
              刷新
            </Button>
            <Button onClick={() => onExport('download')} disabled={exportMutation.isPending}>
              <DownloadIcon className="size-4" aria-hidden="true" />
              导出 Excel
            </Button>
            <Button variant="outline" onClick={() => onExport('cloud')} disabled={exportMutation.isPending}>
              <SaveIcon className="size-4" aria-hidden="true" />
              保存到云盘
            </Button>
          </>
        }
      />

      <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div className="grid w-full grid-cols-1 gap-3 md:max-w-2xl md:grid-cols-2">
          <div className="space-y-1">
            <label className="text-xs text-muted-foreground">商品</label>
            <Select value={productId} onValueChange={setProductId}>
              <SelectTrigger className="w-full">
                <SelectValue placeholder="全部商品" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_PRODUCT}>全部商品</SelectItem>
                {productOptions.map((option) => (
                  <SelectItem key={option.id} value={option.id}>
                    {option.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="space-y-1">
            <label className="text-xs text-muted-foreground">最近条数</label>
            <Select value={String(limit)} onValueChange={(value) => setLimit(Number(value))}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="100">最近 100 条</SelectItem>
                <SelectItem value="200">最近 200 条</SelectItem>
                <SelectItem value="500">最近 500 条</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
        <p className="text-xs text-muted-foreground">
          共 <span className="tabular-nums">{rows.length}</span> 条
        </p>
      </div>

      <div className="rounded-lg border border-border bg-card">
        <div className="grid grid-cols-12 gap-3 border-b border-border bg-muted/40 px-4 py-2 text-xs font-medium text-muted-foreground">
          <div className="col-span-2">时间</div>
          <div className="col-span-2">类型</div>
          <div className="col-span-3">商品 / 单据</div>
          <div className="col-span-2 text-right">数量</div>
          <div className="col-span-2 text-right">单位成本</div>
          <div className="col-span-1 text-right">仓库</div>
        </div>
        {movements.isError ? (
          <ErrorState title="加载失败" error={movements.error} onRetry={() => movements.refetch()} />
        ) : movements.isLoading ? (
          <div className="space-y-1 p-3">
            {Array.from({ length: 6 }).map((_, idx) => (
              <Skeleton key={idx} className="h-12 w-full" />
            ))}
          </div>
        ) : rows.length === 0 ? (
          <EmptyState
            title="还没有流水"
            description="完成首笔采购入库或销售出库后，流水会即时出现在这里。"
          />
        ) : (
          <div
            ref={containerRef}
            className="relative overflow-auto"
            style={{ height: 'min(640px, calc(100vh - 320px))' }}
          >
            <div
              style={{ height: `${virtualizer.getTotalSize()}px`, position: 'relative' }}
            >
              {virtualizer.getVirtualItems().map((virtualRow) => {
                const row = rows[virtualRow.index]
                if (!row) return null
                const isOutbound = row.qty_delta < 0
                const productName = productNameById.get(row.product_id)?.trim()
                const productLabel = productName || `商品 ${row.product_id.slice(0, 8)}`
                const docRef = row.doc_no || row.doc_id || '—'
                const warehouseName = warehouseNameById.get(row.warehouse_id)?.trim()
                const warehouseLabel = warehouseName || row.warehouse_id.slice(-6)
                return (
                  <div
                    key={row.id}
                    data-index={virtualRow.index}
                    ref={virtualizer.measureElement}
                    className={cn(
                      'absolute left-0 right-0 grid grid-cols-12 items-center gap-3 border-b border-border px-4 py-3 text-sm',
                      virtualRow.index % 2 === 1 && 'bg-muted/20',
                    )}
                    style={{ transform: `translateY(${virtualRow.start}px)` }}
                  >
                    <div className="col-span-2 text-xs text-muted-foreground">
                      <DateTimeDisplay value={row.occurred_at} mode="datetime" />
                    </div>
                    <div className="col-span-2">
                      <StatusPill
                        status={row.movement_type}
                        map={STOCK_MOVEMENT_TYPE_PILL_MAP}
                        fallback={formatStockMovementType(row.movement_type)}
                      />
                    </div>
                    <div className="col-span-3 truncate">
                      <div className="font-medium text-foreground">{productLabel}</div>
                      <div className="text-xs text-muted-foreground">
                        {row.doc_type ? `${formatDocumentType(row.doc_type)} · ${docRef}` : '—'}
                      </div>
                    </div>
                    <div
                      className={cn(
                        'col-span-2 text-right tabular-nums',
                        isOutbound ? 'text-destructive' : 'text-emerald-600',
                      )}
                    >
                      {isOutbound ? '' : '+'}
                      {row.qty_delta}
                    </div>
                    <div className="col-span-2 text-right">
                      <AmountDisplay value={row.unit_cost_cents} />
                    </div>
                    <div className="col-span-1 text-right text-xs text-muted-foreground">
                      {warehouseLabel}
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default InventoryMovementsPage

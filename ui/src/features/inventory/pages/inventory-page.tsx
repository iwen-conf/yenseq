import { DownloadIcon, RefreshCwIcon, SaveIcon, SearchIcon } from 'lucide-react'
import { useMemo, useState } from 'react'
import { toast } from 'sonner'

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getErrorMessage } from '@/lib/api/envelope'
import { useDebouncedValue } from '@/lib/hooks/use-debounced-value'
import {
  useInventoryExportMutation,
  useInventoryQuery,
} from '@/lib/queries/inventory'
import type { InventoryItem } from '@/types/api'

export function InventoryPage() {
  const [keyword, setKeyword] = useState('')
  const debounced = useDebouncedValue(keyword.trim(), 300)
  const inventory = useInventoryQuery(debounced ? { keyword: debounced } : {})
  const exportMutation = useInventoryExportMutation()

  const summary = useMemo(() => {
    const items = inventory.data?.items ?? []
    let total = 0
    let low = 0
    for (const item of items) {
      total += Math.max(0, item.on_hand_qty)
      if (item.on_hand_qty <= 0) low += 1
    }
    return { count: items.length, total, low }
  }, [inventory.data])

  const columns = useMemo<DataTableColumn<InventoryItem>[]>(
    () => [
      {
        id: 'product_name',
        header: '商品',
        cell: (row) => <span className="font-medium text-foreground">{row.product_name || row.product_id}</span>,
      },
      {
        id: 'warehouse',
        header: '仓库',
        hideOnMobile: true,
        cell: (row) => <span className="text-muted-foreground">{row.warehouse_id}</span>,
      },
      {
        id: 'on_hand',
        header: '在手数量',
        align: 'right',
        cell: (row) => (
          <span
            className={`tabular-nums ${row.on_hand_qty <= 0 ? 'font-medium text-destructive' : 'text-foreground'}`}
          >
            {row.on_hand_qty}
          </span>
        ),
      },
    ],
    [],
  )

  const onExport = async (target: 'download' | 'cloud') => {
    try {
      await exportMutation.mutateAsync({ target })
      toast.success(target === 'cloud' ? '库存表已保存到云盘' : '库存表已开始下载')
    } catch (err) {
      toast.error(getErrorMessage(err, target === 'cloud' ? '保存到云盘失败' : '库存导出失败'))
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="实时库存"
        description="按商品聚合的在手数量；负值或 0 标红，便于盯紧缺货。"
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => inventory.refetch()}
              disabled={inventory.isFetching}
              aria-label="刷新库存"
            >
              <RefreshCwIcon
                className={inventory.isFetching ? 'size-4 animate-spin' : 'size-4'}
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

      <div className="grid grid-cols-2 gap-3 md:grid-cols-3">
        <SummaryCard label="商品总数" value={summary.count} tone="neutral" />
        <SummaryCard label="累计在手" value={summary.total} tone="success" />
        <SummaryCard label="缺货 / 库存为 0" value={summary.low} tone="danger" />
      </div>

      <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div className="relative md:w-80">
          <SearchIcon
            className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden="true"
          />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder="搜索商品名称"
            className="pl-9"
          />
        </div>
        <p className="text-xs text-muted-foreground">
          仓库 <span className="tabular-nums">{inventory.data?.warehouse_id ?? '—'}</span>
        </p>
      </div>

      {inventory.isError ? (
        <ErrorState title="加载失败" error={inventory.error} onRetry={() => inventory.refetch()} />
      ) : (
        <DataTable<InventoryItem>
          columns={columns}
          data={inventory.data?.items ?? []}
          rowKey={(row) => `${row.warehouse_id}-${row.product_id}`}
          loading={inventory.isLoading}
          paginated
          pageSizeOptions={[20, 50, 100]}
          empty={
            <span>
              暂无库存数据。先创建商品并完成首次采购入库即可看到在手数量。
            </span>
          }
        />
      )}
    </div>
  )
}

function SummaryCard({
  label,
  value,
  tone,
}: {
  label: string
  value: number
  tone: 'neutral' | 'success' | 'danger'
}) {
  const toneClass = {
    neutral: 'text-foreground',
    success: 'text-emerald-600',
    danger: 'text-destructive',
  }[tone]
  return (
    <div className="rounded-md border border-border bg-card px-4 py-3">
      <div className="text-xs text-muted-foreground">{label}</div>
      <div className={`text-2xl font-semibold tabular-nums ${toneClass}`}>{value}</div>
    </div>
  )
}

export default InventoryPage

import { RefreshCwIcon } from 'lucide-react'
import { useMemo } from 'react'

import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { useWarehousesQuery } from '@/lib/queries/master-data'
import type { Warehouse } from '@/types/api'

export function WarehousesPage() {
  const list = useWarehousesQuery()

  const columns = useMemo<DataTableColumn<Warehouse>[]>(
    () => [
      {
        id: 'name',
        header: '仓库名称',
        cell: (row) => <span className="font-medium text-foreground">{row.name}</span>,
      },
      {
        id: 'remark',
        header: '说明',
        cell: (row) =>
          row.remark ? (
            <span className="block max-w-[24rem] truncate" title={row.remark}>
              {row.remark}
            </span>
          ) : (
            <span className="text-muted-foreground">—</span>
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
    ],
    [],
  )

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="仓库设置"
        description="MVP 阶段单仓为主，多仓接入后将在此页统一维护。"
        actions={
          <Button
            variant="outline"
            onClick={() => list.refetch()}
            disabled={list.isFetching}
            aria-label="刷新仓库列表"
          >
            <RefreshCwIcon
              className={list.isFetching ? 'size-4 animate-spin' : 'size-4'}
              aria-hidden="true"
            />
            刷新
          </Button>
        }
      />

      {list.isError ? (
        <ErrorState title="加载失败" error={list.error} onRetry={() => list.refetch()} />
      ) : (
        <DataTable<Warehouse>
          columns={columns}
          data={list.data ?? []}
          rowKey={(row) => row.id}
          loading={list.isLoading}
          empty={<span>没有仓库数据。系统会自动创建默认仓库。</span>}
        />
      )}
    </div>
  )
}

export default WarehousesPage

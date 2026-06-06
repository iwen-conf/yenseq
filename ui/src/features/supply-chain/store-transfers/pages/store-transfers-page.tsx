import { useMemo } from 'react'
import { PlusIcon } from 'lucide-react'
import { Link, useNavigate } from '@/lib/router'

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { DocumentStatusBadge } from '@/features/shared/document-status-badge'


import { useStoreTransfersQuery } from '@/lib/queries/supply-chain'
import type { StoreTransfer } from '@/lib/api/resources/supply-chain'

export function StoreTransfersPage() {
  const navigate = useNavigate()
  const { data, isLoading, error, refetch } = useStoreTransfersQuery()

  const columns = useMemo<DataTableColumn<StoreTransfer>[]>(
    () => [
      {
        id: 'no',
        header: '单号',
        cell: (row) => (
          <Link to={`/supply-chain/store-transfers/${row.id}`} className="font-medium text-brand-600 hover:underline">
            {row.no}
          </Link>
        ),
      },
      {
        id: 'from_store',
        header: '调出',
        cell: (row) => row.from_store_id,
      },
      {
        id: 'to_store',
        header: '调入',
        cell: (row) => row.to_store_id,
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => <DocumentStatusBadge status={row.status} />,
      },
      {
        id: 'created_at',
        header: '创建时间',
        align: 'right',
        cell: (row) => <DateTimeDisplay value={row.created_at} />,
      },
    ],
    [],
  )

  return (
    <div className="flex h-full flex-col">
      <PageHeader
        title="门店间调货"
        description="管理各个门店之间的库存调拨"
        actions={
          <Button onClick={() => navigate('/supply-chain/store-transfers/new')}>
            <PlusIcon className="mr-2 size-4" />
            新建调货单
          </Button>
        }
      />
      <div className="flex-1 overflow-auto p-4 md:p-6">
        {error ? (
          <ErrorState error={error} onRetry={() => { void refetch() }} />
        ) : (
          <DataTable
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            columns={columns as any}
            data={data?.items ?? []}
            loading={isLoading}
            rowKey={row => row.id}
          />
        )}
      </div>
    </div>
  )
}

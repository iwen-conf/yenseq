import { useMemo } from 'react'
import { PlusIcon } from 'lucide-react'
import { Link, useNavigate } from '@/lib/router'

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { DocumentStatusBadge } from '@/features/shared/document-status-badge'


import { useStockDamagesQuery } from '@/lib/queries/supply-chain'
import type { StockDamage } from '@/lib/api/resources/supply-chain'

export function StockDamagesPage() {
  const navigate = useNavigate()
  const { data, isLoading, error, refetch } = useStockDamagesQuery()

  const columns = useMemo<DataTableColumn<StockDamage>[]>(
    () => [
      {
        id: 'no',
        header: '单号',
        cell: (row) => (
          <Link to={`/supply-chain/stock-damages/${row.id}`} className="font-medium text-brand-600 hover:underline">
            {row.no}
          </Link>
        ),
      },
      {
        id: 'store',
        header: '门店',
        cell: (row) => row.store_id,
      },
      {
        id: 'reason',
        header: '报损原因',
        cell: (row) => row.reason,
      },
      {
        id: 'amount',
        header: '总金额',
        align: 'right',
        cell: (row) => <AmountDisplay value={row.total_amount_cents} />,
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
        title="报损单"
        description="管理各个门店的库存报损记录"
        actions={
          <Button onClick={() => navigate('/supply-chain/stock-damages/new')}>
            <PlusIcon className="mr-2 size-4" />
            新建报损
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

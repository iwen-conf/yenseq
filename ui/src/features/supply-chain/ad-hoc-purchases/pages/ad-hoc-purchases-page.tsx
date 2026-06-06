import { useMemo, useState } from 'react'
import { PlusIcon } from 'lucide-react'
import { Link, useNavigate } from '@/lib/router'

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { DocumentStatusBadge } from '@/features/shared/document-status-badge'
import { useAdHocPurchasesQuery } from '@/lib/queries/supply-chain'
import type { AdHocPurchase } from '@/lib/api/resources/supply-chain'

export function AdHocPurchasesPage() {
  const navigate = useNavigate()
  const [status, setStatus] = useState('')
  const { data, isLoading, error, refetch } = useAdHocPurchasesQuery(status ? { status } : undefined)

  const columns = useMemo<DataTableColumn<AdHocPurchase>[]>(
    () => [
      {
        id: 'no',
        header: '单号',
        cell: (row) => (
          <Link to={`/supply-chain/ad-hoc-purchases/${row.id}`} className="font-medium text-brand-600 hover:underline">
            {row.no}
          </Link>
        ),
      },
      {
        id: 'kind',
        header: '类型',
        cell: (row) => (row.kind === 'purchase' ? '临时采购' : '物品登记'),
      },
      {
        id: 'store',
        header: '门店',
        cell: (row) => row.store_id,
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => <DocumentStatusBadge status={row.status} />,
      },
      {
        id: 'amount',
        header: '总金额',
        align: 'right',
        cell: (row) => <AmountDisplay value={row.total_amount_cents} />,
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
        title="临时采购 / 物品登记"
        description="管理门店临时采购与非库存影响的物品登记单据"
        actions={
          <div className="flex items-center gap-3">
            <Input
              value={status}
              onChange={(event) => setStatus(event.target.value)}
              placeholder="按状态筛选，例如 draft"
              className="w-56"
            />
            <Button onClick={() => navigate('/supply-chain/ad-hoc-purchases/new')}>
              <PlusIcon className="mr-2 size-4" />
              新建单据
            </Button>
          </div>
        }
      />
      <div className="flex-1 overflow-auto p-4 md:p-6">
        {error ? (
          <ErrorState error={error} onRetry={refetch} />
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

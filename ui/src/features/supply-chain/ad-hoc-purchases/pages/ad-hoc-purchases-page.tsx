import { useMemo, useState } from 'react'
import { PlusIcon } from 'lucide-react'
import { Link, useNavigate } from '@/lib/router'

import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { DocumentStatusBadge } from '@/features/shared/document-status-badge'
import { useAdHocPurchasesQuery } from '@/lib/queries/supply-chain'
import type { AdHocPurchase } from '@/lib/api/resources/supply-chain'

export function AdHocPurchasesPage() {
  const navigate = useNavigate()
  const [status, setStatus] = useState('all')
  const queryStatus = status === 'all' ? '' : status
  const { data, isLoading, error, refetch } = useAdHocPurchasesQuery(queryStatus ? { status: queryStatus } : undefined)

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
            <Select value={status} onValueChange={setStatus}>
              <SelectTrigger className="w-40" aria-label="按状态筛选">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                <SelectItem value="draft">草稿</SelectItem>
                <SelectItem value="submitted">待审核</SelectItem>
                <SelectItem value="approved">已完成</SelectItem>
              </SelectContent>
            </Select>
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

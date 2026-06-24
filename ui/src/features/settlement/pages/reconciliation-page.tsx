import { useState, type FormEvent, type ReactNode } from 'react'
import { DownloadIcon, RefreshCwIcon, SaveIcon, SearchIcon, WalletCardsIcon } from 'lucide-react'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { settlementApi } from '@/lib/api/resources/settlement'
import {
  useCustomerReconciliationQuery,
  useSupplierReconciliationQuery,
} from '@/lib/queries/settlement'
import type { SettlementCounterpartySummary } from '@/types/api'

export function CustomerReconciliationPage() {
  return <ReconciliationPage mode="customer" />
}

export function SupplierReconciliationPage() {
  return <ReconciliationPage mode="supplier" />
}

function ReconciliationPage({ mode }: { mode: 'customer' | 'supplier' }) {
  const [keywordInput, setKeywordInput] = useState('')
  const [queryParams, setQueryParams] = useState({ keyword: '', limit: 300 })
  const customerQuery = useCustomerReconciliationQuery(queryParams, mode === 'customer')
  const supplierQuery = useSupplierReconciliationQuery(queryParams, mode === 'supplier')
  const query = mode === 'customer' ? customerQuery : supplierQuery
  const items = query.data ?? []
  const stats = summarizeReconciliation(items)

  const columns: DataTableColumn<SettlementCounterpartySummary>[] = [
    {
      id: 'counterparty',
      header: mode === 'customer' ? '客户' : '供应商',
      cell: (row) => (
        <div className="min-w-0">
          <p className="truncate font-medium">{row.counterparty_name || '-'}</p>
          <p className="truncate text-xs text-muted-foreground">{row.counterparty_id}</p>
        </div>
      ),
    },
    {
      id: 'net',
      header: '净未结',
      align: 'right',
      cell: (row) => (
        <AmountDisplay
          value={row.net_outstanding_cents}
          negativeBehavior="allow"
          emphasis
          className={netAmountClass(row.net_outstanding_cents)}
        />
      ),
    },
    {
      id: 'receivable',
      header: '应收未结',
      align: 'right',
      cell: (row) => <AmountDisplay value={row.receivable_outstanding_cents} className="font-medium text-danger-700" />,
    },
    {
      id: 'payable',
      header: '应付未结',
      align: 'right',
      cell: (row) => <AmountDisplay value={row.payable_outstanding_cents} className="font-medium text-warning-700" />,
    },
    {
      id: 'open_count',
      header: '打开台账',
      align: 'right',
      cell: (row) => <span className="tabular-nums">{row.open_ledger_count}</span>,
    },
    {
      id: 'settled',
      header: '已结',
      align: 'right',
      hideOnMobile: true,
      cell: (row) => <AmountDisplay value={row.amount_settled_cents} />,
    },
  ]

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    setQueryParams({ keyword: keywordInput.trim(), limit: 300 })
  }

  const handleExport = async (target: 'download' | 'cloud') => {
    try {
      if (mode === 'customer') {
        await settlementApi.exportCustomerReconciliation(queryParams, { target })
      } else {
        await settlementApi.exportSupplierReconciliation(queryParams, { target })
      }
      toast.success(target === 'cloud' ? '对账表已保存到云盘' : '对账表已开始下载')
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '导出失败')
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={mode === 'customer' ? '客户对账' : '供应商对账'}
        description={
          mode === 'customer'
            ? '按客户汇总应收、应付和净未结余额。'
            : '按供应商汇总应收、应付和净未结余额。'
        }
        actions={
          <>
            <Button variant="outline" onClick={() => query.refetch()} disabled={query.isFetching}>
              <RefreshCwIcon className="size-4" aria-hidden="true" />
              刷新
            </Button>
            <Button variant="outline" onClick={() => handleExport('download')} disabled={query.isLoading}>
              <DownloadIcon className="size-4" aria-hidden="true" />
              导出
            </Button>
            <Button variant="outline" onClick={() => handleExport('cloud')} disabled={query.isLoading}>
              <SaveIcon className="size-4" aria-hidden="true" />
              保存到云盘
            </Button>
          </>
        }
      />

      <div className="grid gap-3 md:grid-cols-4">
        <SummaryCard label="对手方" value={`${stats.count} 个`} helper={`打开台账 ${stats.openLedgerCount} 笔`} />
        <SummaryCard
          label="净未结"
          value={<AmountDisplay value={stats.netOutstandingCents} negativeBehavior="allow" emphasis />}
          helper={netDirectionLabel(stats.netOutstandingCents)}
          tone={stats.netOutstandingCents === 0 ? 'success' : 'warning'}
        />
        <SummaryCard
          label="应收未结"
          value={<AmountDisplay value={stats.receivableOutstandingCents} emphasis />}
          helper="客户方向未收余额"
        />
        <SummaryCard
          label="应付未结"
          value={<AmountDisplay value={stats.payableOutstandingCents} emphasis />}
          helper="供应商方向未付余额"
        />
      </div>

      <form className="grid gap-3 rounded-xl border bg-card p-4 md:grid-cols-[1fr_auto]" onSubmit={handleSubmit}>
        <div className="space-y-1.5">
          <Label htmlFor={`${mode}-reconciliation-keyword`}>关键字</Label>
          <Input
            id={`${mode}-reconciliation-keyword`}
            value={keywordInput}
            onChange={(event) => setKeywordInput(event.target.value)}
            placeholder={mode === 'customer' ? '客户名称' : '供应商名称'}
          />
        </div>
        <div className="flex items-end">
          <Button type="submit" className="w-full">
            <SearchIcon className="size-4" aria-hidden="true" />
            查询
          </Button>
        </div>
      </form>

      {query.error ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : (
        <DataTable
          columns={columns}
          data={items}
          loading={query.isLoading}
          rowKey={(row) => row.counterparty_id || row.counterparty_name}
          paginated
          pageSize={20}
          density="compact"
          empty={
            <EmptyState
              title={mode === 'customer' ? '暂无客户对账数据' : '暂无供应商对账数据'}
              description="审核产生结算台账后，这里会自动汇总对账余额。"
              icon={<WalletCardsIcon className="size-6" aria-hidden="true" />}
            />
          }
        />
      )}
    </div>
  )
}

function SummaryCard({
  label,
  value,
  helper,
  tone = 'neutral',
}: {
  label: string
  value: ReactNode
  helper: string
  tone?: 'neutral' | 'warning' | 'success'
}) {
  return (
    <div
      data-tone={tone}
      className="rounded-xl border bg-card px-4 py-3 data-[tone=success]:border-success-500/30 data-[tone=success]:bg-success-50/40 data-[tone=warning]:border-warning-500/30 data-[tone=warning]:bg-warning-50/50"
    >
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-muted-foreground">{helper}</p>
    </div>
  )
}

interface ReconciliationStats {
  count: number
  openLedgerCount: number
  receivableOutstandingCents: number
  payableOutstandingCents: number
  netOutstandingCents: number
}

function summarizeReconciliation(rows: SettlementCounterpartySummary[]): ReconciliationStats {
  return rows.reduce(
    (acc, row) => {
      acc.openLedgerCount += row.open_ledger_count
      acc.receivableOutstandingCents += row.receivable_outstanding_cents
      acc.payableOutstandingCents += row.payable_outstanding_cents
      acc.netOutstandingCents += row.net_outstanding_cents
      return acc
    },
    {
      count: rows.length,
      openLedgerCount: 0,
      receivableOutstandingCents: 0,
      payableOutstandingCents: 0,
      netOutstandingCents: 0,
    },
  )
}

function netDirectionLabel(value: number): string {
  if (value > 0) return '客户方向净占用资金'
  if (value < 0) return '供应商方向净占用资金'
  return '应收应付已抵平'
}

function netAmountClass(value: number): string {
  if (value > 0) return 'text-danger-700'
  if (value < 0) return 'text-warning-700'
  return 'text-success-700'
}

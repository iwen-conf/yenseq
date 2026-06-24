import { useState, type FormEvent, type ReactNode } from 'react'
import { CheckCircle2Icon, RefreshCwIcon, SearchIcon, WalletCardsIcon } from 'lucide-react'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { formatDocumentType } from '@/lib/format'
import {
  usePayablesQuery,
  useReceivablesQuery,
  useRegisterSettlementTxMutation,
  useSettlementTransactionsQuery,
} from '@/lib/queries/settlement'
import type { SettlementLedger, SettlementTransaction } from '@/types/api'

const LEDGER_STATUS_MAP = {
  open: { label: '未结', tone: 'warning' as const },
  OPEN: { label: '未结', tone: 'warning' as const },
  partial: { label: '部分结算', tone: 'info' as const },
  PARTIAL: { label: '部分结算', tone: 'info' as const },
  closed: { label: '已结清', tone: 'success' as const },
  settled: { label: '已结清', tone: 'success' as const },
  SETTLED: { label: '已结清', tone: 'success' as const },
}

export function ReceivablesPage() {
  return <SettlementLedgerListPage mode="receivable" />
}

export function PayablesPage() {
  return <SettlementLedgerListPage mode="payable" />
}

function SettlementLedgerListPage({ mode }: { mode: 'receivable' | 'payable' }) {
  const [statusInput, setStatusInput] = useState('all')
  const [counterpartyInput, setCounterpartyInput] = useState('')
  const [filters, setFilters] = useState({ status: '', counterparty_name: '', limit: 300 })
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [txDialogOpen, setTxDialogOpen] = useState(false)
  const [txAmountInput, setTxAmountInput] = useState('')
  const [txDateInput, setTxDateInput] = useState(todayInputValue())
  const [txRemarkInput, setTxRemarkInput] = useState('')

  const receivablesQuery = useReceivablesQuery(filters, mode === 'receivable')
  const payablesQuery = usePayablesQuery(filters, mode === 'payable')
  const query = mode === 'receivable' ? receivablesQuery : payablesQuery
  const transactionsQuery = useSettlementTransactionsQuery(selectedId)
  const registerTxMutation = useRegisterSettlementTxMutation(mode)
  const ledgers = query.data ?? []
  const selectedLedger = ledgers.find((item) => item.id === selectedId) ?? null
  const stats = summarizeLedgers(ledgers)
  const txLabel = mode === 'receivable' ? '登记收款' : '登记付款'

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    setFilters({
      status: statusInput === 'all' ? '' : statusInput,
      counterparty_name: counterpartyInput.trim(),
      limit: 300,
    })
  }

  const openTxDialog = () => {
    if (!selectedLedger) return
    setTxAmountInput(formatCentsInput(selectedLedger.amount_outstanding_cents))
    setTxDateInput(todayInputValue())
    setTxRemarkInput('')
    setTxDialogOpen(true)
  }

  const handleRegisterTx = async (event: FormEvent) => {
    event.preventDefault()
    if (!selectedLedger) return
    const amountCents = parseCentsInput(txAmountInput)
    if (amountCents <= 0) {
      toast.error('登记金额必须大于 0')
      return
    }
    try {
      const payload = {
        amount_cents: amountCents,
        remark: txRemarkInput.trim(),
        attachments: [],
        ...(txDateInput ? { occurred_at: new Date(`${txDateInput}T00:00:00`).toISOString() } : {}),
      }
      await registerTxMutation.mutateAsync({
        ledgerId: selectedLedger.id,
        payload,
      })
      toast.success(`${txLabel}成功`)
      setTxDialogOpen(false)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : `${txLabel}失败`)
    }
  }

  const columns: DataTableColumn<SettlementLedger>[] = [
    {
      id: 'counterparty',
      header: mode === 'receivable' ? '客户' : '供应商',
      cell: (row) => (
        <div className="min-w-0">
          <p className="truncate font-medium">{row.counterparty_name || '-'}</p>
          <p className="truncate text-xs text-muted-foreground">{row.source_doc_no || row.source_doc_id}</p>
        </div>
      ),
    },
    {
      id: 'source',
      header: '源单',
      hideOnMobile: true,
      cell: (row) => (
        <div className="text-sm">
          <p>{formatDocumentType(row.source_doc_type)}</p>
          <p className="text-xs text-muted-foreground">{row.source_doc_no}</p>
        </div>
      ),
    },
    {
      id: 'occurred',
      header: '发生',
      hideOnMobile: true,
      cell: (row) => <DateTimeDisplay value={row.occurred_at} mode="date" />,
    },
    {
      id: 'due',
      header: '到期',
      hideOnMobile: true,
      cell: (row) => <DateTimeDisplay value={row.due_at} mode="date" />,
    },
    {
      id: 'due_amount',
      header: mode === 'receivable' ? '应收' : '应付',
      align: 'right',
      cell: (row) => <AmountDisplay value={row.amount_due_cents} />,
    },
    {
      id: 'settled',
      header: '已结',
      align: 'right',
      hideOnMobile: true,
      cell: (row) => <AmountDisplay value={row.amount_settled_cents} />,
    },
    {
      id: 'outstanding',
      header: '未结',
      align: 'right',
      cell: (row) => (
        <AmountDisplay
          value={row.amount_outstanding_cents}
          className={mode === 'receivable' ? 'font-semibold text-danger-700' : 'font-semibold text-warning-700'}
        />
      ),
    },
    {
      id: 'status',
      header: '状态',
      cell: (row) => <StatusPill status={row.status} map={LEDGER_STATUS_MAP} />,
    },
  ]

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={mode === 'receivable' ? '应收台账' : '应付台账'}
        description={
          mode === 'receivable'
            ? '跟踪客户应收、已收与未收余额。'
            : '跟踪供应商应付、已付与未付余额。'
        }
        actions={
          <Button variant="outline" onClick={() => query.refetch()} disabled={query.isFetching}>
            <RefreshCwIcon className="size-4" aria-hidden="true" />
            刷新
          </Button>
        }
      />

      <div className="grid gap-3 md:grid-cols-4">
        <SummaryCard label="台账数" value={`${stats.count} 笔`} helper={formatStatusBreakdown(stats)} />
        <SummaryCard
          label={mode === 'receivable' ? '应收未收' : '应付未付'}
          value={<AmountDisplay value={stats.outstandingCents} emphasis />}
          helper="当前筛选范围内仍未结清的余额"
          tone={stats.outstandingCents > 0 ? 'warning' : 'success'}
        />
        <SummaryCard
          label="已结金额"
          value={<AmountDisplay value={stats.settledCents} emphasis />}
          helper={`累计结算 ${stats.settlementRate}%`}
        />
        <SummaryCard
          label="结清率"
          value={`${stats.closedRate}%`}
          helper="按台账笔数计算，便于判断跟进压力"
          tone={stats.closedRate >= 80 ? 'success' : 'neutral'}
        />
      </div>

      <form className="grid gap-3 rounded-xl border bg-card p-4 md:grid-cols-[180px_1fr_auto]" onSubmit={handleSubmit}>
        <div className="space-y-1.5">
          <Label>状态</Label>
          <Select value={statusInput} onValueChange={setStatusInput}>
            <SelectTrigger aria-label="结算状态" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem value="OPEN">未结</SelectItem>
              <SelectItem value="PARTIAL">部分结算</SelectItem>
              <SelectItem value="SETTLED">已结清</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1.5">
          <Label htmlFor={`${mode}-counterparty`}>对手方</Label>
          <Input
            id={`${mode}-counterparty`}
            value={counterpartyInput}
            onChange={(event) => setCounterpartyInput(event.target.value)}
            placeholder={mode === 'receivable' ? '客户名称' : '供应商名称'}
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
          data={ledgers}
          loading={query.isLoading}
          rowKey={(row) => row.id}
          paginated
          pageSize={20}
          density="compact"
          selectedKey={selectedId ?? ''}
          onRowClick={(row) => setSelectedId(row.id)}
          empty={
            <EmptyState
              title={mode === 'receivable' ? '暂无应收台账' : '暂无应付台账'}
              description="审核采购或销售单据后，系统会自动生成对应结算台账。"
              icon={<WalletCardsIcon className="size-6" aria-hidden="true" />}
            />
          }
        />
      )}

      {selectedLedger ? (
        <section className="rounded-xl border bg-card p-4">
          <div className="mb-3 flex flex-col gap-1 md:flex-row md:items-center md:justify-between">
            <div>
              <h2 className="text-sm font-semibold">{selectedLedger.counterparty_name}</h2>
              <p className="text-xs text-muted-foreground">
                {formatDocumentType(selectedLedger.source_doc_type)} · {selectedLedger.source_doc_no}
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <StatusPill status={selectedLedger.status} map={LEDGER_STATUS_MAP} />
              <Button
                size="sm"
                onClick={openTxDialog}
                disabled={selectedLedger.amount_outstanding_cents <= 0 || normalizeLedgerStatus(selectedLedger.status) === 'closed'}
              >
                <CheckCircle2Icon className="size-4" aria-hidden="true" />
                {txLabel}
              </Button>
            </div>
          </div>
          <div className="mb-4 grid gap-2 md:grid-cols-3">
            <DetailMetric label={mode === 'receivable' ? '应收金额' : '应付金额'} value={selectedLedger.amount_due_cents} />
            <DetailMetric label="已结金额" value={selectedLedger.amount_settled_cents} />
            <DetailMetric
              label="未结余额"
              value={selectedLedger.amount_outstanding_cents}
              className={mode === 'receivable' ? 'text-danger-700' : 'text-warning-700'}
            />
          </div>
          <TransactionsList items={transactionsQuery.data ?? []} loading={transactionsQuery.isLoading} />
        </section>
      ) : null}

      <Dialog open={txDialogOpen} onOpenChange={setTxDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{txLabel}</DialogTitle>
            <DialogDescription>
              {selectedLedger
                ? `${selectedLedger.counterparty_name} · ${formatDocumentType(selectedLedger.source_doc_type)} ${selectedLedger.source_doc_no}`
                : ''}
            </DialogDescription>
          </DialogHeader>
          <form className="space-y-4" onSubmit={handleRegisterTx}>
            <div className="grid gap-3 md:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="settlement-tx-amount">金额（元）</Label>
                <Input
                  id="settlement-tx-amount"
                  inputMode="decimal"
                  value={txAmountInput}
                  onChange={(event) => setTxAmountInput(event.target.value)}
                  placeholder="0.00"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="settlement-tx-date">发生日期</Label>
                <Input
                  id="settlement-tx-date"
                  type="date"
                  value={txDateInput}
                  onChange={(event) => setTxDateInput(event.target.value)}
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="settlement-tx-remark">备注</Label>
              <Textarea
                id="settlement-tx-remark"
                value={txRemarkInput}
                onChange={(event) => setTxRemarkInput(event.target.value)}
                placeholder={mode === 'receivable' ? '收款凭证、转账备注等' : '付款凭证、转账备注等'}
              />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setTxDialogOpen(false)}>
                取消
              </Button>
              <Button type="submit" disabled={registerTxMutation.isPending}>
                {registerTxMutation.isPending ? '登记中...' : txLabel}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function TransactionsList({ items, loading }: { items: SettlementTransaction[]; loading: boolean }) {
  if (loading) return <div className="text-sm text-muted-foreground">正在加载流水...</div>
  if (items.length === 0) return <div className="text-sm text-muted-foreground">暂无收付款流水</div>
  return (
    <div className="space-y-2">
      {items.map((item) => (
        <div key={item.id} className="flex items-center justify-between rounded-md border bg-background px-3 py-2">
          <div>
            <p className="text-sm font-medium">{item.direction === 'RECEIPT' ? '收款' : '付款'}</p>
            <p className="text-xs text-muted-foreground">
              <DateTimeDisplay value={item.occurred_at} /> · {item.remark || '无备注'}
            </p>
          </div>
          <AmountDisplay value={item.amount_cents} />
        </div>
      ))}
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

function DetailMetric({
  label,
  value,
  className,
}: {
  label: string
  value: number
  className?: string
}) {
  return (
    <div className="rounded-lg border bg-background px-3 py-2">
      <p className="text-xs text-muted-foreground">{label}</p>
      <AmountDisplay value={value} emphasis {...(className ? { className } : {})} />
    </div>
  )
}

interface LedgerStats {
  count: number
  open: number
  partial: number
  closed: number
  dueCents: number
  settledCents: number
  outstandingCents: number
  settlementRate: number
  closedRate: number
}

function summarizeLedgers(rows: SettlementLedger[]): LedgerStats {
  const stats = rows.reduce(
    (acc, row) => {
      const status = normalizeLedgerStatus(row.status)
      if (status === 'closed') acc.closed += 1
      else if (status === 'partial') acc.partial += 1
      else acc.open += 1
      acc.dueCents += row.amount_due_cents
      acc.settledCents += row.amount_settled_cents
      acc.outstandingCents += row.amount_outstanding_cents
      return acc
    },
    {
      count: rows.length,
      open: 0,
      partial: 0,
      closed: 0,
      dueCents: 0,
      settledCents: 0,
      outstandingCents: 0,
      settlementRate: 0,
      closedRate: 0,
    },
  )
  stats.settlementRate = percent(stats.settledCents, stats.dueCents)
  stats.closedRate = percent(stats.closed, stats.count)
  return stats
}

function formatStatusBreakdown(stats: LedgerStats): string {
  if (stats.count === 0) return '暂无台账'
  return `未结 ${stats.open}，部分 ${stats.partial}，结清 ${stats.closed}`
}

function normalizeLedgerStatus(value: string): 'open' | 'partial' | 'closed' {
  const normalized = value.toUpperCase()
  if (normalized === 'CLOSED' || normalized === 'SETTLED') return 'closed'
  if (normalized === 'partial') return 'partial'
  if (normalized === 'PARTIAL') return 'partial'
  return 'open'
}

function percent(value: number, total: number): number {
  if (total <= 0) return 0
  return Math.round((value / total) * 100)
}

function formatCentsInput(value: number): string {
  return (value / 100).toFixed(2)
}

function parseCentsInput(value: string): number {
  const normalized = value.trim().replace(',', '.')
  if (!normalized) return 0
  const parsed = Number(normalized)
  if (!Number.isFinite(parsed)) return 0
  return Math.round(parsed * 100)
}

function todayInputValue(): string {
  return new Date().toISOString().slice(0, 10)
}

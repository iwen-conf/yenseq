import { useCallback, useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import {
  ArrowLeftIcon,
  CheckCircleIcon,
  ClipboardListIcon,
  DownloadIcon,
  FilePlusIcon,
  PlusIcon,
  RefreshCwIcon,
  SaveIcon,
  SearchIcon,
  SendIcon,
  Trash2Icon,
  WalletCardsIcon,
  XCircleIcon,
} from 'lucide-react'
import { toast } from 'sonner'

import { AmountDisplay } from '@/components/display/amount-display'
import { DateTimeDisplay } from '@/components/display/datetime-display'
import { StatusPill } from '@/components/display/status-pill'
import { DataTable, type DataTableColumn } from '@/components/data-table/data-table'
import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { documentsApi, type DocumentKind } from '@/lib/api/resources/documents'
import { getErrorMessage } from '@/lib/api/envelope'
import { useLiveSyncInvalidation } from '@/lib/hooks/use-live-sync'
import { useNavigate, useParams } from '@/lib/router'
import {
  useCreateDocumentMutation,
  useDocumentActionMutation,
  useDocumentQuery,
  useDocumentsQuery,
} from '@/lib/queries/documents'
import {
  useProductsQuery,
  useSupplierProductQuoteQuery,
  useSuppliersQuery,
} from '@/lib/queries/master-data'
import type {
  BusinessDocument,
  BusinessDocumentCreatePayload,
  BusinessDocumentLine,
  PriceDocumentLinePayload,
  Product,
  ReturnDocumentLinePayload,
  StockAdjustLinePayload,
  StockCountLinePayload,
} from '@/types/api'

interface DocumentPageConfig {
  kind: DocumentKind
  title: string
  description: string
  partyLabel: string
  createTitle: string
  detailPath?: string
}

const CONFIGS: Record<DocumentKind, DocumentPageConfig> = {
  'purchase-inbound': {
    kind: 'purchase-inbound',
    title: '采购入库',
    description: '跟踪供应商采购入库、审核、入账与库存增加。',
    partyLabel: '供应商',
    createTitle: '新建采购入库',
    detailPath: '/documents/purchase-inbounds',
  },
  'purchase-return': {
    kind: 'purchase-return',
    title: '采购退货',
    description: '基于已完成采购入库单创建退货，审核后扣减库存与应付。',
    partyLabel: '供应商',
    createTitle: '新建采购退货',
  },
  'sales-outbound': {
    kind: 'sales-outbound',
    title: '销售出库',
    description: '管理客户销售出库、审核扣减库存，并形成应收台账。',
    partyLabel: '客户',
    createTitle: '新建销售出库',
  },
  'sales-return': {
    kind: 'sales-return',
    title: '销售退货',
    description: '基于已完成销售出库单创建退货，审核后回补库存与应收。',
    partyLabel: '客户',
    createTitle: '新建销售退货',
  },
  'stock-count': {
    kind: 'stock-count',
    title: '盘点单',
    description: '记录实盘数量并在审核后生成库存差异调整。',
    partyLabel: '仓库',
    createTitle: '新建盘点单',
  },
  'stock-adjust': {
    kind: 'stock-adjust',
    title: '调整单',
    description: '处理库存报损、报溢和手工调整，保留审核留痕。',
    partyLabel: '仓库',
    createTitle: '新建调整单',
  },
}

const STATUS_MAP = {
  draft: { label: '草稿', tone: 'neutral' as const },
  pending_review: { label: '待审核', tone: 'warning' as const },
  completed: { label: '已完成', tone: 'success' as const },
  canceled: { label: '已作废', tone: 'danger' as const },
}

const STATUS_OPTIONS = [
  { value: 'all', label: '全部状态' },
  { value: 'DRAFT', label: '草稿' },
  { value: 'PENDING_REVIEW', label: '待审核' },
  { value: 'COMPLETED', label: '已完成' },
  { value: 'CANCELED', label: '已作废' },
]

export function PurchaseInboundPage() {
  return <DocumentListPage config={CONFIGS['purchase-inbound']} />
}

export function PurchaseInboundDetailPage() {
  return <DocumentDetailPage config={CONFIGS['purchase-inbound']} />
}

export function PurchaseReturnPage() {
  return <DocumentListPage config={CONFIGS['purchase-return']} />
}

export function SalesOutboundPage() {
  return <DocumentListPage config={CONFIGS['sales-outbound']} />
}

export function SalesReturnPage() {
  return <DocumentListPage config={CONFIGS['sales-return']} />
}

export function StockCountPage() {
  return <DocumentListPage config={CONFIGS['stock-count']} />
}

export function StockAdjustPage() {
  return <DocumentListPage config={CONFIGS['stock-adjust']} />
}

function DocumentListPage({ config }: { config: DocumentPageConfig }) {
  const navigate = useNavigate()
  const [status, setStatus] = useState('all')
  const [keyword, setKeyword] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [draftOpen, setDraftOpen] = useState(false)
  const [exporting, setExporting] = useState(false)

  const query = useDocumentsQuery(config.kind, {
    status: status === 'all' ? '' : status,
    limit: 300,
  })
  const detailQuery = useDocumentQuery(config.kind, selectedId)
  const submitMutation = useDocumentActionMutation(config.kind, 'submit')
  const approveMutation = useDocumentActionMutation(config.kind, 'approve')
  const cancelMutation = useDocumentActionMutation(config.kind, 'cancel')

  useLiveSyncInvalidation(() => {
    query.refetch()
    if (selectedId) detailQuery.refetch()
  })

  const documents = useMemo(() => query.data ?? [], [query.data])
  const filtered = useMemo(
    () => documents.filter((item) => matchesKeyword(item, keyword)),
    [documents, keyword],
  )
  const selectedFromList = documents.find((item) => item.id === selectedId) ?? null
  const selected = detailQuery.data ?? selectedFromList
  const openDocument = useCallback((id: string) => {
    if (config.detailPath) {
      navigate(`${config.detailPath}/${encodeURIComponent(id)}`)
      return
    }
    setSelectedId(id)
  }, [config.detailPath, navigate])

  const columns = useMemo<DataTableColumn<BusinessDocument>[]>(
    () => [
      {
        id: 'no',
        header: '单号',
        cell: (row) => (
          <button
            type="button"
            className="font-medium text-brand-600 hover:underline"
            onClick={(event) => {
              event.stopPropagation()
              openDocument(row.id)
            }}
          >
            {row.no}
          </button>
        ),
      },
      {
        id: 'party',
        header: config.partyLabel,
        cell: (row) => (
          <div className="min-w-0">
            <p className="truncate font-medium">{primaryName(row)}</p>
            <p className="truncate text-xs text-muted-foreground">{row.warehouse_name || row.warehouse_id}</p>
          </div>
        ),
      },
      {
        id: 'source',
        header: '源单',
        hideOnMobile: true,
        cell: (row) => sourceDocNo(row) || <span className="text-muted-foreground">-</span>,
      },
      {
        id: 'occurred',
        header: '业务日期',
        hideOnMobile: true,
        cell: (row) => <DateTimeDisplay value={row.occurred_at} mode="date" />,
      },
      {
        id: 'lines',
        header: '明细',
        align: 'right',
        hideOnMobile: true,
        cell: (row) => <span className="tabular-nums">{lineCount(row)}</span>,
      },
      {
        id: 'amount',
        header: config.kind.startsWith('stock-') ? '差异' : '金额',
        align: 'right',
        cell: (row) => amountCell(row),
      },
      {
        id: 'status',
        header: '状态',
        cell: (row) => <StatusPill status={row.status} map={STATUS_MAP} />,
      },
    ],
    [config.kind, config.partyLabel, openDocument],
  )

  const handleAction = async (action: 'submit' | 'approve' | 'cancel', id: string) => {
    const labels = {
      submit: '提交审核',
      approve: '审核通过',
      cancel: '作废',
    }
    try {
      const mutation =
        action === 'submit'
          ? submitMutation
          : action === 'approve'
            ? approveMutation
            : cancelMutation
      await mutation.mutateAsync(id)
      toast.success(`${labels[action]}已完成`)
      detailQuery.refetch()
    } catch (err) {
      toast.error(getErrorMessage(err, `${labels[action]}失败`))
    }
  }

  const handleExport = async (document: BusinessDocument, target: 'download' | 'cloud') => {
    setExporting(true)
    try {
      await documentsApi.export(config.kind, document.id, { target })
      toast.success(target === 'cloud' ? '单据已保存到云盘' : '导出已开始')
    } catch (err) {
      toast.error(getErrorMessage(err, target === 'cloud' ? '保存到云盘失败' : '导出失败'))
    } finally {
      setExporting(false)
    }
  }

  const busy =
    submitMutation.isPending ||
    approveMutation.isPending ||
    cancelMutation.isPending ||
    exporting

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title={config.title}
        description={config.description}
        actions={
          <>
            <Button variant="outline" onClick={() => query.refetch()} disabled={query.isFetching}>
              <RefreshCwIcon className={query.isFetching ? 'size-4 animate-spin' : 'size-4'} aria-hidden="true" />
              刷新
            </Button>
            <Button onClick={() => setDraftOpen(true)}>
              <FilePlusIcon className="size-4" aria-hidden="true" />
              新建单据
            </Button>
          </>
        }
      />

      <div className="grid gap-3 md:grid-cols-4">
        <SummaryCard label="当前列表" value={`${filtered.length} 张`} helper="当前筛选下的单据数量" />
        <SummaryCard label="待审核" value={`${countByStatus(documents, 'PENDING_REVIEW')} 张`} helper="需要主管处理的单据" />
        <SummaryCard label="已完成" value={`${countByStatus(documents, 'COMPLETED')} 张`} helper="已入账并影响库存/结算" />
        <SummaryCard label="总金额" value={sumAmount(documents)} helper="金额类单据汇总" />
      </div>

      <section className="grid gap-3 rounded-xl border bg-card p-4 md:grid-cols-[180px_1fr]">
        <div className="space-y-1.5">
          <Label>状态</Label>
          <Select value={status} onValueChange={setStatus}>
            <SelectTrigger aria-label="单据状态" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {STATUS_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1.5">
          <Label htmlFor={`${config.kind}-keyword`}>搜索</Label>
          <div className="relative">
            <SearchIcon className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              id={`${config.kind}-keyword`}
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
              className="pl-9"
              placeholder="单号 / 对手方 / 仓库 / 源单"
            />
          </div>
        </div>
      </section>

      {query.error ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : (
        <DataTable<BusinessDocument>
          columns={columns}
          data={filtered}
          loading={query.isLoading}
          rowKey={(row) => row.id}
          paginated
          pageSize={20}
          density="compact"
          selectedKey={config.detailPath ? '' : selectedId ?? ''}
          onRowClick={(row) => openDocument(row.id)}
          empty={
            <EmptyState
              title="暂无单据"
              description="当前筛选下没有匹配记录。"
              icon={<ClipboardListIcon className="size-6" aria-hidden="true" />}
            />
          }
        />
      )}

      {selected ? (
        <DocumentDetail
          document={selected}
          loading={detailQuery.isLoading}
          busy={busy}
          onSubmit={() => handleAction('submit', selected.id)}
          onApprove={() => handleAction('approve', selected.id)}
          onCancel={() => handleAction('cancel', selected.id)}
          onExport={() => handleExport(selected, 'download')}
          onSaveToCloud={() => handleExport(selected, 'cloud')}
        />
      ) : null}

      <DocumentDraftDialog
        open={draftOpen}
        onOpenChange={setDraftOpen}
        config={config}
        onCreated={(document) => {
          setDraftOpen(false)
          openDocument(document.id)
        }}
      />
    </div>
  )
}

function DocumentDetailPage({ config }: { config: DocumentPageConfig }) {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [exporting, setExporting] = useState(false)
  const detailQuery = useDocumentQuery(config.kind, id ?? null)
  const submitMutation = useDocumentActionMutation(config.kind, 'submit')
  const approveMutation = useDocumentActionMutation(config.kind, 'approve')
  const cancelMutation = useDocumentActionMutation(config.kind, 'cancel')

  useLiveSyncInvalidation(() => {
    detailQuery.refetch()
  })

  const handleAction = async (action: 'submit' | 'approve' | 'cancel', documentId: string) => {
    const labels = {
      submit: '提交审核',
      approve: '审核通过',
      cancel: '作废',
    }
    try {
      const mutation =
        action === 'submit'
          ? submitMutation
          : action === 'approve'
            ? approveMutation
            : cancelMutation
      await mutation.mutateAsync(documentId)
      toast.success(`${labels[action]}已完成`)
      detailQuery.refetch()
    } catch (err) {
      toast.error(getErrorMessage(err, `${labels[action]}失败`))
    }
  }

  const handleExport = async (document: BusinessDocument, target: 'download' | 'cloud') => {
    setExporting(true)
    try {
      await documentsApi.export(config.kind, document.id, { target })
      toast.success(target === 'cloud' ? '单据已保存到云盘' : '导出已开始')
    } catch (err) {
      toast.error(getErrorMessage(err, target === 'cloud' ? '保存到云盘失败' : '导出失败'))
    } finally {
      setExporting(false)
    }
  }

  const busy =
    submitMutation.isPending ||
    approveMutation.isPending ||
    cancelMutation.isPending ||
    exporting

  const title = detailQuery.data ? `${config.title}: ${detailQuery.data.no}` : `${config.title}详情`

  return (
    <div className="mx-auto flex w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title={
          <div className="flex min-w-0 items-center gap-2">
            <Button variant="ghost" size="icon" onClick={() => navigate(config.detailPath ?? '/documents/purchase-inbounds')}>
              <ArrowLeftIcon className="size-4" aria-hidden="true" />
            </Button>
            <span className="truncate">{title}</span>
          </div>
        }
        description="单据审核、导出和作废操作在当前详情页完成。"
        actions={
          <Button variant="outline" onClick={() => detailQuery.refetch()} disabled={detailQuery.isFetching}>
            <RefreshCwIcon className={detailQuery.isFetching ? 'size-4 animate-spin' : 'size-4'} aria-hidden="true" />
            刷新
          </Button>
        }
      />

      {detailQuery.error ? (
        <ErrorState error={detailQuery.error} onRetry={() => detailQuery.refetch()} />
      ) : detailQuery.isLoading ? (
        <section className="rounded-xl border bg-card p-6 text-sm text-muted-foreground">
          正在加载单据详情...
        </section>
      ) : detailQuery.data ? (
        <DocumentDetail
          document={detailQuery.data}
          loading={detailQuery.isLoading}
          busy={busy}
          onSubmit={() => handleAction('submit', detailQuery.data.id)}
          onApprove={() => handleAction('approve', detailQuery.data.id)}
          onCancel={() => handleAction('cancel', detailQuery.data.id)}
          onExport={() => handleExport(detailQuery.data, 'download')}
          onSaveToCloud={() => handleExport(detailQuery.data, 'cloud')}
        />
      ) : (
        <EmptyState
          title="未找到单据"
          description="该采购入库单不存在或已被删除。"
          icon={<ClipboardListIcon className="size-6" aria-hidden="true" />}
        />
      )}
    </div>
  )
}

function DocumentDetail({
  document,
  loading,
  busy,
  onSubmit,
  onApprove,
  onCancel,
  onExport,
  onSaveToCloud,
}: {
  document: BusinessDocument
  loading: boolean
  busy: boolean
  onSubmit: () => void
  onApprove: () => void
  onCancel: () => void
  onExport: () => void
  onSaveToCloud: () => void
}) {
  const navigate = useNavigate()
  const status = document.status.toUpperCase()
  const canSubmit = status === 'DRAFT'
  const canApprove = status === 'PENDING_REVIEW'
  const canCancel = status !== 'COMPLETED' && status !== 'CANCELED'
  const lines = document.lines ?? []
  const settlementPath = settlementPathForDocument(document)

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div className="min-w-0 space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="truncate text-base font-semibold">{document.no}</h2>
            <StatusPill status={document.status} map={STATUS_MAP} />
          </div>
          <p className="text-sm text-muted-foreground">
            {primaryName(document)} · {document.warehouse_name || document.warehouse_id}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" onClick={onExport} disabled={busy}>
            <DownloadIcon className="size-4" aria-hidden="true" />
            导出
          </Button>
          <Button variant="outline" onClick={onSaveToCloud} disabled={busy}>
            <SaveIcon className="size-4" aria-hidden="true" />
            保存到云盘
          </Button>
          {settlementPath ? (
            <Button variant="outline" onClick={() => navigate(settlementPath)} disabled={busy}>
              <WalletCardsIcon className="size-4" aria-hidden="true" />
              结算台账
            </Button>
          ) : null}
          {canCancel ? (
            <Button variant="outline" onClick={onCancel} disabled={busy}>
              <XCircleIcon className="size-4" aria-hidden="true" />
              作废
            </Button>
          ) : null}
          {canSubmit ? (
            <Button onClick={onSubmit} disabled={busy}>
              <SendIcon className="size-4" aria-hidden="true" />
              提交
            </Button>
          ) : null}
          {canApprove ? (
            <Button onClick={onApprove} disabled={busy}>
              <CheckCircleIcon className="size-4" aria-hidden="true" />
              审核通过
            </Button>
          ) : null}
        </div>
      </div>

      <div className="grid gap-3 md:grid-cols-4">
        <InfoItem label="业务日期" value={<DateTimeDisplay value={document.occurred_at} mode="date" />} />
        <InfoItem label="创建时间" value={<DateTimeDisplay value={document.created_at} />} />
        <InfoItem label="源单" value={sourceDocNo(document) || '-'} />
        <InfoItem label="金额/差异" value={amountCell(document)} />
      </div>

      {document.remark ? (
        <div className="mt-4 rounded-lg bg-muted/40 px-3 py-2 text-sm text-muted-foreground">
          {document.remark}
        </div>
      ) : null}

      <div className="mt-4">
        <h3 className="mb-2 text-sm font-semibold">明细</h3>
        {loading ? (
          <div className="text-sm text-muted-foreground">正在加载明细...</div>
        ) : lines.length === 0 ? (
          <div className="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">暂无明细</div>
        ) : (
          <div className="overflow-hidden rounded-lg border">
            <div className="grid grid-cols-[minmax(0,1.4fr)_100px_120px_120px] bg-muted/50 px-3 py-2 text-xs font-medium text-muted-foreground">
              <span>商品</span>
              <span className="text-right">数量</span>
              <span className="text-right">单价/快照</span>
              <span className="text-right">金额/差异</span>
            </div>
            {lines.map((line, index) => (
              <div
                key={line.id || index}
                className="grid grid-cols-[minmax(0,1.4fr)_100px_120px_120px] border-t px-3 py-2 text-sm"
              >
                <div className="min-w-0">
                  <p className="truncate font-medium">{line.product_name}</p>
                  {sourceLineId(line) ? (
                    <p className="truncate text-xs text-muted-foreground">源明细 {sourceLineId(line)}</p>
                  ) : null}
                </div>
                <span className="text-right tabular-nums">{lineQty(line)}</span>
                <span className="text-right tabular-nums">{lineUnit(line)}</span>
                <span className="text-right tabular-nums">{lineTotal(line)}</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}

interface DraftLine {
  id: string
  productId: string
  productName: string
  qty: string
  unitPrice: string
  countQty: string
  qtyDelta: string
  sourceLineId: string
}

interface DraftForm {
  partyId: string
  partyName: string
  sourceDocId: string
  reason: string
  occurredAt: string
  remark: string
  evidence: string
  lines: DraftLine[]
}

function DocumentDraftDialog({
  open,
  onOpenChange,
  config,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  config: DocumentPageConfig
  onCreated: (document: BusinessDocument) => void
}) {
  const [form, setForm] = useState<DraftForm>(() => initialDraftForm())
  const createMutation = useCreateDocumentMutation(config.kind)
  const canUseAgreementPrice = config.kind === 'purchase-inbound'
  const isReturn = config.kind === 'purchase-return' || config.kind === 'sales-return'
  const isStockCount = config.kind === 'stock-count'
  const isStockAdjust = config.kind === 'stock-adjust'
  const sourceKind = returnSourceKind(config.kind)
  const suppliersQuery = useSuppliersQuery({ limit: 300 }, { enabled: open && canUseAgreementPrice })
  const productsQuery = useProductsQuery({ limit: 300 }, { enabled: open && !isReturn })
  const sourceDocsQuery = useDocumentsQuery(
    sourceKind ?? 'purchase-inbound',
    { status: 'COMPLETED', limit: 300 },
    { enabled: open && Boolean(sourceKind) },
  )
  const sourceDetailQuery = useDocumentQuery(sourceKind ?? 'purchase-inbound', isReturn ? form.sourceDocId : null)
  const suppliers = suppliersQuery.data ?? []
  const products = productsQuery.data ?? []
  const sourceDocs = sourceDocsQuery.data ?? []

  useEffect(() => {
    if (open) setForm(initialDraftForm())
  }, [config.kind, open])

  useEffect(() => {
    if (!isReturn || !sourceDetailQuery.data) return
    const sourceLines = sourceDetailQuery.data.lines ?? []
    setForm((prev) => ({
      ...prev,
      lines: sourceLines.length > 0
        ? sourceLines.map((line) => ({
            id: `${line.id}-${Math.random().toString(36).slice(2)}`,
            productId: line.product_id,
            productName: line.product_name,
            qty: 'qty' in line ? String(line.qty) : '1',
            unitPrice: 'unit_price_cents' in line ? centsToYuan(line.unit_price_cents) : '0',
            countQty: '0',
            qtyDelta: '1',
            sourceLineId: line.id,
          }))
        : [createDraftLine()],
    }))
  }, [isReturn, sourceDetailQuery.data?.id])

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    const payload = buildPayload(config.kind, form)
    try {
      const document = await createMutation.mutateAsync(payload)
      toast.success('草稿已创建')
      onCreated(document as BusinessDocument)
    } catch (err) {
      toast.error(getErrorMessage(err, '创建草稿失败'))
    }
  }

  const updateLine = (id: string, patch: Partial<DraftLine>) => {
    setForm((prev) => ({
      ...prev,
      lines: prev.lines.map((line) => (line.id === id ? { ...line, ...patch } : line)),
    }))
  }

  const addLine = () => {
    setForm((prev) => ({ ...prev, lines: [...prev.lines, createDraftLine()] }))
  }

  const removeLine = (id: string) => {
    setForm((prev) => ({
      ...prev,
      lines: prev.lines.length > 1 ? prev.lines.filter((line) => line.id !== id) : prev.lines,
    }))
  }

  const needsParty = config.kind === 'purchase-inbound' || config.kind === 'sales-outbound'

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[92vh] overflow-y-auto sm:max-w-4xl">
        <DialogHeader>
          <DialogTitle>{config.createTitle}</DialogTitle>
          <DialogDescription>创建草稿后可在列表中提交、审核或导出。</DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="grid gap-3 md:grid-cols-3">
            {needsParty && canUseAgreementPrice ? (
              <div className="space-y-1.5">
                <Label htmlFor={`${config.kind}-party`}>{config.partyLabel}</Label>
                <Select
                  value={form.partyId}
                  onValueChange={(value) => {
                    const supplier = suppliers.find((item) => item.id === value)
                    setForm((prev) => ({
                      ...prev,
                      partyId: value,
                      partyName: supplier?.name ?? '',
                      lines: prev.lines.map((line) => ({ ...line, unitPrice: '' })),
                    }))
                  }}
                >
                  <SelectTrigger id={`${config.kind}-party`} className="w-full">
                    <SelectValue placeholder={`选择${config.partyLabel}`} />
                  </SelectTrigger>
                  <SelectContent>
                    {suppliers.map((supplier) => (
                      <SelectItem key={supplier.id} value={supplier.id}>
                        {supplier.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            ) : needsParty ? (
              <div className="space-y-1.5">
                <Label htmlFor={`${config.kind}-party`}>{config.partyLabel}</Label>
                <Input
                  id={`${config.kind}-party`}
                  value={form.partyName}
                  onChange={(event) => setForm((prev) => ({ ...prev, partyName: event.target.value }))}
                  required
                />
              </div>
            ) : null}
            {isReturn ? (
              <div className="space-y-1.5">
                <Label htmlFor={`${config.kind}-source`}>源单</Label>
                <Select
                  value={form.sourceDocId}
                  onValueChange={(value) => setForm((prev) => ({ ...prev, sourceDocId: value, lines: [] }))}
                >
                  <SelectTrigger id={`${config.kind}-source`} className="w-full">
                    <SelectValue placeholder={`选择已完成${sourceKind === 'purchase-inbound' ? '采购入库' : '销售出库'}单`} />
                  </SelectTrigger>
                  <SelectContent>
                    {sourceDocs.map((document) => (
                      <SelectItem key={document.id} value={document.id}>
                        {document.no} · {primaryName(document)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            ) : null}
            {isStockAdjust ? (
              <div className="space-y-1.5">
                <Label htmlFor={`${config.kind}-reason`}>调整原因</Label>
                <Input
                  id={`${config.kind}-reason`}
                  value={form.reason}
                  onChange={(event) => setForm((prev) => ({ ...prev, reason: event.target.value }))}
                  required
                />
              </div>
            ) : null}
            <div className="space-y-1.5">
              <Label htmlFor={`${config.kind}-occurred`}>业务日期</Label>
              <Input
                id={`${config.kind}-occurred`}
                type="date"
                value={form.occurredAt}
                onChange={(event) => setForm((prev) => ({ ...prev, occurredAt: event.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor={`${config.kind}-evidence`}>附件引用</Label>
              <Input
                id={`${config.kind}-evidence`}
                value={form.evidence}
                onChange={(event) => setForm((prev) => ({ ...prev, evidence: event.target.value }))}
                placeholder="逗号分隔"
              />
            </div>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <Label>商品明细</Label>
              <Button type="button" size="sm" variant="outline" onClick={addLine}>
                <PlusIcon className="size-4" aria-hidden="true" />
                添加
              </Button>
            </div>
            <div className="space-y-2">
              {form.lines.map((line, index) => (
                <div
                  key={line.id}
                  className="grid gap-2 rounded-lg border bg-background p-3 md:grid-cols-[minmax(0,1fr)_120px_120px_auto]"
                >
                  {isReturn ? (
                    <div className="space-y-1.5">
                      <Label>源单商品</Label>
                      <div className="min-h-9 rounded-md border bg-muted/35 px-3 py-2 text-sm">
                        <p className="truncate font-medium">{line.productName || '-'}</p>
                        <p className="truncate text-xs text-muted-foreground">源明细 {line.sourceLineId}</p>
                      </div>
                    </div>
                  ) : canUseAgreementPrice ? (
                    <PurchaseInboundDraftProductField
                      line={line}
                      products={products}
                      supplierId={form.partyId}
                      updateLine={updateLine}
                    />
                  ) : (
                    <DocumentDraftProductField
                      line={line}
                      products={products}
                      documentKind={config.kind}
                      updateLine={updateLine}
                    />
                  )}
                  <div className="space-y-1.5">
                    <Label htmlFor={`${line.id}-qty`}>
                      {isStockCount ? '实盘' : isStockAdjust ? '调整数' : '数量'}
                    </Label>
                    <Input
                      id={`${line.id}-qty`}
                      type="number"
                      step="1"
                      value={isStockCount ? line.countQty : isStockAdjust ? line.qtyDelta : line.qty}
                      onChange={(event) => {
                        const value = event.target.value
                        if (isStockCount) updateLine(line.id, { countQty: value })
                        else if (isStockAdjust) updateLine(line.id, { qtyDelta: value })
                        else updateLine(line.id, { qty: value })
                      }}
                      required
                    />
                  </div>
                  {!isReturn && !isStockCount && !isStockAdjust ? (
                    <div className="space-y-1.5">
                      <Label htmlFor={`${line.id}-price`}>单价</Label>
                      <Input
                        id={`${line.id}-price`}
                        type="number"
                        step="0.01"
                        min="0"
                        value={line.unitPrice}
                        onChange={(event) => updateLine(line.id, { unitPrice: event.target.value })}
                        required
                      />
                    </div>
                  ) : (
                    <div className="hidden md:block" />
                  )}
                  <div className="flex items-end justify-end">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => removeLine(line.id)}
                      disabled={form.lines.length === 1}
                      aria-label={`删除第 ${index + 1} 行`}
                    >
                      <Trash2Icon className="size-4" aria-hidden="true" />
                    </Button>
                  </div>
                </div>
              ))}
              {form.lines.length === 0 ? (
                <div className="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
                  {isReturn ? '选择源单后会自动带出可退商品明细。' : '暂无商品明细。'}
                </div>
              ) : null}
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor={`${config.kind}-remark`}>备注</Label>
            <Textarea
              id={`${config.kind}-remark`}
              value={form.remark}
              onChange={(event) => setForm((prev) => ({ ...prev, remark: event.target.value }))}
              rows={3}
            />
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="submit" disabled={createMutation.isPending}>
              <FilePlusIcon className="size-4" aria-hidden="true" />
              创建草稿
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function PurchaseInboundDraftProductField({
  line,
  products,
  supplierId,
  updateLine,
}: {
  line: DraftLine
  products: Product[]
  supplierId: string
  updateLine: (id: string, patch: Partial<DraftLine>) => void
}) {
  const quoteQuery = useSupplierProductQuoteQuery(supplierId || undefined, line.productId || undefined, {
    enabled: Boolean(supplierId && line.productId),
  })

  useEffect(() => {
    const quote = quoteQuery.data
    if (!quote) return
    if (line.unitPrice && line.unitPrice !== '0') return
    updateLine(line.id, { unitPrice: centsToYuan(quote.price_cents) || '0' })
  }, [line.id, line.unitPrice, quoteQuery.data, updateLine])

  return (
    <div className="space-y-1.5">
      <Label htmlFor={`${line.id}-product`}>商品</Label>
      <Select
        value={line.productId}
        onValueChange={(value) => {
          const product = products.find((item) => item.id === value)
          updateLine(line.id, {
            productId: value,
            productName: product?.name ?? '',
            unitPrice: '',
          })
        }}
      >
        <SelectTrigger id={`${line.id}-product`} className="w-full">
          <SelectValue placeholder="选择商品" />
        </SelectTrigger>
        <SelectContent>
          {products.map((product) => (
            <SelectItem key={product.id} value={product.id}>
              {product.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {quoteQuery.data ? (
        <p className="text-xs text-muted-foreground">
          协议价 <AmountDisplay value={quoteQuery.data.price_cents} />，
          起订 <span className="tabular-nums">{quoteQuery.data.min_order_qty || 0}</span>，
          交期 <span className="tabular-nums">{quoteQuery.data.lead_days || 0}</span> 天
        </p>
      ) : null}
    </div>
  )
}

function DocumentDraftProductField({
  line,
  products,
  documentKind,
  updateLine,
}: {
  line: DraftLine
  products: Product[]
  documentKind: DocumentKind
  updateLine: (id: string, patch: Partial<DraftLine>) => void
}) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={`${line.id}-product`}>商品</Label>
      <Select
        value={line.productId}
        onValueChange={(value) => {
          const product = products.find((item) => item.id === value)
          updateLine(line.id, {
            productId: value,
            productName: product?.name ?? '',
            unitPrice: defaultPriceForKind(product, documentKind),
          })
        }}
      >
        <SelectTrigger id={`${line.id}-product`} className="w-full">
          <SelectValue placeholder="选择商品" />
        </SelectTrigger>
        <SelectContent>
          {products.map((product) => (
            <SelectItem key={product.id} value={product.id}>
              {product.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

function defaultPriceForKind(product: Product | undefined, kind: DocumentKind): string {
  if (!product) return ''
  if (kind === 'sales-outbound') return centsToYuan(product.default_sale_price_cents)
  if (kind === 'purchase-inbound') return centsToYuan(product.default_purchase_price_cents)
  return '0'
}

function SummaryCard({ label, value, helper }: { label: string; value: ReactNode; helper: string }) {
  return (
    <div className="rounded-xl border bg-card px-4 py-3">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-muted-foreground">{helper}</p>
    </div>
  )
}

function InfoItem({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="rounded-lg bg-muted/35 px-3 py-2">
      <p className="text-xs text-muted-foreground">{label}</p>
      <div className="mt-1 text-sm font-medium">{value}</div>
    </div>
  )
}

function initialDraftForm(): DraftForm {
  return {
    partyId: '',
    partyName: '',
    sourceDocId: '',
    reason: '',
    occurredAt: '',
    remark: '',
    evidence: '',
    lines: [createDraftLine()],
  }
}

function createDraftLine(): DraftLine {
  return {
    id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
    productId: '',
    productName: '',
    qty: '1',
    unitPrice: '0',
    countQty: '0',
    qtyDelta: '1',
    sourceLineId: '',
  }
}

function buildPayload(kind: DocumentKind, form: DraftForm): BusinessDocumentCreatePayload {
  const occurredAt = form.occurredAt ? new Date(`${form.occurredAt}T00:00:00`).toISOString() : ''
  const attachments = form.evidence
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
  const base = {
    remark: form.remark.trim(),
    ...(occurredAt ? { occurred_at: occurredAt } : {}),
  }

  if (kind === 'purchase-inbound') {
    return {
      ...base,
      supplier_name: form.partyName.trim(),
      ...(attachments.length > 0 ? { evidence_attachments: attachments } : {}),
      lines: form.lines.map((line): PriceDocumentLinePayload => ({
        ...(line.productId ? { product_id: line.productId } : {}),
        product_name: line.productName.trim(),
        qty: toInt(line.qty),
        unit_price_cents: yuanToCents(line.unitPrice),
      })),
    }
  }
  if (kind === 'sales-outbound') {
    return {
      ...base,
      customer_name: form.partyName.trim(),
      lines: form.lines.map((line): PriceDocumentLinePayload => ({
        ...(line.productId ? { product_id: line.productId } : {}),
        product_name: line.productName.trim(),
        qty: toInt(line.qty),
        unit_price_cents: yuanToCents(line.unitPrice),
      })),
    }
  }
  if (kind === 'purchase-return' || kind === 'sales-return') {
    const payload = {
      ...base,
      source_doc_id: form.sourceDocId.trim(),
      lines: form.lines.map((line): ReturnDocumentLinePayload => ({
        source_line_id: line.sourceLineId.trim(),
        qty: toInt(line.qty),
      })),
    }
    return payload
  }
  if (kind === 'stock-count') {
    return {
      ...base,
      ...(attachments.length > 0 ? { evidence_attachments: attachments } : {}),
      lines: form.lines.map((line): StockCountLinePayload => ({
        ...(line.productId ? { product_id: line.productId } : {}),
        product_name: line.productName.trim(),
        count_qty: toInt(line.countQty),
      })),
    }
  }
  return {
    ...base,
    reason: form.reason.trim(),
    ...(attachments.length > 0 ? { evidence_attachments: attachments } : {}),
    lines: form.lines.map((line): StockAdjustLinePayload => ({
      ...(line.productId ? { product_id: line.productId } : {}),
      product_name: line.productName.trim(),
      qty_delta: toInt(line.qtyDelta),
    })),
  }
}

function returnSourceKind(kind: DocumentKind): DocumentKind | null {
  if (kind === 'purchase-return') return 'purchase-inbound'
  if (kind === 'sales-return') return 'sales-outbound'
  return null
}

function matchesKeyword(document: BusinessDocument, keyword: string): boolean {
  const q = keyword.trim().toLowerCase()
  if (!q) return true
  return [
    document.no,
    primaryName(document),
    document.warehouse_name,
    sourceDocNo(document),
    'reason' in document ? document.reason : '',
    document.remark,
  ]
    .join(' ')
    .toLowerCase()
    .includes(q)
}

function primaryName(document: BusinessDocument): string {
  if ('supplier_name' in document) return document.supplier_name || '-'
  if ('customer_name' in document) return document.customer_name || '-'
  if ('reason' in document && document.reason) return document.reason
  return document.warehouse_name || document.warehouse_id || '-'
}

function sourceDocNo(document: BusinessDocument): string {
  return 'source_doc_no' in document ? document.source_doc_no : ''
}

function settlementPathForDocument(document: BusinessDocument): string {
  if ('supplier_name' in document) return '/settlement/payables'
  if ('customer_name' in document) return '/settlement/receivables'
  return ''
}

function lineCount(document: BusinessDocument): number {
  return document.lines?.length ?? 0
}

function countByStatus(rows: BusinessDocument[], status: string): number {
  return rows.filter((row) => row.status.toUpperCase() === status).length
}

function sumAmount(rows: BusinessDocument[]): ReactNode {
  const total = rows.reduce((sum, row) => sum + ('amount_total_cents' in row ? row.amount_total_cents : 0), 0)
  return total > 0 ? <AmountDisplay value={total} emphasis /> : '-'
}

function amountCell(document: BusinessDocument): ReactNode {
  if ('amount_total_cents' in document) return <AmountDisplay value={document.amount_total_cents} />
  if ('lines' in document && document.lines && document.lines.length > 0) {
    const total = document.lines.reduce((sum, line) => sum + stockDifference(line), 0)
    return <span className="tabular-nums">{total}</span>
  }
  return '-'
}

function stockDifference(line: BusinessDocumentLine): number {
  if ('difference_qty' in line) return line.difference_qty
  if ('qty_delta' in line) return line.qty_delta
  return 0
}

function sourceLineId(line: BusinessDocumentLine): string {
  return 'source_line_id' in line ? line.source_line_id : ''
}

function lineQty(line: BusinessDocumentLine): ReactNode {
  if ('qty' in line) return line.qty
  if ('count_qty' in line) return line.count_qty
  if ('qty_delta' in line) return line.qty_delta
  return '-'
}

function lineUnit(line: BusinessDocumentLine): ReactNode {
  if ('unit_price_cents' in line) return <AmountDisplay value={line.unit_price_cents} />
  if ('snapshot_qty' in line) return line.snapshot_qty
  return '-'
}

function lineTotal(line: BusinessDocumentLine): ReactNode {
  if ('line_total_cents' in line) return <AmountDisplay value={line.line_total_cents} />
  if ('difference_qty' in line) return line.difference_qty
  if ('qty_delta' in line) return line.qty_delta
  return '-'
}

function toInt(value: string): number {
  const parsed = Number.parseInt(value, 10)
  return Number.isFinite(parsed) ? parsed : 0
}

function yuanToCents(value: string): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? Math.round(parsed * 100) : 0
}

function centsToYuan(value: number): string {
  if (!Number.isFinite(value)) return ''
  return (value / 100).toFixed(2).replace(/\.00$/, '')
}

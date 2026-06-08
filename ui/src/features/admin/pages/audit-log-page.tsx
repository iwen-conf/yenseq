import { useState, type FormEvent } from 'react'
import { FileClockIcon, RefreshCwIcon, SearchIcon } from 'lucide-react'

import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { canonicalBusinessObjectType, formatBusinessObjectType } from '@/lib/format'
import { useAuditLogsQuery } from '@/lib/queries/admin'
import type { AuditLog } from '@/types/api'
import { AUDIT_ACTION_LABELS } from '../admin-metadata'

export function AuditLogPage() {
  const [docTypeInput, setDocTypeInput] = useState('')
  const [docIdInput, setDocIdInput] = useState('')
  const [actorInput, setActorInput] = useState('')
  const [filters, setFilters] = useState({ doc_type: '', doc_id: '', actor_id: '', limit: 200 })
  const logsQuery = useAuditLogsQuery(filters)

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    setFilters({
      doc_type: canonicalBusinessObjectType(docTypeInput),
      doc_id: docIdInput.trim(),
      actor_id: actorInput.trim(),
      limit: 200,
    })
  }

  const logs = logsQuery.data ?? []
  const userActionCount = logs.filter((item) => item.doc_type === 'User').length
  const documentActionCount = logs.filter((item) => item.doc_type !== 'User').length

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="审计日志"
        description="追踪成员、单据、结算和资产相关的关键操作，便于回溯责任与异常。"
        actions={
          <Button variant="outline" onClick={() => logsQuery.refetch()} disabled={logsQuery.isFetching}>
            <RefreshCwIcon className="size-4" aria-hidden="true" />
            刷新
          </Button>
        }
      />

      <div className="grid gap-3 md:grid-cols-3">
        <SummaryCard label="当前列表" value={`${logs.length} 条`} helper="最多展示最近 200 条记录" />
        <SummaryCard label="成员操作" value={`${userActionCount} 条`} helper="创建、角色、状态和密码相关变更" />
        <SummaryCard label="业务操作" value={`${documentActionCount} 条`} helper="单据、资产、结算等业务事件" />
      </div>

      <form className="grid gap-3 rounded-xl border bg-card p-4 md:grid-cols-[1fr_1fr_1fr_auto]" onSubmit={handleSubmit}>
        <div className="space-y-1.5">
          <Label htmlFor="audit-doc-type">对象类型</Label>
          <Input
            id="audit-doc-type"
            value={docTypeInput}
            onChange={(event) => setDocTypeInput(event.target.value)}
            placeholder="成员账号 / 采购入库"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="audit-doc-id">对象 ID</Label>
          <Input
            id="audit-doc-id"
            value={docIdInput}
            onChange={(event) => setDocIdInput(event.target.value)}
            placeholder="用户 ID 或单据 ID"
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="audit-actor-id">操作者</Label>
          <Input
            id="audit-actor-id"
            value={actorInput}
            onChange={(event) => setActorInput(event.target.value)}
            placeholder="操作者 ID"
          />
        </div>
        <div className="flex items-end">
          <Button type="submit" className="w-full">
            <SearchIcon className="size-4" aria-hidden="true" />
            查询
          </Button>
        </div>
      </form>

      {logsQuery.isLoading ? (
        <div className="grid gap-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <Skeleton key={index} className="h-28 rounded-xl" />
          ))}
        </div>
      ) : logsQuery.error ? (
        <ErrorState error={logsQuery.error} onRetry={() => logsQuery.refetch()} />
      ) : logs.length === 0 ? (
        <EmptyState
          title="暂无审计记录"
          description="创建成员、审核单据或登记收付款后，这里会显示操作流水。"
          icon={<FileClockIcon className="size-6" aria-hidden="true" />}
        />
      ) : (
        <div className="grid gap-3">
          {logs.map((log) => (
            <AuditLogCard key={log.id} log={log} />
          ))}
        </div>
      )}
    </div>
  )
}

function AuditLogCard({ log }: { log: AuditLog }) {
  const actionLabel = AUDIT_ACTION_LABELS[log.action] ?? log.action
  const subject = subjectLabel(log)
  const actor = actorLabel(log)
  return (
    <article className="rounded-xl border bg-card p-4 shadow-xs">
      <div className="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
        <div className="min-w-0 space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-sm font-semibold">{actionLabel}</h2>
            <Badge variant="outline">{formatBusinessObjectType(log.doc_type)}</Badge>
          </div>
          <p className="truncate text-sm text-muted-foreground">{subject}</p>
          <p className="text-xs text-muted-foreground">
            操作者 {actor} · {formatDate(log.created_at)}
          </p>
        </div>
        {log.detail ? (
          <pre className="max-h-24 w-full overflow-auto rounded-md bg-muted/50 p-2 text-xs text-muted-foreground md:w-[360px]">
            {formatDetail(log.detail)}
          </pre>
        ) : null}
      </div>
    </article>
  )
}

function actorLabel(log: AuditLog): string {
  return log.actor_name || log.actor_id || '-'
}

function SummaryCard({ label, value, helper }: { label: string; value: string; helper: string }) {
  return (
    <div className="rounded-xl border bg-card px-4 py-3">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-muted-foreground">{helper}</p>
    </div>
  )
}

function subjectLabel(log: AuditLog): string {
  if (log.doc_type === 'User') {
    return `成员账号 · ${log.doc_no || log.doc_id}`
  }
  const docType = formatBusinessObjectType(log.doc_type)
  const primary = log.doc_no || log.doc_id
  if (!log.doc_id || log.doc_id === primary) return `${docType} · ${primary}`
  return `${docType} · ${primary} · ${log.doc_id}`
}

function formatDetail(detail: unknown): string {
  if (typeof detail === 'string') return detail
  try {
    return JSON.stringify(detail, null, 2)
  } catch {
    return String(detail)
  }
}

function formatDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

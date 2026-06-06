import { useMemo, useState, type FormEvent } from 'react'
import {
  BotIcon,
  CheckCircleIcon,
  ClipboardListIcon,
  Loader2Icon,
  RotateCcwIcon,
  SendIcon,
  SparklesIcon,
  UserIcon,
  XCircleIcon,
} from 'lucide-react'
import { Link } from '@/lib/router'
import { toast } from 'sonner'

import { StatusPill } from '@/components/display/status-pill'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getErrorMessage } from '@/lib/api/envelope'
import type {
  ConversationCommitResult,
  ConversationDraft,
  ConversationOption,
} from '@/lib/api/resources/conversations'
import {
  useCancelConversationMutation,
  useCommitConversationMutation,
  useCreateConversationMutation,
  useSendConversationMessageMutation,
} from '@/lib/queries/conversations'

interface ChatMessage {
  id: string
  role: 'assistant' | 'user'
  text: string
  options?: ConversationOption[]
}

const SUGGESTIONS = [
  '采购入库 可乐 24 3.2',
  '销售出库 纸巾 10 12.5',
  '盘点 可乐 68',
  '调整 可乐 -5',
  '查采购待审核单据',
]

const DOC_ROUTES: Record<string, string> = {
  purchase_inbound: '/documents/purchase-inbounds',
  purchase_return: '/documents/purchase-returns',
  sales_outbound: '/documents/sales-outbounds',
  sales_return: '/documents/sales-returns',
  stock_count: '/documents/stock-counts',
  stock_adjust: '/documents/stock-adjusts',
}

const DOC_LABELS: Record<string, string> = {
  purchase_inbound: '采购入库',
  purchase_return: '采购退货',
  sales_outbound: '销售出库',
  sales_return: '销售退货',
  stock_count: '盘点单',
  stock_adjust: '调整单',
}

export function ChatPage() {
  const [conversationId, setConversationId] = useState<string | null>(null)
  const [input, setInput] = useState('')
  const [messages, setMessages] = useState<ChatMessage[]>([
    {
      id: 'welcome',
      role: 'assistant',
      text: '可以直接录入入库、出库、退货、盘点和调整，也可以查询库存或单据。',
    },
  ])
  const [draft, setDraft] = useState<ConversationDraft | null>(null)
  const [result, setResult] = useState<ConversationCommitResult | null>(null)

  const createConversation = useCreateConversationMutation()
  const sendMessage = useSendConversationMessageMutation()
  const commitConversation = useCommitConversationMutation()
  const cancelConversation = useCancelConversationMutation()

  const busy =
    createConversation.isPending ||
    sendMessage.isPending ||
    commitConversation.isPending ||
    cancelConversation.isPending

  const canCommit = Boolean(conversationId && draft?.intent && !result)
  const route = result ? DOC_ROUTES[result.doc_type] : ''

  const latestOptions = useMemo(() => {
    for (let index = messages.length - 1; index >= 0; index -= 1) {
      const message = messages[index]
      if (message?.role === 'assistant' && message.options && message.options.length > 0) {
        return message.options
      }
    }
    return []
  }, [messages])

  const ensureConversation = async (): Promise<string> => {
    if (conversationId) return conversationId
    const created = await createConversation.mutateAsync()
    setConversationId(created.conversation_id)
    return created.conversation_id
  }

  const submitText = async (text: string) => {
    const trimmed = text.trim()
    if (!trimmed || busy) return
    setInput('')
    setResult(null)
    setMessages((prev) => [...prev, { id: createLocalId(), role: 'user', text: trimmed }])
    try {
      const id = await ensureConversation()
      const data = await sendMessage.mutateAsync({ conversationId: id, text: trimmed })
      setDraft(data.draft)
      setMessages((prev) => [
        ...prev,
        data.reply.options
          ? {
              id: createLocalId(),
              role: 'assistant',
              text: data.reply.text,
              options: data.reply.options,
            }
          : {
              id: createLocalId(),
              role: 'assistant',
              text: data.reply.text,
            },
      ])
    } catch (err) {
      toast.error(getErrorMessage(err, '发送失败'))
      setMessages((prev) => [
        ...prev,
        { id: createLocalId(), role: 'assistant', text: getErrorMessage(err, '发送失败') },
      ])
    }
  }

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    submitText(input)
  }

  const handleCommit = async () => {
    if (!conversationId) return
    try {
      const committed = await commitConversation.mutateAsync(conversationId)
      setResult(committed)
      setMessages((prev) => [
        ...prev,
        {
          id: createLocalId(),
          role: 'assistant',
          text: `${DOC_LABELS[committed.doc_type] ?? '单据'} ${committed.doc_no} 已生成。`,
        },
      ])
      toast.success('单据已生成')
    } catch (err) {
      toast.error(getErrorMessage(err, '提交失败'))
    }
  }

  const handleReset = async () => {
    const currentId = conversationId
    setConversationId(null)
    setDraft(null)
    setResult(null)
    setInput('')
    setMessages([
      {
        id: createLocalId(),
        role: 'assistant',
        text: '新会话已准备好。',
      },
    ])
    if (currentId) {
      try {
        await cancelConversation.mutateAsync(currentId)
      } catch {
        // Local reset is enough for the user-facing flow.
      }
    }
  }

  return (
    <div className="mx-auto flex h-full w-full max-w-screen-2xl flex-col gap-6">
      <PageHeader
        title="快速录单"
        description="用自然语言完成业务录入、查询和单据提交。"
        actions={
          <>
            <Button variant="outline" onClick={handleReset} disabled={busy}>
              <RotateCcwIcon className="size-4" aria-hidden="true" />
              重新开始
            </Button>
            <Button onClick={handleCommit} disabled={!canCommit || busy}>
              {commitConversation.isPending ? (
                <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
              ) : (
                <CheckCircleIcon className="size-4" aria-hidden="true" />
              )}
              提交生成单据
            </Button>
          </>
        }
      />

      <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,1fr)_360px]">
        <section className="flex min-h-[560px] flex-col rounded-xl border bg-card">
          <div className="flex-1 space-y-4 overflow-y-auto p-4">
            {messages.map((message) => (
              <MessageBubble key={message.id} message={message} onOptionClick={submitText} disabled={busy} />
            ))}
          </div>

          {latestOptions.length > 0 ? (
            <div className="flex flex-wrap gap-2 border-t px-4 py-3">
              {latestOptions.map((option) => (
                <Button
                  key={option.id}
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => submitText(option.label)}
                  disabled={busy}
                >
                  {option.label}
                </Button>
              ))}
            </div>
          ) : null}

          <div className="border-t p-4">
            <form className="flex gap-2" onSubmit={handleSubmit}>
              <Input
                value={input}
                onChange={(event) => setInput(event.target.value)}
                placeholder="输入录单内容"
                disabled={busy}
                className="h-11"
              />
              <Button type="submit" disabled={busy || !input.trim()} className="h-11">
                {sendMessage.isPending ? (
                  <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                ) : (
                  <SendIcon className="size-4" aria-hidden="true" />
                )}
                发送
              </Button>
            </form>
            <div className="mt-3 flex flex-wrap gap-2">
              {SUGGESTIONS.map((suggestion) => (
                <button
                  key={suggestion}
                  type="button"
                  className="rounded-md border bg-background px-2.5 py-1.5 text-xs text-muted-foreground hover:bg-muted"
                  onClick={() => submitText(suggestion)}
                  disabled={busy}
                >
                  {suggestion}
                </button>
              ))}
            </div>
          </div>
        </section>

        <aside className="space-y-4">
          <DraftPanel draft={draft} result={result} />

          {result ? (
            <section className="rounded-xl border bg-card p-4">
              <div className="flex items-start gap-3">
                <CheckCircleIcon className="mt-0.5 size-5 text-emerald-600" aria-hidden="true" />
                <div className="min-w-0 flex-1">
                  <h2 className="text-sm font-semibold">{DOC_LABELS[result.doc_type] ?? '单据'}</h2>
                  <p className="mt-1 truncate text-sm text-muted-foreground">{result.doc_no}</p>
                  <div className="mt-2">
                    <StatusPill status={result.status} map={{ pending_review: { label: '待审核', tone: 'warning' } }} />
                  </div>
                  {route ? (
                    <Button asChild className="mt-4 w-full" variant="outline">
                      <Link to={route}>
                        <ClipboardListIcon className="size-4" aria-hidden="true" />
                        查看单据列表
                      </Link>
                    </Button>
                  ) : null}
                </div>
              </div>
            </section>
          ) : null}
        </aside>
      </div>
    </div>
  )
}

function MessageBubble({
  message,
  onOptionClick,
  disabled,
}: {
  message: ChatMessage
  onOptionClick: (text: string) => void
  disabled: boolean
}) {
  const isUser = message.role === 'user'
  const Icon = isUser ? UserIcon : BotIcon

  return (
    <div className={isUser ? 'flex justify-end' : 'flex justify-start'}>
      <div
        className={
          isUser
            ? 'max-w-[78%] rounded-xl bg-primary px-4 py-3 text-sm text-primary-foreground'
            : 'max-w-[78%] rounded-xl border bg-background px-4 py-3 text-sm'
        }
      >
        <div className="mb-1 flex items-center gap-2 text-xs opacity-75">
          <Icon className="size-3.5" aria-hidden="true" />
          {isUser ? '我' : 'CloudPSI'}
        </div>
        <p className="whitespace-pre-wrap leading-6">{message.text}</p>
        {message.options && message.options.length > 0 ? (
          <div className="mt-3 flex flex-wrap gap-2">
            {message.options.map((option) => (
              <Button
                key={option.id}
                type="button"
                size="sm"
                variant="outline"
                onClick={() => onOptionClick(option.label)}
                disabled={disabled}
              >
                {option.label}
              </Button>
            ))}
          </div>
        ) : null}
      </div>
    </div>
  )
}

function DraftPanel({
  draft,
  result,
}: {
  draft: ConversationDraft | null
  result: ConversationCommitResult | null
}) {
  const slots = draft ? Object.entries(draft.slots ?? {}).filter(([, value]) => value !== '') : []
  const lines = draft?.lines ?? []

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-3 flex items-center justify-between">
        <div>
          <h2 className="text-sm font-semibold">当前草稿</h2>
          <p className="text-xs text-muted-foreground">
            {draft?.intent ? intentLabel(draft.intent) : '暂无录单意图'}
          </p>
        </div>
        {result ? (
          <CheckCircleIcon className="size-5 text-emerald-600" aria-hidden="true" />
        ) : draft?.intent ? (
          <SparklesIcon className="size-5 text-brand-600" aria-hidden="true" />
        ) : (
          <XCircleIcon className="size-5 text-muted-foreground" aria-hidden="true" />
        )}
      </div>

      {slots.length > 0 ? (
        <div className="space-y-2">
          {slots.map(([key, value]) => (
            <div key={key} className="flex items-center justify-between gap-3 rounded-md bg-muted/40 px-3 py-2 text-sm">
              <span className="text-muted-foreground">{slotLabel(key)}</span>
              <span className="truncate font-medium">{formatUnknown(value)}</span>
            </div>
          ))}
        </div>
      ) : null}

      <div className="mt-4 space-y-2">
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span>明细</span>
          <span className="tabular-nums">{lines.length}</span>
        </div>
        {lines.length === 0 ? (
          <div className="rounded-lg border border-dashed p-3 text-sm text-muted-foreground">暂无明细</div>
        ) : (
          <div className="space-y-2">
            {lines.map((line, index) => (
              <div key={index} className="rounded-lg border bg-background p-3 text-sm">
                <p className="font-medium">{formatUnknown(line.product_name ?? line.source_line_id ?? `第 ${index + 1} 行`)}</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {formatLine(line)}
                </p>
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}

function createLocalId(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function intentLabel(value: string): string {
  const map: Record<string, string> = {
    'purchase_inbound.create': '采购入库',
    'purchase_return.create': '采购退货',
    'sales_outbound.create': '销售出库',
    'sales_return.create': '销售退货',
    'stock.count': '库存盘点',
    'stock.adjust': '库存调整',
    'stock.query': '库存查询',
    'document.query': '单据查询',
    'masterdata.create': '主数据建档',
  }
  return map[value] ?? value
}

function slotLabel(value: string): string {
  const map: Record<string, string> = {
    supplier_name: '供应商',
    customer_name: '客户',
    source_doc_no: '源单号',
    reason: '原因',
    remark: '备注',
  }
  return map[value] ?? value
}

function formatLine(line: Record<string, unknown>): string {
  const parts = [
    numberPart('数量', line.qty),
    numberPart('实盘', line.count_qty),
    numberPart('调整', line.qty_delta),
    moneyPart('单价', line.unit_price_cents),
  ].filter(Boolean)
  return parts.length > 0 ? parts.join(' · ') : '待补充'
}

function numberPart(label: string, value: unknown): string {
  return typeof value === 'number' ? `${label} ${value}` : ''
}

function moneyPart(label: string, value: unknown): string {
  if (typeof value !== 'number') return ''
  return `${label} ¥${(value / 100).toFixed(2)}`
}

function formatUnknown(value: unknown): string {
  if (typeof value === 'string') return value
  if (typeof value === 'number') return String(value)
  if (typeof value === 'boolean') return value ? '是' : '否'
  return JSON.stringify(value)
}

export default ChatPage

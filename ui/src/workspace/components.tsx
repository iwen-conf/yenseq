import { For, Index, Show, createMemo } from 'solid-js'

import type { CounterpartySummary, DashboardTrendPoint } from '../api'
import { badgeColor, formatDate, formatMoney, statusLabel } from './helpers'
import type { AdjustLineDraft, CountLineDraft, PartyForm, PricedLineDraft, ReturnLineDraft } from './types'

export function LabeledField(props: { label: string; children: any }) {
  return (
    <label class="block text-sm text-white/70">
      <div class="mb-1">{props.label}</div>
      {props.children}
    </label>
  )
}

export function PricedLineEditor(props: {
  line: PricedLineDraft
  onChange: (key: keyof PricedLineDraft, value: string) => void
  unitPriceDisabled?: boolean
  unitPricePlaceholder?: string
}) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-3">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange('product_name', e.currentTarget.value)} />
      <input class="input" placeholder="数量" value={props.line.qty} onInput={(e) => props.onChange('qty', e.currentTarget.value)} />
      <input
        class="input disabled:cursor-not-allowed disabled:opacity-60"
        placeholder={props.unitPricePlaceholder || '单价（元）'}
        value={props.line.unit_price}
        disabled={props.unitPriceDisabled}
        onInput={(e) => props.onChange('unit_price', e.currentTarget.value)}
      />
    </div>
  )
}

export function CountLineEditor(props: { line: CountLineDraft; onChange: (value: CountLineDraft) => void }) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange({ ...props.line, product_name: e.currentTarget.value })} />
      <input class="input" placeholder="实盘数量" value={props.line.count_qty} onInput={(e) => props.onChange({ ...props.line, count_qty: e.currentTarget.value })} />
    </div>
  )
}

export function AdjustLineEditor(props: { line: AdjustLineDraft; onChange: (value: AdjustLineDraft) => void }) {
  return (
    <div class="grid gap-2 rounded-xl border border-white/10 bg-black/20 p-3 xl:grid-cols-2">
      <input class="input" placeholder="商品名称" value={props.line.product_name} onInput={(e) => props.onChange({ ...props.line, product_name: e.currentTarget.value })} />
      <input class="input" placeholder="调整数量（可正可负）" value={props.line.qty_delta} onInput={(e) => props.onChange({ ...props.line, qty_delta: e.currentTarget.value })} />
    </div>
  )
}

export function DocumentSection(props: {
  title: string
  subtitle: string
  createLabel: string
  canCreate: boolean
  lines: any[]
  onAddLine: () => void
  onRemoveLine: (index: number) => void
  lineEditor: (line: any, index: number) => any
  form: any
  onCreate: () => void
  documents: Array<{ id: string; no: string; status: string }>
  selectedId: string
  selectedDoc: any
  onSelect: (id: string) => void
  renderDoc: (doc: any) => any
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">{props.title}</div>
          <div class="text-sm text-white/60">{props.subtitle}</div>
        </div>
        <div class="space-y-3">
          {props.form}
          <div class="space-y-2">
            <Index each={props.lines}>
              {(line, index) => (
                <div class="space-y-2">
                  {props.lineEditor(line(), index)}
                  <Show when={props.lines.length > 1}>
                    <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-xs hover:bg-white/10" onClick={() => props.onRemoveLine(index)}>
                      删除这一行
                    </button>
                  </Show>
                </div>
              )}
            </Index>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onAddLine}>
              再加一行
            </button>
            <Show when={props.canCreate}>
              <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" onClick={props.onCreate}>
                {props.createLabel}
              </button>
            </Show>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">单据列表</div>
          <div class="text-sm text-white/60">{props.documents.length} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <For each={props.documents}>
              {(item) => (
                <button
                  class={`w-full rounded-xl border px-3 py-3 text-left ${
                    props.selectedId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                  }`}
                  onClick={() => props.onSelect(item.id)}
                >
                  <div class="font-medium">{item.no}</div>
                  <div class="mt-1 text-sm text-white/60">{statusLabel(item.status)}</div>
                </button>
              )}
            </For>
            <Show when={props.documents.length === 0}>
              <div class="text-sm text-white/50">还没有单据。</div>
            </Show>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <Show when={props.selectedDoc} fallback={<div class="text-sm text-white/50">选择一张单据后，在这里查看明细和操作。</div>}>
              {(item) => props.renderDoc(item())}
            </Show>
          </div>
        </div>
      </article>
    </section>
  )
}

export function DocumentDetail(props: {
  title: string
  status: string
  summary: string
  lines: Array<{ product_name: string; qty: number; unit_price_cents?: number; note?: string }>
  footer?: string
  extraActions?: any
  printLabel?: string
  onPrint?: () => void
  exportLabel?: string
  onExport?: () => void
  onSubmit: () => void
  onApprove: () => void
  onCancel: () => void
  canSubmit: boolean
  canReview: boolean
  canCancel: boolean
}) {
  return (
    <div class="space-y-4">
      <div>
        <div class="text-lg font-semibold">{props.title}</div>
        <div class="mt-1 flex flex-wrap items-center gap-2 text-sm text-white/60">
          <span class={`shrink-0 whitespace-nowrap rounded-full border px-2 py-1 text-xs ${badgeColor(props.status)}`}>{statusLabel(props.status)}</span>
          <span class="min-w-0 break-words">{props.summary}</span>
        </div>
      </div>
      <div class="space-y-2">
        <For each={props.lines}>
          {(line) => (
            <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm">
              <div class="font-medium">{line.product_name}</div>
              <div class="mt-1 text-white/60">
                数量：{line.qty}
                <Show when={line.unit_price_cents != null}>
                  <> · 单价：{formatMoney(Number(line.unit_price_cents || 0))}</>
                </Show>
                <Show when={line.note}>
                  <> · {line.note}</>
                </Show>
              </div>
            </div>
          )}
        </For>
      </div>
      <Show when={props.footer}>
        <div class="rounded-xl border border-white/10 bg-white/5 p-3 text-sm text-white/70">{props.footer}</div>
      </Show>
      <Show when={props.extraActions}>
        <div class="flex flex-wrap gap-2">{props.extraActions}</div>
      </Show>
      <div class="flex flex-wrap gap-2">
        <Show when={props.onPrint}>
          <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onPrint}>
            {props.printLabel || '打印单据'}
          </button>
        </Show>
        <Show when={props.onExport}>
          <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onExport}>
            {props.exportLabel || '导出明细'}
          </button>
        </Show>
        <Show when={props.status === 'DRAFT'}>
          <Show when={props.canSubmit}>
            <button class="rounded-xl bg-sky-500 px-4 py-2 font-medium text-slate-950" onClick={props.onSubmit}>
              提交审核
            </button>
          </Show>
        </Show>
        <Show when={props.status === 'PENDING_REVIEW'}>
          <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canReview} onClick={props.onApprove}>
            审核通过
          </button>
        </Show>
        <Show when={props.status !== 'COMPLETED' && props.status !== 'CANCELED'}>
          <Show when={props.canCancel}>
            <button class="rounded-xl border border-rose-400/30 bg-rose-500/10 px-4 py-2 text-rose-100" onClick={props.onCancel}>
              作废
            </button>
          </Show>
        </Show>
      </div>
    </div>
  )
}

export function ReturnSection(props: {
  title: string
  subtitle: string
  sourceTitle: string
  sourceItems: Array<{ id: string; no: string; occurred_at: string; supplier_name?: string; customer_name?: string }>
  selectedSourceId: string
  onSelectSource: (id: string) => void
  draftLines: ReturnLineDraft[]
  onDraftQtyChange: (lineId: string, value: string) => void
  draftRemark: string
  onDraftRemarkChange: (value: string) => void
  canCreate: boolean
  onCreateDraft: () => void
  returnItems: Array<{ id: string; no: string; status: string }>
  selectedReturnId: string
  onSelectReturn: (id: string) => void
  selectedReturnDoc: any
  renderReturn: (doc: any) => any
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">{props.title}</div>
          <div class="text-sm text-white/60">{props.subtitle}</div>
        </div>
        <div class="mb-3 text-sm font-medium text-white/70">{props.sourceTitle}</div>
        <div class="space-y-2">
          <For each={props.sourceItems}>
            {(item) => (
              <button
                class={`w-full rounded-xl border px-3 py-3 text-left ${
                  props.selectedSourceId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                }`}
                onClick={() => props.onSelectSource(item.id)}
              >
                <div class="flex items-center justify-between gap-3">
                  <div>
                    <div class="font-medium">{item.no}</div>
                    <div class="mt-1 text-sm text-white/60">
                      {item.supplier_name || item.customer_name || '原始单据'} · {formatDate(item.occurred_at)}
                    </div>
                  </div>
                  <div class="text-xs text-white/45">点击后编辑退货数量</div>
                </div>
              </button>
            )}
          </For>
          <Show when={props.sourceItems.length === 0}>
            <div class="text-sm text-white/50">当前没有可退原单。</div>
          </Show>
        </div>
        <Show when={props.draftLines.length > 0}>
          <div class="mt-4 rounded-xl border border-white/10 bg-black/20 p-4">
            <div class="mb-3 text-sm font-medium text-white/70">退货明细</div>
            <div class="space-y-2">
              <Index each={props.draftLines}>
                {(line) => (
                  <div class="grid gap-2 xl:grid-cols-[minmax(0,1fr)_120px]">
                    <div class="rounded-xl border border-white/10 bg-white/5 px-3 py-3 text-sm">
                      {line().product_name}
                      <div class="mt-1 text-xs text-white/45">最多可退 {line().max_qty}</div>
                    </div>
                    <input class="input" value={line().qty} onInput={(e) => props.onDraftQtyChange(line().source_line_id, e.currentTarget.value)} />
                  </div>
                )}
              </Index>
            </div>
            <div class="mt-3">
              <LabeledField label="备注">
                <input class="input" value={props.draftRemark} onInput={(e) => props.onDraftRemarkChange(e.currentTarget.value)} />
              </LabeledField>
            </div>
            <div class="mt-3">
              <Show when={props.canCreate}>
                <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950" onClick={props.onCreateDraft}>
                  生成退货单
                </button>
              </Show>
            </div>
          </div>
        </Show>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">退货单列表</div>
          <div class="text-sm text-white/60">{props.returnItems.length} 条</div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[280px_minmax(0,1fr)]">
          <div class="space-y-2">
            <For each={props.returnItems}>
              {(item) => (
                <button
                  class={`w-full rounded-xl border px-3 py-3 text-left ${
                    props.selectedReturnId === item.id ? 'border-cyan-400/40 bg-cyan-500/10' : 'border-white/10 bg-black/20'
                  }`}
                  onClick={() => props.onSelectReturn(item.id)}
                >
                  <div class="font-medium">{item.no}</div>
                  <div class="mt-1 text-sm text-white/60">{statusLabel(item.status)}</div>
                </button>
              )}
            </For>
            <Show when={props.returnItems.length === 0}>
              <div class="text-sm text-white/50">还没有退货单。</div>
            </Show>
          </div>
          <div class="rounded-xl border border-white/10 bg-black/20 p-4">
            <Show when={props.selectedReturnDoc} fallback={<div class="text-sm text-white/50">选择一张退货单后，在这里查看明细和操作。</div>}>
              {(item) => props.renderReturn(item())}
            </Show>
          </div>
        </div>
      </article>
    </section>
  )
}

export function SummaryList(props: { title: string; items: CounterpartySummary[] }) {
  return (
    <div>
      <div class="mb-2 text-sm font-medium text-white/70">{props.title}</div>
      <div class="space-y-2">
        <For each={props.items}>
          {(item) => (
            <div class="rounded-xl border border-white/10 bg-black/20 p-3 text-sm">
              <div class="font-medium">{item.counterparty_name}</div>
              <div class="mt-1 text-white/60">
                应收未结 {formatMoney(item.receivable_outstanding_cents)} · 应付未结 {formatMoney(item.payable_outstanding_cents)}
              </div>
              <div class="mt-1 text-white/45">
                净未结 {formatMoney(item.net_outstanding_cents)} · 待处理 {item.open_ledger_count} 笔 · 已结 {formatMoney(item.amount_settled_cents)}
              </div>
            </div>
          )}
        </For>
        <Show when={props.items.length === 0}>
          <div class="text-sm text-white/50">暂无摘要数据。</div>
        </Show>
      </div>
    </div>
  )
}

export function TrendBars(props: { points: DashboardTrendPoint[] }) {
  const maxValue = createMemo(() =>
    Math.max(
      1,
      ...props.points.map((item) =>
        Math.max(item.purchase_amount_cents || 0, item.sales_amount_cents || 0, Math.abs(item.gross_profit_cents || 0)),
      ),
    ),
  )

  return (
    <div class="space-y-3">
      <For each={props.points}>
        {(item) => (
          <div class="rounded-xl border border-white/10 bg-black/20 p-3">
            <div class="mb-2 flex items-center justify-between gap-2 text-sm">
              <div class="font-medium">{item.date}</div>
              <div class="text-white/50">
                采购 {item.purchase_doc_count} 单 · 销售 {item.sales_doc_count} 单
              </div>
            </div>
            <div class="space-y-2">
              <div>
                <div class="mb-1 flex items-center justify-between text-xs text-white/55">
                  <span>采购</span>
                  <span>{formatMoney(item.purchase_amount_cents)}</span>
                </div>
                <div class="h-2 rounded-full bg-white/10">
                  <div class="h-2 rounded-full bg-cyan-400" style={{ width: `${(item.purchase_amount_cents / maxValue()) * 100}%` }} />
                </div>
              </div>
              <div>
                <div class="mb-1 flex items-center justify-between text-xs text-white/55">
                  <span>销售</span>
                  <span>{formatMoney(item.sales_amount_cents)}</span>
                </div>
                <div class="h-2 rounded-full bg-white/10">
                  <div class="h-2 rounded-full bg-emerald-400" style={{ width: `${(item.sales_amount_cents / maxValue()) * 100}%` }} />
                </div>
              </div>
              <div>
                <div class="mb-1 flex items-center justify-between text-xs text-white/55">
                  <span>毛利</span>
                  <span>{formatMoney(item.gross_profit_cents)}</span>
                </div>
                <div class="h-2 rounded-full bg-white/10">
                  <div class="h-2 rounded-full bg-amber-300" style={{ width: `${(Math.abs(item.gross_profit_cents) / maxValue()) * 100}%` }} />
                </div>
              </div>
            </div>
          </div>
        )}
      </For>
      <Show when={props.points.length === 0}>
        <div class="text-sm text-white/50">暂无趋势数据。</div>
      </Show>
    </div>
  )
}

export function PartyFormFields(props: { value: PartyForm; onChange: (value: PartyForm) => void }) {
  return (
    <div class="grid gap-3 xl:grid-cols-2">
      <LabeledField label="名称">
        <input class="input" value={props.value.name} onInput={(e) => props.onChange({ ...props.value, name: e.currentTarget.value })} />
      </LabeledField>
      <LabeledField label="联系人">
        <input class="input" value={props.value.contact_name} onInput={(e) => props.onChange({ ...props.value, contact_name: e.currentTarget.value })} />
      </LabeledField>
      <LabeledField label="电话">
        <input class="input" value={props.value.phone} onInput={(e) => props.onChange({ ...props.value, phone: e.currentTarget.value })} />
      </LabeledField>
      <LabeledField label="邮箱">
        <input class="input" value={props.value.email} onInput={(e) => props.onChange({ ...props.value, email: e.currentTarget.value })} />
      </LabeledField>
      <LabeledField label="税号">
        <input class="input" value={props.value.tax_no} onInput={(e) => props.onChange({ ...props.value, tax_no: e.currentTarget.value })} />
      </LabeledField>
      <LabeledField label="账期（天）">
        <input class="input" value={props.value.payment_term_days} onInput={(e) => props.onChange({ ...props.value, payment_term_days: e.currentTarget.value })} />
      </LabeledField>
      <div class="xl:col-span-2">
        <LabeledField label="地址">
          <input class="input" value={props.value.address} onInput={(e) => props.onChange({ ...props.value, address: e.currentTarget.value })} />
        </LabeledField>
      </div>
      <LabeledField label="状态">
        <select class="input" value={props.value.status} onChange={(e) => props.onChange({ ...props.value, status: e.currentTarget.value })}>
          <option value="active">active</option>
          <option value="inactive">inactive</option>
        </select>
      </LabeledField>
    </div>
  )
}

export function MasterDataPanel(props: {
  title: string
  description: string
  canManage: boolean
  form: any
  onSave: () => void
  onReset: () => void
  extraActions?: any
  items: Array<{ id: string; title: string; subtitle: string; meta: string; onEdit: () => void }>
}) {
  return (
    <section class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3">
          <div class="text-lg font-semibold">{props.title}</div>
          <div class="text-sm text-white/60">{props.description}</div>
        </div>
        <div class="space-y-3">
          {props.form}
          <div class="flex flex-wrap gap-2">
            <button class="rounded-xl bg-emerald-500 px-4 py-2 font-medium text-slate-950 disabled:opacity-50" disabled={!props.canManage} onClick={props.onSave}>
              保存
            </button>
            <button class="rounded-xl border border-white/10 bg-white/5 px-4 py-2 text-sm hover:bg-white/10" onClick={props.onReset}>
              清空表单
            </button>
            <Show when={props.extraActions}>{props.extraActions}</Show>
          </div>
        </div>
      </article>

      <article class="rounded-2xl border border-white/10 bg-white/5 p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="text-lg font-semibold">当前数据</div>
          <div class="text-sm text-white/60">{props.items.length} 条</div>
        </div>
        <div class="space-y-2">
          <For each={props.items}>
            {(item) => (
              <div class="rounded-xl border border-white/10 bg-black/20 p-3">
                <div class="flex items-center justify-between gap-3">
                  <div>
                    <div class="font-medium">{item.title}</div>
                    <div class="mt-1 text-sm text-white/60">{item.subtitle}</div>
                    <div class="mt-1 text-xs text-white/40">{item.meta}</div>
                  </div>
                  <button class="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm hover:bg-white/10 disabled:opacity-50" disabled={!props.canManage} onClick={item.onEdit}>
                    编辑
                  </button>
                </div>
              </div>
            )}
          </For>
          <Show when={props.items.length === 0}>
            <div class="text-sm text-white/50">暂无数据。</div>
          </Show>
        </div>
      </article>
    </section>
  )
}
